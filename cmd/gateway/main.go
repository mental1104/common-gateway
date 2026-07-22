// Command gateway 启动 Go 后端，并可在同一容器内监督 Nginx 前端进程。
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/mental1104/common-gateway/internal/config"
	"github.com/mental1104/common-gateway/internal/registry"
	"github.com/mental1104/common-gateway/internal/server"
)

// main 解析子命令并以非零退出码报告启动或运行失败。
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(os.Args[1:], logger); err != nil {
		logger.Error("gateway exited", "error", err)
		os.Exit(1)
	}
}

// run 执行 serve、serve-all 或 healthcheck 子命令。
func run(arguments []string, logger *slog.Logger) error {
	command := "serve"
	if len(arguments) > 0 {
		command = arguments[0]
	}

	switch command {
	case "serve":
		return runBackend(logger)
	case "serve-all":
		return runAll(logger)
	case "healthcheck":
		return runHealthcheck(arguments[1:])
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

// runBackend 只启动 Go HTTP 后端，适合本地开发和单元测试。
func runBackend(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	_, toolRegistry, backend, err := buildBackend(logger)
	if err != nil {
		return err
	}
	defer toolRegistry.Close()
	return backend.Run(ctx)
}

// runAll 启动 Go 后端和 Nginx，并在任一进程异常退出时停止另一方。
// Go 进程作为监督者，可避免额外引入 supervisord 或常驻 Python 进程。
func runAll(logger *slog.Logger) error {
	rootContext, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()
	ctx, cancel := context.WithCancel(rootContext)
	defer cancel()

	cfg, toolRegistry, backend, err := buildBackend(logger)
	if err != nil {
		return err
	}
	defer toolRegistry.Close()

	backendErrors := make(chan error, 1)
	go func() {
		backendErrors <- backend.Run(ctx)
	}()

	if err := waitForBackend(ctx, cfg.BackendAddress, 5*time.Second); err != nil {
		return err
	}

	nginx := exec.Command("nginx", "-g", "daemon off;")
	nginx.Stdout = os.Stdout
	nginx.Stderr = os.Stderr
	if err := nginx.Start(); err != nil {
		return fmt.Errorf("启动 nginx: %w", err)
	}
	logger.Info("nginx started", "pid", nginx.Process.Pid)

	nginxErrors := make(chan error, 1)
	go func() {
		nginxErrors <- nginx.Wait()
	}()

	var result error
	backendStopped := false
	select {
	case <-rootContext.Done():
		result = nil
	case err := <-backendErrors:
		backendStopped = true
		if err != nil {
			result = fmt.Errorf("backend stopped: %w", err)
		} else {
			result = fmt.Errorf("backend stopped unexpectedly")
		}
	case err := <-nginxErrors:
		if err != nil {
			result = fmt.Errorf("nginx stopped: %w", err)
		} else {
			result = fmt.Errorf("nginx stopped unexpectedly")
		}
	}

	cancel()
	if nginx.Process != nil {
		// 先发送 SIGTERM，让 Nginx 有机会关闭监听和 worker；超时后由容器运行时回收。
		_ = nginx.Process.Signal(syscall.SIGTERM)
	}
	if !backendStopped {
		select {
		case <-backendErrors:
		case <-time.After(cfg.ShutdownWait):
		}
	}
	return result
}

// buildBackend 加载配置、工具清单和注册表，并构造 HTTP 服务。
func buildBackend(logger *slog.Logger) (config.Config, *registry.Registry, *server.Server, error) {
	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, nil, nil, err
	}
	definitions, err := config.LoadTools(cfg.ToolsFile)
	if err != nil {
		return config.Config{}, nil, nil, err
	}
	toolRegistry, err := registry.New(definitions)
	if err != nil {
		return config.Config{}, nil, nil, err
	}
	if cfg.Token == "" {
		logger.Warn("GATEWAY_TOKEN is empty; authentication is disabled")
	}
	return cfg, toolRegistry, server.New(cfg, toolRegistry, logger), nil
}

// waitForBackend 在启动 Nginx 前确认后端已经接受连接，避免容器刚启动时产生短暂 502。
func waitForBackend(ctx context.Context, address string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	url := "http://" + address + "/api/v1/healthz"

	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		response, err := http.DefaultClient.Do(request)
		if err == nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("backend did not become ready at %s", url)
		case <-ticker.C:
		}
	}
}

// runHealthcheck 请求本地健康检查端点，供 Docker HEALTHCHECK 使用。
func runHealthcheck(arguments []string) error {
	url := "http://127.0.0.1:18080/api/v1/healthz"
	if len(arguments) > 0 {
		url = arguments[0]
	}
	client := &http.Client{Timeout: 2 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck returned %s", response.Status)
	}
	return nil
}

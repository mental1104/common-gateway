// Package server 提供个人工具网关的 HTTP API。
package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/mental1104/common-gateway/internal/config"
	"github.com/mental1104/common-gateway/internal/domain"
	"github.com/mental1104/common-gateway/internal/registry"
)

// Server 封装 HTTP 路由、鉴权、上传限制和优雅关闭行为。
type Server struct {
	config   config.Config
	registry *registry.Registry
	logger   *slog.Logger
	http     *http.Server
}

// New 创建后端 HTTP 服务。
// registry 的生命周期由调用方管理，Server 关闭时不会重复关闭注册表。
func New(cfg config.Config, toolRegistry *registry.Registry, logger *slog.Logger) *Server {
	server := &Server{config: cfg, registry: toolRegistry, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/healthz", server.handleHealth)
	mux.HandleFunc("GET /api/v1/tools", server.withAuth(server.handleTools))
	mux.HandleFunc("POST /api/v1/tools/{toolID}/invoke", server.withAuth(server.handleInvoke))

	server.http = &http.Server{
		Addr:              cfg.BackendAddress,
		Handler:           server.logRequest(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return server
}

// Run 启动 HTTP 服务并在 ctx 取消时执行优雅关闭。
func (server *Server) Run(ctx context.Context) error {
	errorChannel := make(chan error, 1)
	go func() {
		server.logger.Info("gateway backend started", "address", server.config.BackendAddress)
		errorChannel <- server.http.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), server.config.ShutdownWait)
		defer cancel()
		if err := server.http.Shutdown(shutdownContext); err != nil {
			return fmt.Errorf("关闭 HTTP 服务: %w", err)
		}
		return nil
	case err := <-errorChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// handleHealth 返回无需鉴权的进程存活状态，供 Docker 和 Nginx 探活。
func (server *Server) handleHealth(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"ok": true})
}

// handleTools 返回所有启用工具的公开元数据。
func (server *Server) handleTools(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"tools": server.registry.Summaries()})
}

// handleInvoke 解析 JSON 或 multipart/form-data 输入，并调用指定工具。
func (server *Server) handleInvoke(writer http.ResponseWriter, request *http.Request) {
	toolID := request.PathValue("toolID")
	invocation, err := server.parseInvocation(writer, request, toolID)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, domain.ErrorResult{OK: false, Code: "invalid_request", Message: err.Error()})
		return
	}

	result, err := server.registry.Invoke(request.Context(), toolID, invocation)
	if err != nil {
		status := http.StatusInternalServerError
		code := "tool_failed"
		if strings.Contains(err.Error(), "tool not found") {
			status = http.StatusNotFound
			code = "tool_not_found"
		}
		writeJSON(writer, status, domain.ErrorResult{OK: false, Code: code, Message: err.Error()})
		return
	}

	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(result)
}

// parseInvocation 根据 Content-Type 选择解析路径，并统一生成 Invocation。
func (server *Server) parseInvocation(writer http.ResponseWriter, request *http.Request, toolID string) (domain.Invocation, error) {
	request.Body = http.MaxBytesReader(writer, request.Body, server.config.MaxUploadBytes)
	contentType := request.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "multipart/form-data") {
		return server.parseMultipart(request, toolID)
	}
	return server.parseJSON(request, toolID)
}

// parseJSON 读取 application/json 请求。
func (server *Server) parseJSON(request *http.Request, toolID string) (domain.Invocation, error) {
	var invocation domain.Invocation
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&invocation); err != nil {
		return domain.Invocation{}, fmt.Errorf("解析 JSON 请求: %w", err)
	}
	invocation.ToolID = toolID
	return invocation, nil
}

// parseMultipart 读取文本字段、JSON options 和最多一个文件。
// 文件会在内存中编码为 Base64；总请求大小已由 MaxBytesReader 限制。
func (server *Server) parseMultipart(request *http.Request, toolID string) (domain.Invocation, error) {
	if err := request.ParseMultipartForm(server.config.MaxUploadBytes); err != nil {
		return domain.Invocation{}, fmt.Errorf("解析 multipart 请求: %w", err)
	}
	invocation := domain.Invocation{
		ToolID: toolID,
		Texts:  request.MultipartForm.Value["text"],
	}

	if rawOptions := request.FormValue("options"); rawOptions != "" {
		if err := json.Unmarshal([]byte(rawOptions), &invocation.Options); err != nil {
			return domain.Invocation{}, fmt.Errorf("解析 options JSON: %w", err)
		}
	}

	files := request.MultipartForm.File["file"]
	if len(files) > 1 {
		return domain.Invocation{}, fmt.Errorf("当前骨架一次调用只接受一个文件")
	}
	if len(files) == 1 {
		fileInput, err := readMultipartFile(files[0])
		if err != nil {
			return domain.Invocation{}, err
		}
		invocation.File = fileInput
	}
	return invocation, nil
}

// readMultipartFile 读取一个上传文件并转换为跨语言协议对象。
func readMultipartFile(header *multipart.FileHeader) (*domain.FileInput, error) {
	file, err := header.Open()
	if err != nil {
		return nil, fmt.Errorf("打开上传文件 %q: %w", header.Filename, err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("读取上传文件 %q: %w", header.Filename, err)
	}
	return &domain.FileInput{
		Name:        header.Filename,
		ContentType: header.Header.Get("Content-Type"),
		DataBase64:  base64.StdEncoding.EncodeToString(data),
	}, nil
}

// withAuth 校验固定 Bearer Token。
// Token 为空时允许请求通过，仅用于本机开发；部署到 NAS 时必须配置。
func (server *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if server.config.Token == "" {
			next(writer, request)
			return
		}
		expected := "Bearer " + server.config.Token
		if request.Header.Get("Authorization") != expected {
			writeJSON(writer, http.StatusUnauthorized, domain.ErrorResult{OK: false, Code: "unauthorized", Message: "missing or invalid bearer token"})
			return
		}
		next(writer, request)
	}
}

// logRequest 记录方法、路径和处理耗时，不记录正文、Token 或上传文件内容。
func (server *Server) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		started := time.Now()
		next.ServeHTTP(writer, request)
		server.logger.Info("http request", "method", request.Method, "path", request.URL.Path, "duration", time.Since(started))
	})
}

// writeJSON 编码并写入一个 JSON 响应。
func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

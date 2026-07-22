// Package config 负责从环境变量和工具清单加载运行配置。
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 表示网关进程级配置。
type Config struct {
	BackendAddress string
	PublicAddress  string
	Token          string
	ToolsFile      string
	MaxUploadBytes int64
	ShutdownWait   time.Duration
}

// ToolDefinition 描述一个可调用工具及其执行适配器。
// Target 的具体含义由 Kind 决定：builtin 为内置处理器名，process 为目标函数名，cabi 为 ABI 路由名。
type ToolDefinition struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	Enabled       bool     `json:"enabled"`
	AcceptFile    bool     `json:"accept_file"`
	Kind          string   `json:"kind"`
	Target        string   `json:"target"`
	Command       []string `json:"command,omitempty"`
	Library       string   `json:"library,omitempty"`
	TimeoutMS     int      `json:"timeout_ms"`
	MaxInputBytes int64    `json:"max_input_bytes"`
}

// Load 从环境变量加载进程配置。
// 未提供环境变量时使用适合本地开发的保守默认值。
func Load() (Config, error) {
	maxUploadBytes, err := envInt64("GATEWAY_MAX_UPLOAD_BYTES", 16*1024*1024)
	if err != nil {
		return Config{}, err
	}
	shutdownSeconds, err := envInt64("GATEWAY_SHUTDOWN_SECONDS", 10)
	if err != nil {
		return Config{}, err
	}

	return Config{
		BackendAddress: envString("GATEWAY_BACKEND_ADDRESS", "127.0.0.1:18080"),
		PublicAddress:  envString("GATEWAY_PUBLIC_ADDRESS", "127.0.0.1:8080"),
		Token:          os.Getenv("GATEWAY_TOKEN"),
		ToolsFile:      envString("GATEWAY_TOOLS_FILE", "configs/tools.json"),
		MaxUploadBytes: maxUploadBytes,
		ShutdownWait:   time.Duration(shutdownSeconds) * time.Second,
	}, nil
}

// LoadTools 读取并校验工具清单。
// 返回值保留清单顺序，便于前端按配置顺序展示工具。
func LoadTools(path string) ([]ToolDefinition, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取工具清单 %q: %w", path, err)
	}

	var definitions []ToolDefinition
	if err := json.Unmarshal(data, &definitions); err != nil {
		return nil, fmt.Errorf("解析工具清单 %q: %w", path, err)
	}

	seen := make(map[string]struct{}, len(definitions))
	for index := range definitions {
		definition := &definitions[index]
		if definition.ID == "" {
			return nil, fmt.Errorf("工具清单第 %d 项缺少 id", index)
		}
		if _, exists := seen[definition.ID]; exists {
			return nil, fmt.Errorf("工具 id %q 重复", definition.ID)
		}
		seen[definition.ID] = struct{}{}
		if definition.TimeoutMS <= 0 {
			definition.TimeoutMS = 10_000
		}
		if definition.MaxInputBytes <= 0 {
			definition.MaxInputBytes = 16 * 1024 * 1024
		}
	}
	return definitions, nil
}

// envString 返回环境变量值；变量不存在或为空时返回 fallback。
func envString(name string, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

// envInt64 解析十进制整数环境变量；变量不存在或为空时返回 fallback。
func envInt64(name string, fallback int64) (int64, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("环境变量 %s 必须是整数: %w", name, err)
	}
	return parsed, nil
}

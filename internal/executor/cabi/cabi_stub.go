//go:build !linux || !cgo

// Package cabi 为不支持 Linux cgo 的构建提供明确失败的兼容实现。
package cabi

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mental1104/common-gateway/internal/domain"
)

// Executor 是不支持 C ABI 动态加载的平台占位实现。
type Executor struct{}

// New 返回平台不支持错误，避免悄悄跳过配置中的原生工具。
func New(path string, target string) (*Executor, error) {
	return nil, fmt.Errorf("C ABI executor requires Linux with cgo: path=%q target=%q", path, target)
}

// Invoke 始终返回平台不支持错误。
func (executor *Executor) Invoke(ctx context.Context, invocation domain.Invocation) (json.RawMessage, error) {
	return nil, fmt.Errorf("C ABI executor is unavailable on this platform")
}

// Close 不执行清理动作。
func (executor *Executor) Close() error {
	return nil
}

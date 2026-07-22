// Package registry 将工具清单解析为可调用执行器，并维护执行器生命周期。
package registry

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/mental1104/common-gateway/internal/config"
	"github.com/mental1104/common-gateway/internal/domain"
	"github.com/mental1104/common-gateway/internal/executor"
	"github.com/mental1104/common-gateway/internal/executor/cabi"
)

// Tool 把对外元数据、资源限制和实际执行器绑定在一起。
type Tool struct {
	definition config.ToolDefinition
	executor   executor.Executor
}

// Registry 保存所有启用工具，并负责并发安全查找和统一关闭。
type Registry struct {
	mu    sync.RWMutex
	tools map[string]*Tool
	order []string
}

// New 根据工具清单创建注册表。
// 未启用工具会被跳过；任何启用工具配置错误都会使启动失败，避免部署后才发现路由不可用。
func New(definitions []config.ToolDefinition) (*Registry, error) {
	registry := &Registry{tools: make(map[string]*Tool)}
	for _, definition := range definitions {
		if !definition.Enabled {
			continue
		}
		adapter, err := buildExecutor(definition)
		if err != nil {
			_ = registry.Close()
			return nil, fmt.Errorf("初始化工具 %q: %w", definition.ID, err)
		}
		registry.tools[definition.ID] = &Tool{definition: definition, executor: adapter}
		registry.order = append(registry.order, definition.ID)
	}
	return registry, nil
}

// Summaries 返回适合前端展示的工具元数据快照。
func (registry *Registry) Summaries() []domain.ToolSummary {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	summaries := make([]domain.ToolSummary, 0, len(registry.order))
	for _, id := range registry.order {
		tool := registry.tools[id]
		summaries = append(summaries, domain.ToolSummary{
			ID:          tool.definition.ID,
			Name:        tool.definition.Name,
			Description: tool.definition.Description,
			AcceptFile:  tool.definition.AcceptFile,
		})
	}
	return summaries
}

// Invoke 查找工具、应用超时和输入大小限制，然后调用对应执行器。
func (registry *Registry) Invoke(ctx context.Context, id string, invocation domain.Invocation) (json.RawMessage, error) {
	registry.mu.RLock()
	tool, exists := registry.tools[id]
	registry.mu.RUnlock()
	if !exists {
		return nil, fmt.Errorf("tool not found: %s", id)
	}

	encoded, err := json.Marshal(invocation)
	if err != nil {
		return nil, fmt.Errorf("编码调用参数: %w", err)
	}
	if int64(len(encoded)) > tool.definition.MaxInputBytes {
		return nil, fmt.Errorf("调用输入超过工具限制: %d > %d", len(encoded), tool.definition.MaxInputBytes)
	}

	timeout := time.Duration(tool.definition.TimeoutMS) * time.Millisecond
	callContext, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return tool.executor.Invoke(callContext, invocation)
}

// Close 关闭所有已经初始化的执行器。
// 会尝试关闭全部工具，并返回第一个错误。
func (registry *Registry) Close() error {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	ids := append([]string(nil), registry.order...)
	sort.Strings(ids)
	var firstError error
	for _, id := range ids {
		if err := registry.tools[id].executor.Close(); err != nil && firstError == nil {
			firstError = fmt.Errorf("关闭工具 %q: %w", id, err)
		}
	}
	return firstError
}

// buildExecutor 根据 kind 创建执行器。
// target 和 command 只来自管理员维护的工具清单，不接受 HTTP 请求动态覆盖。
func buildExecutor(definition config.ToolDefinition) (executor.Executor, error) {
	switch definition.Kind {
	case "builtin":
		var function executor.BuiltinFunc
		switch definition.Target {
		case "echo":
			function = executor.Echo
		case "sha256":
			function = executor.SHA256
		case "common_contains":
			function = executor.CommonContains
		default:
			return nil, fmt.Errorf("unknown builtin target: %s", definition.Target)
		}
		return executor.NewBuiltin(function)
	case "process":
		return executor.NewProcess(definition.Command, definition.Target)
	case "cabi":
		return cabi.New(definition.Library, definition.Target)
	default:
		return nil, fmt.Errorf("unknown executor kind: %s", definition.Kind)
	}
}

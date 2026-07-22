// Package executor 定义工具执行适配器及其通用实现。
package executor

import (
	"context"
	"encoding/json"

	"github.com/mental1104/common-gateway/internal/domain"
)

// Executor 将标准 Invocation 交给某种语言或运行时执行，并返回统一 JSON 结果。
// 实现必须尊重 ctx 的取消和超时语义。
type Executor interface {
	Invoke(ctx context.Context, invocation domain.Invocation) (json.RawMessage, error)
	Close() error
}

// NoopClose 为无持久资源的执行器提供统一 Close 实现。
type NoopClose struct{}

// Close 不执行清理动作，始终返回 nil。
func (NoopClose) Close() error {
	return nil
}

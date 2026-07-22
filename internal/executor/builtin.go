package executor

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/mental1104/common-gateway/internal/domain"
)

// BuiltinFunc 是由 Go 进程直接执行的轻量工具函数。
type BuiltinFunc func(ctx context.Context, invocation domain.Invocation) (any, error)

// BuiltinExecutor 在 Go 进程内调用已注册函数，适合低延迟且无需跨语言边界的工具。
type BuiltinExecutor struct {
	NoopClose
	fn BuiltinFunc
}

// NewBuiltin 创建一个内置执行器。
// fn 不得为 nil；调用方负责为每个工具绑定明确的函数。
func NewBuiltin(fn BuiltinFunc) (*BuiltinExecutor, error) {
	if fn == nil {
		return nil, fmt.Errorf("builtin function is nil")
	}
	return &BuiltinExecutor{fn: fn}, nil
}

// Invoke 执行内置函数并编码为统一成功结果。
func (executor *BuiltinExecutor) Invoke(ctx context.Context, invocation domain.Invocation) (json.RawMessage, error) {
	value, err := executor.fn(ctx, invocation)
	if err != nil {
		return nil, err
	}
	return domain.MarshalResult(domain.Result{OK: true, Data: value})
}

// Echo 原样返回输入，主要用于验证前端、鉴权和调用协议。
func Echo(_ context.Context, invocation domain.Invocation) (any, error) {
	return map[string]any{
		"texts":   invocation.Texts,
		"file":    invocation.File,
		"options": invocation.Options,
	}, nil
}

// SHA256 计算所有文本和可选文件的 SHA-256。
// 文本按 UTF-8 字节计算；文件内容必须是合法 Base64。
func SHA256(_ context.Context, invocation domain.Invocation) (any, error) {
	textDigests := make([]string, 0, len(invocation.Texts))
	for _, text := range invocation.Texts {
		digest := sha256.Sum256([]byte(text))
		textDigests = append(textDigests, hex.EncodeToString(digest[:]))
	}

	result := map[string]any{"texts": textDigests}
	if invocation.File != nil {
		content, err := base64.StdEncoding.DecodeString(invocation.File.DataBase64)
		if err != nil {
			return nil, fmt.Errorf("解码上传文件: %w", err)
		}
		digest := sha256.Sum256(content)
		result["file"] = map[string]any{
			"name":   invocation.File.Name,
			"sha256": hex.EncodeToString(digest[:]),
			"bytes":  len(content),
		}
	}
	return result, nil
}

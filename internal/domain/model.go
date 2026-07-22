// Package domain 定义网关各层共享的稳定数据协议。
package domain

import "encoding/json"

// FileInput 表示随调用上传的单个文件。
// DataBase64 使用 Base64 编码，便于同一调用协议跨进程和跨 ABI 传递。
type FileInput struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	DataBase64  string `json:"data_base64"`
}

// Invocation 表示一次工具调用的标准输入。
// Texts 保存用户输入的字符串序列；File 可选；Options 用于承载工具特有但仍可 JSON 序列化的参数。
type Invocation struct {
	ToolID  string         `json:"tool_id"`
	Texts   []string       `json:"texts,omitempty"`
	File    *FileInput     `json:"file,omitempty"`
	Options map[string]any `json:"options,omitempty"`
}

// Result 表示工具成功执行后返回给调用方的统一结果。
// Data 必须可被 encoding/json 序列化。
type Result struct {
	OK   bool `json:"ok"`
	Data any  `json:"data,omitempty"`
}

// ErrorResult 表示网关或工具执行失败时的稳定错误结构。
type ErrorResult struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ToolSummary 是暴露给前端的只读工具元数据，不包含命令行和动态库路径等内部实现细节。
type ToolSummary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	AcceptFile  bool   `json:"accept_file"`
}

// MarshalResult 将统一结果编码为 JSON。
// value 必须是 Result、ErrorResult 或其他可 JSON 序列化对象。
func MarshalResult(value any) (json.RawMessage, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return data, nil
}

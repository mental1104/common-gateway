package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/mental1104/common-gateway/internal/domain"
)

// processRequest 是传递给外部语言 worker 的稳定标准输入。
type processRequest struct {
	Target     string `json:"target"`
	Invocation any    `json:"invocation"`
}

// ProcessExecutor 为 Python、Java、.NET 等运行时按次启动短生命周期 worker。
// 该策略牺牲部分单次延迟，以换取 NAS 闲时没有常驻解释器或虚拟机内存。
type ProcessExecutor struct {
	NoopClose
	command []string
	target  string
}

// NewProcess 创建外部进程执行器。
// command[0] 是可执行文件，其余元素是固定参数；用户输入不会拼接进命令行。
func NewProcess(command []string, target string) (*ProcessExecutor, error) {
	if len(command) == 0 {
		return nil, fmt.Errorf("process command is empty")
	}
	if target == "" {
		return nil, fmt.Errorf("process target is empty")
	}
	return &ProcessExecutor{command: append([]string(nil), command...), target: target}, nil
}

// Invoke 将调用编码到 stdin，并要求 worker 在 stdout 返回一个完整 JSON 对象。
// stderr 仅用于诊断，失败时会截取到错误消息中。
func (executor *ProcessExecutor) Invoke(ctx context.Context, invocation domain.Invocation) (json.RawMessage, error) {
	input, err := json.Marshal(processRequest{Target: executor.target, Invocation: invocation})
	if err != nil {
		return nil, fmt.Errorf("编码进程调用请求: %w", err)
	}

	command := exec.CommandContext(ctx, executor.command[0], executor.command[1:]...)
	command.Stdin = bytes.NewReader(input)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr

	if err := command.Run(); err != nil {
		if json.Valid(stdout.Bytes()) {
			var failure domain.ErrorResult
			if decodeErr := json.Unmarshal(stdout.Bytes(), &failure); decodeErr == nil && !failure.OK {
				return nil, fmt.Errorf("worker %s: %s", failure.Code, failure.Message)
			}
		}
		return nil, fmt.Errorf("执行 worker 失败: %w; stderr=%s", err, truncate(stderr.String(), 2048))
	}
	if !json.Valid(stdout.Bytes()) {
		return nil, fmt.Errorf("worker 返回了非法 JSON: %s", truncate(stdout.String(), 2048))
	}
	return append(json.RawMessage(nil), stdout.Bytes()...), nil
}

// truncate 限制外部进程错误文本长度，避免异常输出撑大日志和 HTTP 响应。
func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit] + "..."
}

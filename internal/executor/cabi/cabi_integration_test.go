//go:build linux && cgo

package cabi

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/mental1104/common-gateway/internal/domain"
)

// TestExampleLibrary 验证真实 dlopen、符号查找、调用和释放链路。
func TestExampleLibrary(t *testing.T) {
	path := os.Getenv("GATEWAY_TEST_CABI_LIBRARY")
	if path == "" {
		t.Skip("GATEWAY_TEST_CABI_LIBRARY is not set")
	}

	executor, err := New(path, "example.echo")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer executor.Close()

	result, err := executor.Invoke(context.Background(), domain.Invocation{ToolID: "native.example.echo", Texts: []string{"hello"}})
	if err != nil {
		t.Fatalf("Invoke() error = %v", err)
	}
	if !json.Valid(result) {
		t.Fatalf("result is not JSON: %s", result)
	}
}

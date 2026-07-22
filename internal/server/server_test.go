package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mental1104/common-gateway/internal/config"
	"github.com/mental1104/common-gateway/internal/registry"
)

// TestInvokeWithBearerToken 验证鉴权和内置工具调用主链路。
func TestInvokeWithBearerToken(t *testing.T) {
	toolRegistry, err := registry.New([]config.ToolDefinition{{
		ID:            "system.echo",
		Name:          "Echo",
		Enabled:       true,
		Kind:          "builtin",
		Target:        "echo",
		TimeoutMS:     1000,
		MaxInputBytes: 1024,
	}})
	if err != nil {
		t.Fatalf("registry.New() error = %v", err)
	}
	defer toolRegistry.Close()

	instance := New(config.Config{Token: "secret", MaxUploadBytes: 1024}, toolRegistry, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodPost, "/api/v1/tools/system.echo/invoke", bytes.NewBufferString(`{"texts":["hello"]}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	instance.http.Handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload["ok"] != true {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
}

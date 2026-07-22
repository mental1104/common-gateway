package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadToolsDefaults 验证工具清单缺省限制会被补齐。
func TestLoadToolsDefaults(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "tools.json")
	if err := os.WriteFile(path, []byte(`[{"id":"echo","enabled":true,"kind":"builtin","target":"echo"}]`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	tools, err := LoadTools(path)
	if err != nil {
		t.Fatalf("LoadTools() error = %v", err)
	}
	if tools[0].TimeoutMS != 10_000 || tools[0].MaxInputBytes != 16*1024*1024 {
		t.Fatalf("unexpected defaults: %+v", tools[0])
	}
}

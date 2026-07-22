package executor

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mental1104/common-gateway/internal/domain"
)

// TestSHA256 验证文本和文件摘要结果稳定。
func TestSHA256(t *testing.T) {
	value, err := SHA256(context.Background(), domain.Invocation{
		Texts: []string{"hello"},
		File:  &domain.FileInput{Name: "demo.txt", DataBase64: "aGVsbG8="},
	})
	if err != nil {
		t.Fatalf("SHA256() error = %v", err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	const digest = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if !containsString(string(encoded), digest) {
		t.Fatalf("result does not contain digest: %s", encoded)
	}
}

// containsString 判断字符串是否包含目标片段，避免测试引入额外依赖。
func containsString(value string, expected string) bool {
	return len(expected) <= len(value) && stringIndex(value, expected) >= 0
}

// stringIndex 返回目标片段的起始位置；找不到时返回 -1。
func stringIndex(value string, expected string) int {
	for index := 0; index+len(expected) <= len(value); index++ {
		if value[index:index+len(expected)] == expected {
			return index
		}
	}
	return -1
}

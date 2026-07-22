//go:build !commonrepo

package executor

import (
	"context"
	"fmt"

	"github.com/mental1104/common-gateway/internal/domain"
)

// CommonContains 在未使用 commonrepo 构建标签时返回明确错误。
// 本地开发可继续测试网关骨架；Docker 正式构建会启用 commonrepo 并链接真实 common Go 模块。
func CommonContains(_ context.Context, invocation domain.Invocation) (any, error) {
	return nil, fmt.Errorf("common Go module is not linked; build with -tags commonrepo")
}

//go:build commonrepo

package executor

import (
	"context"
	"fmt"

	"github.com/mental1104/common-gateway/internal/domain"
	common "github.com/mental1104/common/golang/mental1104"
)

// CommonContains 直接调用 common 仓库 Go 包的 Contains 函数。
// Texts[0] 是被搜索字符串，Texts[1] 是子串；该适配器用于证明 Go 原生链接链路。
func CommonContains(_ context.Context, invocation domain.Invocation) (any, error) {
	if len(invocation.Texts) < 2 {
		return nil, fmt.Errorf("common.contains requires two text values")
	}
	return map[string]any{
		"haystack": invocation.Texts[0],
		"needle":   invocation.Texts[1],
		"contains": common.Contains(invocation.Texts[0], invocation.Texts[1]),
	}, nil
}

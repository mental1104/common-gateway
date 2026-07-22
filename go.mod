module github.com/mental1104/common-gateway

go 1.22

require github.com/mental1104/common/golang v0.0.0

// common 是当前仓库固定版本的 Git submodule；禁止在本地和 Docker 中解析到不同提交。
replace github.com/mental1104/common/golang => ./common/golang

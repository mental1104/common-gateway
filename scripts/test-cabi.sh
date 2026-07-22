#!/bin/sh
# 用途：编译示例 C ABI 动态库并运行 Go 集成测试。
# 输入：无；依赖 cc、Go 和 Linux dlopen。
# 输出：测试日志；任一步失败时返回非零退出码。
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
build_dir="${TMPDIR:-/tmp}/common-gateway-cabi-test"
mkdir -p "$build_dir"

cc -std=c11 -O2 -fPIC -Wall -Wextra -Werror \
  -I"$repo_root/wrappers/native/include" \
  -shared "$repo_root/wrappers/native/example/example.c" \
  -o "$build_dir/libgateway_example.so"

GATEWAY_TEST_CABI_LIBRARY="$build_dir/libgateway_example.so" \
  go test "$repo_root/internal/executor/cabi"

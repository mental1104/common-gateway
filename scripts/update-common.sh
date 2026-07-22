#!/bin/sh
# 用途：将 common submodule 更新到指定远端 ref，并在父仓库留下可提交的 gitlink 变化。
# 输入：第一个参数为分支、标签或 commit，省略时使用 main。
# 输出：更新后的 common commit；失败时返回非零退出码。
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
ref=${1:-main}

cd "$repo_root"
git submodule update --init common
git -C common fetch --depth 1 origin "$ref"
git -C common checkout --detach FETCH_HEAD

commit=$(git -C common rev-parse HEAD)
printf 'common submodule updated to %s\n' "$commit"
printf '请检查变更后执行: git add common && git commit\n'

# AGENTS

## Repository role

`common-gateway` 只维护 HTTP、鉴权、上传、工具注册和跨语言调用适配层。可复用业务算法与真实工具能力应继续维护在 `mental1104/common`。

## Coding rules

- Go 版本基线为 1.22，优先使用标准库，避免为简单路由和配置引入大型框架。
- 新增或修改的类、结构体、函数、方法、脚本入口必须使用中文说明职责、参数、返回值、错误和关键路径。
- HTTP 请求不能直接指定进程命令、共享库路径或 Python callable；这些内容只能来自管理员维护的 `configs/tools.json`。
- 跨语言输入输出统一使用 JSON；文件通过 Base64 进入 ABI/进程边界。
- C ABI 必须保持 POD、显式长度、显式错误码和显式释放函数，不允许异常或 panic 穿越边界。
- Python、Java、.NET 默认使用按次启动 worker，除非基准测试证明常驻 worker 有必要。
- 新工具必须配置超时和最大输入大小，并补充最小行为测试。
- `common/` 是 Git submodule；父仓库只提交 gitlink，不复制或修改 submodule 内代码。
- Docker、CI 和本地 Go 构建必须消费同一个已初始化 submodule，不得在构建阶段另行 clone `common`。

## Validation

```bash
git submodule update --init --recursive
gofmt -w ./cmd ./internal
make test
```

Docker 相关改动还应执行：

```bash
docker compose build
docker compose up -d
docker compose ps
```

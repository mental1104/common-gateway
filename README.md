# common-gateway

个人小工具统一入口。前端由 Nginx 提供，后端使用 Go；真实业务与可复用函数继续维护在 [`mental1104/common`](https://github.com/mental1104/common)。

## 当前定位

这个仓库只维护四件事：

- HTTP API、Bearer Token、文本与文件上传；
- 工具清单、超时、输入大小限制；
- Go / C ABI / 外部进程三类执行适配器；
- 单 Docker 镜像中的 Nginx + Go 进程监督。

不会把具体文件处理、文本处理或算法逻辑搬出 `common`。

## 已完成的骨架

| 能力 | 状态 | 说明 |
|---|---|---|
| Nginx 静态前端和反向代理 | 已接通 | 单 worker，关闭 access log |
| Go HTTP 后端 | 已接通 | 只使用标准库 |
| Bearer Token | 已接通 | `GATEWAY_TOKEN` |
| 多字符串输入 | 已接通 | `texts` 数组或 multipart 多个 `text` 字段 |
| 单文件上传 | 已接通 | 默认最大 16 MiB |
| Go common 直接调用 | 已接通示例 | Docker 构建使用 `commonrepo` tag，调用 `common.Contains` |
| C / C++ / Rust C ABI | 已接通协议和示例 | Linux `dlopen`，统一 JSON 输入输出 |
| Python 调用 | 已接通 worker 协议 | 每次调用启动一次，无闲时常驻解释器 |
| Java / .NET 调用 | 已预留通用进程执行器 | 仍需增加具体 CLI wrapper 和构建阶段 |
| common 整仓进入镜像 | 已接通 | `common/` submodule 固定准确 commit，源码位于 `/opt/common` |

> “整仓进入镜像”不等于“任意函数自动成为 HTTP API”。跨语言函数必须显式注册一层薄 wrapper，否则泛型、对象生命周期、异常和不可序列化参数都无法形成稳定边界。

## 目录

```text
.
├── cmd/gateway/                 # 进程入口和 Nginx 监督
├── internal/config/             # 环境变量与工具清单
├── internal/domain/             # 统一 Invocation / Result
├── internal/executor/           # Go、进程和 C ABI 执行器
├── internal/registry/           # 工具注册、超时和输入限制
├── internal/server/             # HTTP、鉴权和上传
├── common/                      # mental1104/common Git submodule
├── configs/tools.json           # Docker 工具清单
├── deploy/nginx.conf            # 单 worker Nginx
├── web/                         # 无框架静态前端
├── wrappers/                    # 跨语言参数转换层
└── docs/architecture.md         # 设计取舍
```

## 快速启动

克隆时同时初始化 `common` submodule：

```bash
git clone --recurse-submodules https://github.com/mental1104/common-gateway.git
cd common-gateway
```

已有工作区执行：

```bash
make init
git submodule status
```

创建运行配置：

```bash
cp .env.example .env
```

编辑 `.env`：

```dotenv
GATEWAY_TOKEN=<足够长的随机 Token>
```

构建并启动：

```bash
docker compose build
docker compose up -d
docker compose ps
```

访问：

```text
http://<NAS-IP>:8080
```

生产环境建议继续通过群晖反向代理暴露 HTTPS，不直接把 8080 映射到公网。

## 更新 common 依赖

父仓库通过 gitlink 固定 `common` 的准确 commit。更新依赖时执行：

```bash
./scripts/update-common.sh main
git diff --submodule=log
git add common
git commit -m "Update common submodule"
```

不要在 Dockerfile 中另行 clone `common`，否则本地测试、CI 和生产镜像可能使用三个不同提交。

## API

### 获取工具列表

```bash
curl \
  -H "Authorization: Bearer $GATEWAY_TOKEN" \
  http://127.0.0.1:8080/api/v1/tools
```

### JSON 调用

```bash
curl \
  -H "Authorization: Bearer $GATEWAY_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"texts":["hello","ell"]}' \
  http://127.0.0.1:8080/api/v1/tools/common.go.contains/invoke
```

### 文件调用

```bash
curl \
  -H "Authorization: Bearer $GATEWAY_TOKEN" \
  -F 'text=first value' \
  -F 'text=second value' \
  -F 'file=@./demo.txt' \
  http://127.0.0.1:8080/api/v1/tools/system.sha256/invoke
```

## 增加工具

### Go common 函数

1. 在 `internal/executor/` 增加薄适配函数；
2. 直接 import `github.com/mental1104/common/golang/...`；
3. 在 `internal/registry/registry.go` 注册固定 target；
4. 在 `configs/tools.json` 增加工具；
5. 增加行为测试。

适配函数只转换 `Invocation` 和结果，不复制 common 中的业务实现。

### Python common 函数

目标函数形状：

```python
def invoke(invocation: dict[str, object]) -> object:
    ...
```

在 `tools.json` 中配置：

```json
{
  "kind": "process",
  "target": "mental1104.some_module:invoke",
  "command": ["python3", "/opt/gateway/wrappers/python/worker.py"]
}
```

HTTP 请求不能覆盖 `target` 或 `command`。

### C++ / Rust

实现：

```c
int common_gateway_invoke(
    const char* target,
    const uint8_t* input,
    size_t input_len,
    uint8_t** output,
    size_t* output_len,
    char** error_message);

void common_gateway_free(void* pointer);
```

C++ wrapper 捕获所有异常；Rust wrapper 捕获 panic。输出必须是完整 UTF-8 JSON。

### Java / .NET

增加一个 stdin/stdout CLI worker：

- stdin：`{"target":"...","invocation":{...}}`
- stdout：统一成功或失败 JSON；
- 命令与 target 固定配置在 `tools.json`；
- 默认按次启动，避免 JVM / CLR 闲时常驻。

.NET 优先发布 self-contained 单文件 worker，Java 复制精简 JRE 和单个 JAR。

## 本地验证

```bash
make init
make test
```

本地后端模式只启用两个不依赖 common 的内置工具：

```bash
make run
```

## NAS 资源策略

- Nginx：`worker_processes 1`；
- Go：`GOMAXPROCS=1`、`GOMEMLIMIT=96MiB`；
- Python / Java / .NET：默认按次启动；
- C ABI：首次调用才加载共享库；
- Compose：默认限制为 `192 MiB / 0.5 CPU`；
- 容器：非 root、只读文件系统、`/tmp` 使用 64 MiB tmpfs、移除全部 Linux capabilities。

这些只是初始约束，不是实测承诺。上线后应分别记录：

```bash
docker stats common-gateway
```

重点观察空闲 10 分钟后的内存、首次调用延迟、热调用延迟和大文件时的峰值内存，再决定是否调整上传协议或把高频 worker 改为常驻。

## 当前未完成项

- 把 common C++ 的现有 `export/cpp` 与统一 ABI 对齐；
- 增加 Rust `cdylib` wrapper；
- 增加 Java / .NET worker 构建阶段；
- 为 Python common 函数建立显式 allowlist；
- 增加请求并发限制、审计日志和工具级权限；
- 在 DS224+ 上记录真实空闲资源和调用基准。

# 架构说明

## 目标

该项目是个人工具的统一入口，不承载真实业务。它负责：

1. Nginx 提供静态前端和反向代理；
2. Go 后端处理鉴权、上传、超时、输入限制和工具路由；
3. wrapper 将统一 `Invocation` 转换为 `common` 各语言 API 的参数；
4. 父仓库以 Git submodule 固定 `common` commit，Docker 将该提交的完整源码复制到 `/opt/common`。

## 运行结构

```mermaid
flowchart LR
    Browser[浏览器] --> Nginx[Nginx 单 worker]
    Nginx --> Go[Go Gateway]
    Go --> GoCommon[Go common 直接链接]
    Go --> CABI[C ABI dlopen]
    CABI --> CPP[C++ wrapper + common]
    CABI --> Rust[Rust cdylib + common]
    Go --> Process[按次启动进程]
    Process --> Python[Python worker]
    Process --> Java[Java worker]
    Process --> DotNet[.NET worker]
```

## 为什么不自动导出“全部函数”

源码全部进入镜像，不等于所有函数都能安全自动调用。以下语言特性无法仅靠扫描函数名稳定跨边界：

- C++ 重载、模板、引用、异常、对象所有权；
- Rust 泛型、trait、生命周期与 panic；
- Go 泛型、interface 和包级函数无法运行时枚举；
- Python 动态对象通常不能直接 JSON 序列化；
- Java / .NET 对象、异步任务和依赖注入上下文。

因此调用面采用显式注册。每增加一个工具，只增加一层很薄的参数转换；算法、文件处理和业务逻辑仍在 `common`。

## 低闲时资源策略

- Nginx 固定一个 worker，关闭 access log；
- Go 使用标准库 HTTP，默认 `GOMAXPROCS=1`；
- C ABI 动态库首次调用才 `dlopen`；
- Python、Java、.NET 默认每次调用才启动，闲时无解释器或 VM 常驻；
- 容器只运行 Go 和 Nginx，不使用 supervisord；
- 容器只读运行，临时文件位于受限 tmpfs。

这些是设计约束，不是实测数字。部署到 DS224+ 后应使用 `docker stats` 记录空闲 10 分钟后的内存、CPU 和首次/热调用延迟，再决定是否把特定 worker 改成长连接。

## 当前骨架覆盖

已接通：

- Go 内置工具；
- Docker、本地测试和 CI 都从同一个 `common/` submodule 链接 Go 示例工具；
- Python 按次 worker 协议；
- Linux C ABI 动态加载及示例共享库；
- Nginx 静态前端、Bearer Token、文本和单文件上传。

尚未接通具体 common 函数：

- C++ wrapper 库；
- Rust `cdylib` wrapper；
- Java CLI wrapper；
- .NET self-contained wrapper；
- Python common 目标函数清单。

这些都复用现有 `process` 或 `cabi` 执行器，不需要修改 HTTP 层。

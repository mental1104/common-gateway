# Wrapper 协议

此目录只维护“调用形状转换”，不维护真实业务实现。

## 标准 Invocation

所有语言收到同一份 JSON：

```json
{
  "tool_id": "example.tool",
  "texts": ["a", "b"],
  "file": {
    "name": "demo.txt",
    "content_type": "text/plain",
    "data_base64": "aGVsbG8="
  },
  "options": {
    "mode": "fast"
  }
}
```

## 标准结果

成功：

```json
{"ok":true,"data":{"value":"result"}}
```

失败：

```json
{"ok":false,"code":"invalid_input","message":"具体错误"}
```

## Go

在网关仓库中编写很薄的适配函数，直接 import `github.com/mental1104/common/golang/...`。适配函数只负责把 `Invocation` 转为 common API 参数，再把结果转为 JSON。

## Python

`python/worker.py` 每次调用启动一次。`tools.json` 中的 `target` 固定为 `module:function`；目标函数接收一个 `dict`，返回 JSON 可序列化对象。

## C++ / Rust

编译为共享库并实现 `native/include/common_gateway_abi.h`。一个共享库可以按 `target` 路由多个 common 函数。C++ 异常和 Rust panic 必须在库内捕获并转换为错误码。

## Java / .NET

实现一个从 stdin 读取 process request、向 stdout 写完整 JSON 的 CLI worker。生产镜像优先复制 Java JAR 或 .NET self-contained 可执行文件；不要常驻 JVM 或 CLR，除非实测启动延迟无法接受。

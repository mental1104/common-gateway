#!/usr/bin/env python3
"""按次启动的 Python 调用 worker。

输入为标准 JSON：{"target": "module:function", "invocation": {...}}。
目标函数由管理员维护的 tools.json 固定配置，不允许 HTTP 调用方覆盖。
目标函数必须接收一个 dict，并返回 JSON 可序列化对象或完整结果结构。
"""

from __future__ import annotations

import importlib
import json
import sys
from collections.abc import Callable
from typing import Any


def load_callable(target: str) -> Callable[[dict[str, Any]], Any]:
    """根据 module:function 加载一个可调用对象。

    Args:
        target: 管理员配置的 Python 目标，格式必须为 ``module:function``。

    Returns:
        接收标准 invocation 字典的 Python 函数。

    Raises:
        ValueError: target 格式错误。
        TypeError: 目标对象不可调用。
    """

    module_name, separator, function_name = target.partition(":")
    if not separator or not module_name or not function_name:
        raise ValueError("target must use module:function format")
    module = importlib.import_module(module_name)
    function = getattr(module, function_name)
    if not callable(function):
        raise TypeError(f"target is not callable: {target}")
    return function


def main() -> int:
    """读取一次 stdin 请求、执行目标函数并向 stdout 输出一个 JSON 对象。

    Returns:
        成功时返回 0；输入、导入或执行失败时仍输出结构化错误并返回 1。
    """

    try:
        request = json.load(sys.stdin)
        target = str(request["target"])
        invocation = request["invocation"]
        if not isinstance(invocation, dict):
            raise TypeError("invocation must be an object")
        result = load_callable(target)(invocation)
        if isinstance(result, dict) and "ok" in result:
            response = result
        else:
            response = {"ok": True, "data": result}
        json.dump(response, sys.stdout, ensure_ascii=False, separators=(",", ":"))
        return 0
    except Exception as exc:  # worker 边界必须把异常转换为稳定 JSON，不能向 Go 泄漏 traceback。
        json.dump(
            {"ok": False, "code": "python_worker_failed", "message": str(exc)},
            sys.stdout,
            ensure_ascii=False,
            separators=(",", ":"),
        )
        return 1


if __name__ == "__main__":
    raise SystemExit(main())

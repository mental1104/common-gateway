#ifndef COMMON_GATEWAY_ABI_H
#define COMMON_GATEWAY_ABI_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/**
 * 通过稳定 C ABI 调用一个已注册工具。
 *
 * @param target 工具路由名，以 NUL 结尾且不可为空。
 * @param input UTF-8 JSON 输入缓冲区；input_len 为 0 时允许为 NULL。
 * @param input_len 输入缓冲区字节数。
 * @param output 成功时接收由包装库分配的 UTF-8 JSON 缓冲区。
 * @param output_len 成功时接收输出字节数，不含 NUL 终止符。
 * @param error_message 失败时接收由包装库分配的 NUL 结尾错误字符串。
 * @return 0 表示成功；非 0 表示稳定错误码。不得让异常或 panic 穿越 ABI。
 */
int common_gateway_invoke(
    const char* target,
    const uint8_t* input,
    size_t input_len,
    uint8_t** output,
    size_t* output_len,
    char** error_message);

/**
 * 释放 common_gateway_invoke 返回的 output 或 error_message。
 *
 * @param pointer 包装库分配的指针；允许为 NULL。
 */
void common_gateway_free(void* pointer);

#ifdef __cplusplus
}
#endif

#endif

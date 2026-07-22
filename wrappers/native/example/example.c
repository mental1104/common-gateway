#include "common_gateway_abi.h"

#include <stdlib.h>
#include <string.h>

/** 将静态错误文本复制到调用方可释放的缓冲区。 */
static int set_error(const char* message, char** error_message, int code) {
    const size_t length = strlen(message);
    char* copy = (char*)malloc(length + 1U);
    if (copy == NULL) {
        return -2;
    }
    memcpy(copy, message, length + 1U);
    *error_message = copy;
    return code;
}

int common_gateway_invoke(
    const char* target,
    const uint8_t* input,
    size_t input_len,
    uint8_t** output,
    size_t* output_len,
    char** error_message) {
    if (target == NULL || output == NULL || output_len == NULL || error_message == NULL) {
        return -1;
    }
    *output = NULL;
    *output_len = 0U;
    *error_message = NULL;

    if (strcmp(target, "example.echo") != 0) {
        return set_error("unknown native target", error_message, 404);
    }
    if (input_len > 0U && input == NULL) {
        return set_error("input pointer is null", error_message, 400);
    }

    uint8_t* copy = NULL;
    if (input_len > 0U) {
        copy = (uint8_t*)malloc(input_len);
        if (copy == NULL) {
            return set_error("allocation failed", error_message, 500);
        }
        memcpy(copy, input, input_len);
    }

    // 示例工具直接回显标准 Invocation JSON，用于验证 dlopen、dlsym 和内存所有权约定。
    *output = copy;
    *output_len = input_len;
    return 0;
}

void common_gateway_free(void* pointer) {
    free(pointer);
}

//go:build linux && cgo

// Package cabi 通过稳定 C ABI 动态加载 C++、Rust 或其他可导出 C 符号的包装库。
package cabi

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

typedef int (*gateway_invoke_fn)(
    const char* target,
    const uint8_t* input,
    size_t input_len,
    uint8_t** output,
    size_t* output_len,
    char** error_message);
typedef void (*gateway_free_fn)(void* pointer);

static void* gateway_open(const char* path, char** error_message) {
    dlerror();
    void* handle = dlopen(path, RTLD_NOW | RTLD_LOCAL);
    const char* error = dlerror();
    if (error != NULL) {
        *error_message = strdup(error);
        return NULL;
    }
    return handle;
}

static void gateway_close(void* handle) {
    if (handle != NULL) {
        dlclose(handle);
    }
}

static int gateway_call(
    void* handle,
    const char* target,
    const uint8_t* input,
    size_t input_len,
    uint8_t** output,
    size_t* output_len,
    char** error_message) {
    dlerror();
    gateway_invoke_fn invoke = (gateway_invoke_fn)dlsym(handle, "common_gateway_invoke");
    const char* error = dlerror();
    if (error != NULL) {
        *error_message = strdup(error);
        return -1001;
    }
    return invoke(target, input, input_len, output, output_len, error_message);
}

static void gateway_release(void* handle, void* pointer) {
    if (pointer == NULL) {
        return;
    }
    dlerror();
    gateway_free_fn release = (gateway_free_fn)dlsym(handle, "common_gateway_free");
    const char* error = dlerror();
    if (error == NULL && release != NULL) {
        release(pointer);
        return;
    }
    free(pointer);
}
*/
import "C"

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"unsafe"

	"github.com/mental1104/common-gateway/internal/domain"
)

// Executor 延迟加载一个实现 common_gateway_invoke/common_gateway_free 的共享库。
// 共享库句柄在首次调用后缓存，Close 负责在进程退出时释放。
type Executor struct {
	path   string
	target string

	once    sync.Once
	handle  unsafe.Pointer
	openErr error
}

// New 创建 C ABI 执行器。
// path 必须指向 Linux 共享库；target 是共享库内部的工具路由名。
func New(path string, target string) (*Executor, error) {
	if path == "" {
		return nil, fmt.Errorf("cabi library path is empty")
	}
	if target == "" {
		return nil, fmt.Errorf("cabi target is empty")
	}
	return &Executor{path: path, target: target}, nil
}

// Invoke 将标准 Invocation 编码为 JSON，并通过稳定 C ABI 传入共享库。
// 共享库必须返回一个完整 JSON 对象；跨 ABI 不允许传播 C++ 异常或 Rust panic。
func (executor *Executor) Invoke(ctx context.Context, invocation domain.Invocation) (json.RawMessage, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := executor.ensureOpen(); err != nil {
		return nil, err
	}

	input, err := json.Marshal(invocation)
	if err != nil {
		return nil, fmt.Errorf("编码 C ABI 调用请求: %w", err)
	}

	cTarget := C.CString(executor.target)
	defer C.free(unsafe.Pointer(cTarget))

	var inputPointer unsafe.Pointer
	if len(input) > 0 {
		inputPointer = C.CBytes(input)
		defer C.free(inputPointer)
	}

	var output *C.uint8_t
	var outputLength C.size_t
	var errorMessage *C.char
	status := C.gateway_call(
		executor.handle,
		cTarget,
		(*C.uint8_t)(inputPointer),
		C.size_t(len(input)),
		&output,
		&outputLength,
		&errorMessage,
	)

	if output != nil {
		defer C.gateway_release(executor.handle, unsafe.Pointer(output))
	}
	if errorMessage != nil {
		defer C.gateway_release(executor.handle, unsafe.Pointer(errorMessage))
	}

	if status != 0 {
		message := "C ABI wrapper returned an error"
		if errorMessage != nil {
			message = C.GoString(errorMessage)
		}
		return nil, fmt.Errorf("C ABI 调用失败，status=%d: %s", int(status), message)
	}
	if output == nil && outputLength != 0 {
		return nil, fmt.Errorf("C ABI 返回了空指针和非零长度")
	}

	data := C.GoBytes(unsafe.Pointer(output), C.int(outputLength))
	if !json.Valid(data) {
		return nil, fmt.Errorf("C ABI wrapper 返回了非法 JSON")
	}
	return json.RawMessage(data), nil
}

// Close 关闭已经加载的共享库。
// 未发生过调用时不会主动加载共享库，因此 Close 是空操作。
func (executor *Executor) Close() error {
	if executor.handle != nil {
		C.gateway_close(executor.handle)
		executor.handle = nil
	}
	return nil
}

// ensureOpen 只在首次真实调用时加载共享库，降低没有调用原生工具时的常驻开销。
func (executor *Executor) ensureOpen() error {
	executor.once.Do(func() {
		cPath := C.CString(executor.path)
		defer C.free(unsafe.Pointer(cPath))

		var errorMessage *C.char
		executor.handle = C.gateway_open(cPath, &errorMessage)
		if errorMessage != nil {
			defer C.free(unsafe.Pointer(errorMessage))
			executor.openErr = fmt.Errorf("加载共享库 %q: %s", executor.path, C.GoString(errorMessage))
			return
		}
		if executor.handle == nil {
			executor.openErr = fmt.Errorf("加载共享库 %q 返回空句柄", executor.path)
		}
	})
	return executor.openErr
}

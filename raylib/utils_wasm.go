package rl

import (
	"fmt"
	"syscall/js"
	"unsafe"

	"github.com/Mishka-Squat/raylib-go/raylib/cmem"
)

type LoadFileDataCallbackFn func(fileName string) []byte
type LoadFileTextCallbackFn func(fileName string) string

// GetTraceLogLevel - Get the current threshold (minimum) log level
func GetTraceLogLevel() TraceLogLevel {
	return TraceLogLevel(c_GetTraceLogLevel())
}

// SetTraceLogLevel - Set the current threshold (minimum) log level
func SetTraceLogLevel(logLevel TraceLogLevel) {
	c_SetTraceLogLevel(c_int(logLevel))
}

//go:wasmimport raylib w_TraceLog
func w_TraceLog(logLevel int32, text uint32)

// TraceLog - Show trace log messages (LOG_DEBUG, LOG_INFO, LOG_WARNING, LOG_ERROR...)
func TraceLog(logLevel TraceLogLevel, text string, v ...interface{}) {
	defer cmem.Release(cmem.Mark())
	s := fmt.Sprintf(text, v...)
	w_TraceLog(int32(logLevel), cmem.In(unsafe.Pointer(c_CString(s)), len(s)+1))
}

// SetTraceLogCallback does nothing, as on the desktop: the log goes to the
// console of the browser.
func SetTraceLogCallback(fn TraceLogCallbackFun) {
}

//go:wasmimport raylib w_SetLoadFileDataCallback
func w_SetLoadFileDataCallback()

//go:wasmimport raylib w_SetLoadFileTextCallback
func w_SetLoadFileTextCallback()

// loader is a JavaScript function that C calls with a file name. It returns the
// address of the data, that C frees, and its size.
func loader(load func(fileName string) []byte) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		data := load(args[0].String())
		if data == nil {
			return nil
		}
		return []any{cmem.Malloc(append(data[:len(data):len(data)], 0)), len(data)}
	})
}

// SetLoadFileDataCallback - Set custom file binary data loader
func SetLoadFileDataCallback(fn LoadFileDataCallbackFn) {
	js.Global().Get("raylib").Set("goLoadFileData", loader(fn))
	w_SetLoadFileDataCallback()
}

// SetLoadFileTextCallback - Set custom file text data loader
func SetLoadFileTextCallback(fn LoadFileTextCallbackFn) {
	js.Global().Get("raylib").Set("goLoadFileText", loader(func(name string) []byte { return []byte(fn(name)) }))
	w_SetLoadFileTextCallback()
}

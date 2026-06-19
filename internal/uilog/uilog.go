package uilog

import (
	"fmt"
	"sync"
)

// Kind 表示面向用户的日志类别。
type Kind string

const (
	KindInfo    Kind = "info"
	KindSuccess Kind = "success"
	KindFail    Kind = "fail"
	KindError   Kind = "error"
	KindSkip    Kind = "skip"
)

// Entry 为前端日志条目。
type Entry struct {
	Kind    Kind   `json:"kind"`
	Message string `json:"message"`
}

var (
	mu     sync.Mutex
	emitFn func(Entry)
)

// SetEmitter 注册日志推送回调（例如 Wails Event.Emit）。
func SetEmitter(fn func(Entry)) {
	mu.Lock()
	defer mu.Unlock()
	emitFn = fn
}

func emit(kind Kind, format string, args ...any) {
	mu.Lock()
	fn := emitFn
	mu.Unlock()
	if fn == nil {
		return
	}
	fn(Entry{Kind: kind, Message: fmt.Sprintf(format, args...)})
}

func Info(format string, args ...any)    { emit(KindInfo, format, args...) }
func Success(format string, args ...any) { emit(KindSuccess, format, args...) }
func Fail(format string, args ...any)    { emit(KindFail, format, args...) }
func Error(format string, args ...any)   { emit(KindError, format, args...) }
func Skip(format string, args ...any)    { emit(KindSkip, format, args...) }

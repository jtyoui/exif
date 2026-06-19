package logger

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

var (
	Enabled  = true
	MinLevel = LevelDebug
	out      io.Writer = os.Stderr
	mu       sync.Mutex
)

func logf(level Level, tag string, format string, args ...any) {
	if !Enabled || level < MinLevel {
		return
	}

	ts := time.Now().Format("15:04:05")
	msg := fmt.Sprintf(format, args...)

	mu.Lock()
	defer mu.Unlock()
	fmt.Fprintf(out, "[%s] [%s] %s\n", ts, tag, msg)
}

func Debug(format string, args ...any) { logf(LevelDebug, "debug", format, args...) }
func Info(format string, args ...any)  { logf(LevelInfo, "info", format, args...) }
func Warn(format string, args ...any)  { logf(LevelWarn, "warn", format, args...) }
func Error(format string, args ...any) { logf(LevelError, "error", format, args...) }

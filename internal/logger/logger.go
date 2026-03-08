package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorGray   = "\033[90m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
)

type colorHandler struct {
	w io.Writer
}

func (h *colorHandler) Enabled(_ context.Context, _ slog.Level) bool { return true }

func (h *colorHandler) Handle(_ context.Context, r slog.Record) error {
	ts := time.Now().Format("15:04:05.000")

	var levelStr string
	switch r.Level {
	case slog.LevelDebug:
		levelStr = colorGray + "DBG" + colorReset
	case slog.LevelInfo:
		levelStr = colorGreen + colorBold + "INF" + colorReset
	case slog.LevelWarn:
		levelStr = colorYellow + colorBold + "WRN" + colorReset
	case slog.LevelError:
		levelStr = colorRed + colorBold + "ERR" + colorReset
	}

	attrs := ""
	r.Attrs(func(a slog.Attr) bool {
		attrs += fmt.Sprintf(" %s%s%s=%v", colorCyan, a.Key, colorReset, a.Value)
		return true
	})

	fmt.Fprintf(h.w, "%s%s%s %s %s%s%s%s\n",
		colorGray, ts, colorReset,
		levelStr,
		colorBold, r.Message, colorReset,
		attrs,
	)
	return nil
}

func (h *colorHandler) WithAttrs(_ []slog.Attr) slog.Handler { return h }
func (h *colorHandler) WithGroup(_ string) slog.Handler      { return h }

var defaultLogger *slog.Logger

func init() {
	defaultLogger = slog.New(&colorHandler{w: os.Stdout})
}

func Info(msg string, args ...any)  { defaultLogger.Info(msg, args...) }
func Warn(msg string, args ...any)  { defaultLogger.Warn(msg, args...) }
func Error(msg string, args ...any) { defaultLogger.Error(msg, args...) }
func Debug(msg string, args ...any) { defaultLogger.Debug(msg, args...) }

package logger

import (
	"context"
	"log/slog"
	"os"
)

var Log *slog.Logger

func Init(level slog.Level) {
	opts := &slog.HandlerOptions{Level: level}
	handler := slog.NewJSONHandler(os.Stdout, opts)
	Log = slog.New(handler)
}

func MaskToken(token string) string {
	if len(token) <= 10 {
		return "***"
	}
	return token[:5] + "..." + token[len(token)-5:]
}

func LogErrorWithCtx(ctx context.Context, msg string, err error, args ...any) {
	kv := append([]any{
		slog.String("error", err.Error()),
	}, args...)
	Log.ErrorContext(ctx, msg, kv...)
}

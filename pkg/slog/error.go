package slog

import (
	"context"
	"log/slog"
)

func Error(ctx context.Context, logger *slog.Logger, msg string, err error) {
	if ctx == nil {
		logger.Error(msg, Err("error", err))
	} else {
		logger.ErrorContext(ctx, msg, Err("error", err))
	}
}

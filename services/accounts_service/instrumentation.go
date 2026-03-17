package accounts_service

import (
	"log"
	"log/slog"
)

type Logger interface {
	LogError(msg string, err error, attr ...any)
	LogInfo(msg string, attr ...any)
	LogDebug(msg string, attr ...any)
	LogWarn(msg string, attr ...any)
	LogFatal(msg string, attr ...any)
	LogPanic(msg string, attr ...any)
	LogTrace(msg string, attr ...any)
}

func InitLogger(serviceID string) {
	handler := slog.New(
		slog.NewJSONHandler(
			log.Writer(),
			&slog.HandlerOptions{
				AddSource: true,
				Level:     slog.LevelDebug,
			},
		),
	)
	if log.Default() != nil {
		log.SetFlags(0)
		log.SetPrefix(serviceID + slog.LevelKey + slog.SourceKey)
		slog.SetDefault(handler)
	}
}

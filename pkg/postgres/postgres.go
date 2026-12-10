package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
	"hotel.booking.natali/internal/handlers"
)

func NewPool(dbConfig handlers.DbConfig, logger *slog.Logger) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(dbConfig.Dsn)
	if err != nil {
		return nil, fmt.Errorf("parse database config: %w", err)
	}

	poolConfig.MaxConns = int32(dbConfig.MaxOpenConns)

	idleTime, err := time.ParseDuration(dbConfig.MaxIdleTime)
	if err != nil {
		return nil, fmt.Errorf("parse max idle time: %w", err)
	}
	poolConfig.MaxConnIdleTime = idleTime

	poolConfig.ConnConfig.Tracer = &tracelog.TraceLog{
		Logger:   &loggerAdapter{logger: logger},
		LogLevel: tracelog.LogLevelError,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}

type loggerAdapter struct {
	logger *slog.Logger
}

// todo: start using context.Context to pass logs between goroutines
func (l *loggerAdapter) Log(ctx context.Context, level tracelog.LogLevel, msg string, data map[string]interface{}) {
	switch level {
	case tracelog.LogLevelTrace:
		l.logger.DebugContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelDebug:
		l.logger.DebugContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelInfo:
		l.logger.InfoContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelWarn:
		l.logger.WarnContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelError:
		l.logger.ErrorContext(ctx, msg, slog.Any("data", data))
	case tracelog.LogLevelNone:
		l.logger.ErrorContext(ctx, msg, slog.Any("data", data))
	}
}

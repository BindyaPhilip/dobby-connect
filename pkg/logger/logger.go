package logger

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/jackc/pgx/v4"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewLogger(filePath string) (*zap.Logger, error) {
	var file *os.File
	var err error
	file, err = os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			file, err = os.Create(filePath)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	logWriter := zapcore.AddSync(file)
	zapConfig := zap.NewProductionEncoderConfig()
	zapConfig.EncodeTime = zapcore.TimeEncoderOfLayout(time.RubyDate)
	logEncoder := zapcore.NewConsoleEncoder(zapConfig)
	core := zapcore.NewCore(logEncoder, logWriter, zapcore.DebugLevel)
	logger := zap.New(core)
	return logger, nil
}

// NewZapLoggerAdapter creates a pgx.LoggerFunc that logs through a zap.Logger.
func NewZapLoggerAdapter(logger *zap.Logger) pgx.LoggerFunc {
	return func(ctx context.Context, level pgx.LogLevel, msg string, data map[string]interface{}) {
		fields := make([]zap.Field, 0, len(data))
		// pgx documentation states data map[string]interface{} may be nil
		for k, v := range data {
			fields = append(fields, zap.Any(k, v))
		}

		switch level {
		case pgx.LogLevelTrace:
			// Zap doesn't have a TRACE level, so map to DEBUG.
			logger.Debug(msg, append(fields, zap.String("PGX_LOG_LEVEL", "TRACE"))...)
		case pgx.LogLevelDebug:
			logger.Debug(msg, fields...)
		case pgx.LogLevelInfo:
			logger.Info(msg, fields...)
		case pgx.LogLevelWarn:
			logger.Warn(msg, fields...)
		case pgx.LogLevelError:
			logger.Error(msg, fields...)
		case pgx.LogLevelNone:
			// No-op for LogLevelNone, pgx itself should typically handle this by not calling.
		default:
			// Log unknown levels with a clear indicator.
			logger.Error("Unknown log level from pgx",
				append(fields,
					zap.String("PGX_MSG", msg), // Include the original message
					zap.String("UNEXPECTED_PGX_LOG_LEVEL", level.String()),
				)...)
		}
	}
}

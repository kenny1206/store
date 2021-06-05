package log

import (
	"errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Option func(l *Logger) error

type Logger struct {
	*zap.Logger
	verbose bool
	level   string
}

//
//func (l *Logger) Error(msg string, fields ...zap.Field) {
//	l.Logger.Sugar().Error()
//	l.Logger.Error(msg, fields...)
//}
//
//func (l *Logger) Infof(msg string, args ...interface{}) {
//	l.Logger.Sugar().Infof(msg, args)
//}

func New(verbose bool, opts ...Option) (l *Logger, err error) {
	l = new(Logger)
	for _, o := range opts {
		err := o(l)
		if err != nil {
			return nil, err
		}
	}
	if l.level == "" {
		if verbose {
			l.level = "debug"
		} else {
			l.level = "info"
		}
	}
	level, err := l.GetZapLevel()
	if err != nil {
		return nil, err
	}
	zopts := make([]zap.Option, 0)
	if l.level != "" && l.level != "debug" {
		zopts = append(zopts, zap.IncreaseLevel(level))
	}
	var z *zap.Logger
	z, err = zap.NewProduction(zopts...)
	l.verbose = verbose
	l.Logger = z
	return
}

func (l *Logger) Log(args ...interface{}) error {
	l.Logger.Sugar().Infof("Log", args...)
	return nil
}

func (l *Logger) GetZapLevel() (zapcore.Level, error) {
	var level zapcore.Level
	switch l.level {
	case "debug":
		level = zapcore.DebugLevel
	case "info":
		level = zapcore.InfoLevel
	case "warn":
		level = zapcore.WarnLevel
	case "error":
		level = zapcore.ErrorLevel
	case "dpanic":
		level = zapcore.DPanicLevel
	case "panic":
		level = zapcore.PanicLevel
	case "fatal":
		level = zapcore.FatalLevel
	default:
		return level, errors.New("log level err, support: debug, info, warn, error, dpanic, panic, fatal")
	}
	return level, nil
}

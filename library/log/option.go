package log

func Level(level string) Option {
	return func(l *Logger) error {
		l.level = level
		return nil
	}
}

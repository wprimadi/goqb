package goqb

import "log"

// LogLevel controls the verbosity of goqb logging.
type LogLevel int

const (
	// LogSilent disables all logging.
	LogSilent LogLevel = iota
	// LogError logs only errors.
	LogError
	// LogWarn logs warnings and errors.
	LogWarn
	// LogInfo logs informational messages, warnings, and errors.
	LogInfo
	// LogDebug logs everything including SQL queries and timing.
	LogDebug
)

// Logger defines the logging interface for goqb.
// Implement this interface to integrate with your logging framework.
type Logger interface {
	Error(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Debug(msg string, args ...interface{})
}

// defaultLogger uses the standard log package with level filtering.
type defaultLogger struct{}

func (defaultLogger) Error(msg string, args ...interface{}) {
	log.Printf("[ERROR] "+msg, args...)
}

func (defaultLogger) Warn(msg string, args ...interface{}) {
	log.Printf("[WARN] "+msg, args...)
}

func (defaultLogger) Info(msg string, args ...interface{}) {
	log.Printf("[INFO] "+msg, args...)
}

func (defaultLogger) Debug(msg string, args ...interface{}) {
	log.Printf("[DEBUG] "+msg, args...)
}

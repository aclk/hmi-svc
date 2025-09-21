package logger

import (
	"log"
	"go-backend/internal/shared/types"
)

// Logger 简单日志实现
type Logger struct{}

// NewLogger 创建新的日志器
func NewLogger() types.Logger {
	return &Logger{}
}

func (l *Logger) Info(args ...interface{}) {
	log.Printf("[INFO] %v", args...)
}

func (l *Logger) Error(args ...interface{}) {
	log.Printf("[ERROR] %v", args...)
}

func (l *Logger) Debug(args ...interface{}) {
	log.Printf("[DEBUG] %v", args...)
}

func (l *Logger) Warn(args ...interface{}) {
	log.Printf("[WARN] %v", args...)
}

func (l *Logger) Fatal(args ...interface{}) {
	log.Printf("[FATAL] %v", args...)
}

func (l *Logger) WithFields(fields map[string]interface{}) types.Logger {
	return l
}

func (l *Logger) WithField(key string, value interface{}) types.Logger {
	return l
}
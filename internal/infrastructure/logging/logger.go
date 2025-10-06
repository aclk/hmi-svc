package logging

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"go-backend/internal/infrastructure/config"
)

// Logger 日志接口
type Logger interface {
	Debug(ctx context.Context, msg string, fields ...interface{})
	Info(ctx context.Context, msg string, fields ...interface{})
	Warn(ctx context.Context, msg string, fields ...interface{})
	Error(ctx context.Context, msg string, err error, fields ...interface{})
	Fatal(ctx context.Context, msg string, err error, fields ...interface{})
	WithFields(fields map[string]interface{}) Logger
	WithContext(ctx context.Context) Logger
}

// LogrusLogger logrus实现的日志器
type LogrusLogger struct {
	logger *logrus.Logger
	fields logrus.Fields
}

// NewLogger 创建新的日志器
func NewLogger(cfg *config.LoggerConfig) (*LogrusLogger, error) {
	logger := logrus.New()

	// 设置日志级别
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}
	logger.SetLevel(level)

	// 设置日志格式
	switch cfg.Format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
				logrus.FieldKeyFunc:  "function",
			},
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
			CallerPrettyfier: func(frame *runtime.Frame) (function string, file string) {
				fileName := filepath.Base(frame.File)
				return fmt.Sprintf("%s()", frame.Function), fmt.Sprintf("%s:%d", fileName, frame.Line)
			},
		})
	default:
		return nil, fmt.Errorf("unsupported log format: %s", cfg.Format)
	}

	// 设置输出
	switch cfg.Output {
	case "stdout":
		logger.SetOutput(os.Stdout)
	case "stderr":
		logger.SetOutput(os.Stderr)
	case "file":
		// 创建日志文件（需要配置文件路径）
		logFile, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		logger.SetOutput(logFile)
	default:
		logger.SetOutput(os.Stdout)
	}

	// 启用调用者信息
	logger.SetReportCaller(true)

	return &LogrusLogger{
		logger: logger,
		fields: make(logrus.Fields),
	}, nil
}

// Debug 调试日志
func (l *LogrusLogger) Debug(ctx context.Context, msg string, fields ...interface{}) {
	entry := l.getEntryWithContext(ctx)
	if len(fields) > 0 {
		entry = entry.WithFields(l.parseFields(fields...))
	}
	entry.Debug(msg)
}

// Info 信息日志
func (l *LogrusLogger) Info(ctx context.Context, msg string, fields ...interface{}) {
	entry := l.getEntryWithContext(ctx)
	if len(fields) > 0 {
		entry = entry.WithFields(l.parseFields(fields...))
	}
	entry.Info(msg)
}

// Warn 警告日志
func (l *LogrusLogger) Warn(ctx context.Context, msg string, fields ...interface{}) {
	entry := l.getEntryWithContext(ctx)
	if len(fields) > 0 {
		entry = entry.WithFields(l.parseFields(fields...))
	}
	entry.Warn(msg)
}

// Error 错误日志
func (l *LogrusLogger) Error(ctx context.Context, msg string, err error, fields ...interface{}) {
	entry := l.getEntryWithContext(ctx)
	if err != nil {
		entry = entry.WithError(err)
	}
	if len(fields) > 0 {
		entry = entry.WithFields(l.parseFields(fields...))
	}
	entry.Error(msg)
}

// Fatal 致命错误日志
func (l *LogrusLogger) Fatal(ctx context.Context, msg string, err error, fields ...interface{}) {
	entry := l.getEntryWithContext(ctx)
	if err != nil {
		entry = entry.WithError(err)
	}
	if len(fields) > 0 {
		entry = entry.WithFields(l.parseFields(fields...))
	}
	entry.Fatal(msg)
}

// WithFields 添加字段
func (l *LogrusLogger) WithFields(fields map[string]interface{}) Logger {
	newFields := make(logrus.Fields)
	for k, v := range l.fields {
		newFields[k] = v
	}
	for k, v := range fields {
		newFields[k] = v
	}

	return &LogrusLogger{
		logger: l.logger,
		fields: newFields,
	}
}

// WithContext 添加上下文
func (l *LogrusLogger) WithContext(ctx context.Context) Logger {
	return l.WithFields(l.extractContextFields(ctx))
}

// getEntryWithContext 获取包含上下文的日志条目
func (l *LogrusLogger) getEntryWithContext(ctx context.Context) *logrus.Entry {
	entry := l.logger.WithFields(l.fields)

	// 从上下文提取字段
	contextFields := l.extractContextFields(ctx)
	if len(contextFields) > 0 {
		entry = entry.WithFields(contextFields)
	}

	return entry
}

// extractContextFields 从上下文提取字段
func (l *LogrusLogger) extractContextFields(ctx context.Context) logrus.Fields {
	fields := make(logrus.Fields)

	// 提取请求ID
	if requestID := ctx.Value("request_id"); requestID != nil {
		fields["request_id"] = requestID
	}

	// 提取用户ID
	if userID := ctx.Value("user_id"); userID != nil {
		fields["user_id"] = userID
	}

	// 提取跟踪ID
	if traceID := ctx.Value("trace_id"); traceID != nil {
		fields["trace_id"] = traceID
	}

	// 提取会话ID
	if sessionID := ctx.Value("session_id"); sessionID != nil {
		fields["session_id"] = sessionID
	}

	return fields
}

// parseFields 解析字段参数
func (l *LogrusLogger) parseFields(fields ...interface{}) logrus.Fields {
	result := make(logrus.Fields)

	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			key, ok := fields[i].(string)
			if ok {
				result[key] = fields[i+1]
			}
		}
	}

	return result
}

// StructuredLogger 结构化日志器
type StructuredLogger struct {
	*LogrusLogger
}

// NewStructuredLogger 创建结构化日志器
func NewStructuredLogger(cfg *config.LoggerConfig) (*StructuredLogger, error) {
	baseLogger, err := NewLogger(cfg)
	if err != nil {
		return nil, err
	}

	// 强制使用JSON格式
	baseLogger.logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
		FieldMap: logrus.FieldMap{
			logrus.FieldKeyTime:  "timestamp",
			logrus.FieldKeyLevel: "level",
			logrus.FieldKeyMsg:   "message",
			logrus.FieldKeyFunc:  "function",
		},
	})

	return &StructuredLogger{
		LogrusLogger: baseLogger,
	}, nil
}

// LogEntry 日志条目
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Stack     string                 `json:"stack,omitempty"`
}

// MultiWriter 多写入器
type MultiWriter struct {
	writers []io.Writer
}

// NewMultiWriter 创建多写入器
func NewMultiWriter(writers ...io.Writer) *MultiWriter {
	return &MultiWriter{
		writers: writers,
	}
}

// Write 写入到所有写入器
func (mw *MultiWriter) Write(p []byte) (n int, err error) {
	for _, writer := range mw.writers {
		n, err = writer.Write(p)
		if err != nil {
			return n, err
		}
	}
	return len(p), nil
}

// RotatingFileWriter 轮换文件写入器
type RotatingFileWriter struct {
	filename    string
	maxSize     int64
	maxBackups  int
	maxAge      int
	currentFile *os.File
}

// NewRotatingFileWriter 创建轮换文件写入器
func NewRotatingFileWriter(filename string, maxSize int64, maxBackups, maxAge int) (*RotatingFileWriter, error) {
	rfw := &RotatingFileWriter{
		filename:   filename,
		maxSize:    maxSize,
		maxBackups: maxBackups,
		maxAge:     maxAge,
	}

	if err := rfw.openFile(); err != nil {
		return nil, err
	}

	return rfw, nil
}

// Write 写入文件
func (rfw *RotatingFileWriter) Write(p []byte) (n int, err error) {
	// 检查是否需要轮换
	if err := rfw.checkRotation(); err != nil {
		return 0, err
	}

	return rfw.currentFile.Write(p)
}

// Close 关闭文件
func (rfw *RotatingFileWriter) Close() error {
	if rfw.currentFile != nil {
		return rfw.currentFile.Close()
	}
	return nil
}

// openFile 打开文件
func (rfw *RotatingFileWriter) openFile() error {
	file, err := os.OpenFile(rfw.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}

	rfw.currentFile = file
	return nil
}

// checkRotation 检查是否需要轮换
func (rfw *RotatingFileWriter) checkRotation() error {
	if rfw.currentFile == nil {
		return rfw.openFile()
	}

	info, err := rfw.currentFile.Stat()
	if err != nil {
		return err
	}

	if info.Size() >= rfw.maxSize {
		return rfw.rotate()
	}

	return nil
}

// rotate 执行文件轮换
func (rfw *RotatingFileWriter) rotate() error {
	// 关闭当前文件
	if err := rfw.currentFile.Close(); err != nil {
		return err
	}

	// 重命名当前文件
	timestamp := time.Now().Format("20060102-150405")
	backupName := fmt.Sprintf("%s.%s", rfw.filename, timestamp)
	if err := os.Rename(rfw.filename, backupName); err != nil {
		return err
	}

	// 清理旧文件
	go rfw.cleanupOldFiles()

	// 创建新文件
	return rfw.openFile()
}

// cleanupOldFiles 清理旧文件
func (rfw *RotatingFileWriter) cleanupOldFiles() {
	dir := filepath.Dir(rfw.filename)
	baseName := filepath.Base(rfw.filename)

	files, err := filepath.Glob(filepath.Join(dir, baseName+".*"))
	if err != nil {
		return
	}

	// 按修改时间排序并删除超过保留数量的文件
	if len(files) > rfw.maxBackups {
		// 简化实现：删除最老的文件
		for i := 0; i < len(files)-rfw.maxBackups; i++ {
			os.Remove(files[i])
		}
	}

	// 删除超过保留天数的文件
	cutoff := time.Now().AddDate(0, 0, -rfw.maxAge)
	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			os.Remove(file)
		}
	}
}

// HTTPLogger HTTP请求日志中间件
type HTTPLogger struct {
	logger Logger
}

// NewHTTPLogger 创建HTTP日志中间件
func NewHTTPLogger(logger Logger) *HTTPLogger {
	return &HTTPLogger{
		logger: logger,
	}
}

// LogRequest 记录HTTP请求
func (hl *HTTPLogger) LogRequest(ctx context.Context, method, path, userAgent, clientIP string, statusCode int, duration time.Duration, requestSize, responseSize int64) {
	fields := map[string]interface{}{
		"method":        method,
		"path":          path,
		"status_code":   statusCode,
		"duration_ms":   duration.Milliseconds(),
		"user_agent":    userAgent,
		"client_ip":     clientIP,
		"request_size":  requestSize,
		"response_size": responseSize,
	}

	logLevel := "info"
	if statusCode >= 400 && statusCode < 500 {
		logLevel = "warn"
	} else if statusCode >= 500 {
		logLevel = "error"
	}

	msg := fmt.Sprintf("%s %s - %d", method, path, statusCode)

	switch logLevel {
	case "warn":
		hl.logger.Warn(ctx, msg, fields)
	case "error":
		hl.logger.Error(ctx, msg, nil, fields)
	default:
		hl.logger.Info(ctx, msg, fields)
	}
}

// AuditLogger 审计日志器
type AuditLogger struct {
	logger Logger
}

// NewAuditLogger 创建审计日志器
func NewAuditLogger(logger Logger) *AuditLogger {
	return &AuditLogger{
		logger: logger.WithFields(map[string]interface{}{
			"log_type": "audit",
		}),
	}
}

// LogUserAction 记录用户操作
func (al *AuditLogger) LogUserAction(ctx context.Context, userID, action, resource string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"user_id":  userID,
		"action":   action,
		"resource": resource,
	}

	for k, v := range details {
		fields[k] = v
	}

	al.logger.Info(ctx, "User action performed", fields)
}

// LogSystemEvent 记录系统事件
func (al *AuditLogger) LogSystemEvent(ctx context.Context, event, component string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"event":     event,
		"component": component,
	}

	for k, v := range details {
		fields[k] = v
	}

	al.logger.Info(ctx, "System event occurred", fields)
}

// LogSecurityEvent 记录安全事件
func (al *AuditLogger) LogSecurityEvent(ctx context.Context, event, severity, userID, clientIP string, details map[string]interface{}) {
	fields := map[string]interface{}{
		"event":     event,
		"severity":  severity,
		"user_id":   userID,
		"client_ip": clientIP,
	}

	for k, v := range details {
		fields[k] = v
	}

	switch strings.ToLower(severity) {
	case "high", "critical":
		al.logger.Error(ctx, "Security event detected", nil, fields)
	case "medium":
		al.logger.Warn(ctx, "Security event detected", fields)
	default:
		al.logger.Info(ctx, "Security event detected", fields)
	}
}
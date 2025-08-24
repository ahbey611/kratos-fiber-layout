package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/wire"
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var ProviderSet = wire.NewSet(
	NewLoggerManager,
)

// ModuleLogger represents a logger for a specific module
type ModuleLogger struct {
	logger               *logrus.Logger
	module               string
	manager              *LoggerManager
	rotateWriter         *lumberjack.Logger
	lastRotation         time.Time
	mu                   sync.RWMutex
	lastRotationFileDate string
}

// LoggerManager manages all module loggers
type LoggerManager struct {
	config         LoggerConfig
	loggers        map[string]*ModuleLogger
	baseDir        string
	stdout         bool
	globalLog      *logrus.Logger
	rotationCtx    context.Context
	cancelFunc     context.CancelFunc
	mu             sync.RWMutex
	rotationFormat string // to store the rotation time format
}

// LoggerConfig holds logger configuration
type LoggerConfig struct {
	Level        string
	Format       string
	LogDir       string
	MaxAge       int
	MaxSize      int
	MaxBackups   int
	Compress     bool
	EnableStdout bool
	// 轮转检查间隔
	RotationCheckInterval time.Duration
	// 日志轮转间隔 (用于测试)
	LogRotationInterval time.Duration
	// 日志文件时间格式
	LogFileTimeFormat string
}

// NewLoggerManager initializes the logger manager with configurable rotation
func NewLoggerManager(config LoggerConfig) (*LoggerManager, error) {
	ctx, cancel := context.WithCancel(context.Background())

	manager := &LoggerManager{
		config:      config,
		loggers:     make(map[string]*ModuleLogger),
		baseDir:     config.LogDir,
		stdout:      config.EnableStdout,
		rotationCtx: ctx,
		cancelFunc:  cancel,
	}

	// 设置默认值
	if manager.config.RotationCheckInterval == 0 {
		manager.config.RotationCheckInterval = 1 * time.Minute
	}
	if manager.config.LogRotationInterval == 0 {
		manager.config.LogRotationInterval = 24 * time.Hour // default daily rotation
	}
	if manager.config.LogFileTimeFormat == "" {
		manager.config.LogFileTimeFormat = "2006-01-02" // default date format
	}

	manager.rotationFormat = manager.config.LogFileTimeFormat

	// Create log directory if it doesn't exist
	if err := os.MkdirAll(config.LogDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Initialize global logger
	manager.globalLog = logrus.New()
	if err := manager.setupLogger(manager.globalLog, "app"); err != nil {
		return nil, fmt.Errorf("failed to setup global logger: %w", err)
	}

	// 启动日志轮转检查器
	go manager.startRotationChecker()

	return manager, nil
}

// startRotationChecker start the log rotation checker
func (lm *LoggerManager) startRotationChecker() {
	ticker := time.NewTicker(lm.config.RotationCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-lm.rotationCtx.Done():
			return
		case <-ticker.C:
			lm.checkAndRotateLogs()
		}
	}
}

// checkAndRotateLogs check and rotate all log files
func (lm *LoggerManager) checkAndRotateLogs() {
	lm.mu.RLock()
	loggers := make([]*ModuleLogger, 0, len(lm.loggers))
	for _, logger := range lm.loggers {
		loggers = append(loggers, logger)
	}
	lm.mu.RUnlock()

	for _, logger := range loggers {
		logger.checkAndRotate()
	}
}

// GetLogger returns a logger for the specified module
func GetLogger(manager *LoggerManager, module string) *ModuleLogger {
	if manager == nil {
		// Fallback to a basic logger if manager is not initialized
		fallbackLogger := logrus.New()
		return &ModuleLogger{logger: fallbackLogger, module: module}
	}

	manager.mu.RLock()
	if logger, exists := manager.loggers[module]; exists {
		manager.mu.RUnlock()
		return logger
	}
	manager.mu.RUnlock()

	manager.mu.Lock()
	defer manager.mu.Unlock()

	// Double-check after acquiring write lock
	if logger, exists := manager.loggers[module]; exists {
		return logger
	}

	// Create new module logger
	moduleLogger := logrus.New()
	rotateWriter, err := manager.createRotateWriter(module)
	if err != nil {
		// Return global logger if module logger setup fails
		return &ModuleLogger{logger: manager.globalLog, module: module, manager: manager}
	}

	if err := manager.setupLoggerWithWriter(moduleLogger, rotateWriter); err != nil {
		// Return global logger if module logger setup fails
		return &ModuleLogger{logger: manager.globalLog, module: module, manager: manager}
	}

	modLogger := &ModuleLogger{
		logger:               moduleLogger,
		module:               module,
		manager:              manager,
		rotateWriter:         rotateWriter,
		lastRotation:         time.Now(),
		lastRotationFileDate: time.Now().Format(manager.config.LogFileTimeFormat),
	}

	manager.loggers[module] = modLogger
	return modLogger
}

func (lm *LoggerManager) GetLogger(module string) *ModuleLogger {
	return GetLogger(lm, module)
}

// createRotateWriter create the rotate writer
func (lm *LoggerManager) createRotateWriter(module string) (*lumberjack.Logger, error) {
	moduleDir := filepath.Join(lm.baseDir, module)
	if err := os.MkdirAll(moduleDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create module log directory %s: %w", moduleDir, err)
	}

	currentTime := time.Now().Format(lm.rotationFormat)
	logFile := filepath.Join(moduleDir, fmt.Sprintf("%s.log", currentTime))

	return &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    lm.config.MaxSize,
		MaxAge:     lm.config.MaxAge,
		MaxBackups: lm.config.MaxBackups,
		Compress:   lm.config.Compress,
	}, nil
}

// setupLogger configures a logrus logger with rotation and formatting
func (lm *LoggerManager) setupLogger(logger *logrus.Logger, module string) error {
	rotateWriter, err := lm.createRotateWriter(module)
	if err != nil {
		return err
	}

	return lm.setupLoggerWithWriter(logger, rotateWriter)
}

// setupLoggerWithWriter use the specified writer to configure the logger
func (lm *LoggerManager) setupLoggerWithWriter(logger *logrus.Logger, rotateWriter *lumberjack.Logger) error {
	// Set log level
	level, err := logrus.ParseLevel(lm.config.Level)
	if err != nil {
		return fmt.Errorf("invalid log level %s: %w", lm.config.Level, err)
	}
	logger.SetLevel(level)

	// Set formatter
	switch lm.config.Format {
	case "json":
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05.000",
			CallerPrettyfier: func(frame *runtime.Frame) (function string, file string) {
				// Get relative path from project root
				filename := frame.File
				if idx := strings.LastIndex(filename, "kratos-fiber-layout"); idx >= 0 {
					filename = filename[idx:]
				}
				return frame.Function, fmt.Sprintf("%s:%d", filename, frame.Line)
			},
		})
	case "text":
		logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05.000",
			FullTimestamp:   true,
			CallerPrettyfier: func(frame *runtime.Frame) (function string, file string) {
				// Get relative path from project root
				filename := frame.File
				if idx := strings.LastIndex(filename, "kratos-fiber-layout"); idx >= 0 {
					filename = filename[idx:]
				}
				return frame.Function, fmt.Sprintf("%s:%d", filename, frame.Line)
			},
		})
	default:
		return fmt.Errorf("unsupported log format: %s", lm.config.Format)
	}

	// Enable caller reporting for accurate file locations
	logger.SetReportCaller(true)

	// Setup output destinations
	var writers []io.Writer
	writers = append(writers, rotateWriter)

	if lm.stdout {
		writers = append(writers, os.Stdout)
	}

	logger.SetOutput(io.MultiWriter(writers...))

	return nil
}

// checkAndRotate check and rotate the current module's log
func (ml *ModuleLogger) checkAndRotate() {
	ml.mu.Lock()
	defer ml.mu.Unlock()

	now := time.Now()

	if now.Format(ml.manager.rotationFormat) == ml.lastRotationFileDate {
		return
	}

	// add debug log
	ml.logger.Infof("Starting log rotation for module %s", ml.module)

	// create new rotate writer
	newRotateWriter, err := ml.manager.createRotateWriter(ml.module)
	if err != nil {
		// record error but not interrupt the log function
		ml.logger.Errorf("Failed to create new rotate writer for module %s: %v", ml.module, err)
		return
	}

	// update the log output
	var writers []io.Writer
	writers = append(writers, newRotateWriter)

	if ml.manager.stdout {
		writers = append(writers, os.Stdout)
	}

	ml.logger.SetOutput(io.MultiWriter(writers...))

	// close the old rotate writer
	if ml.rotateWriter != nil {
		if err := ml.rotateWriter.Close(); err != nil {
			ml.logger.Errorf("Failed to close old rotate writer for module %s: %v", ml.module, err)
		}
	}

	// update the status
	ml.rotateWriter = newRotateWriter
	ml.lastRotation = now

	ml.logger.Infof("Log rotated to new file at: %s", now.Format(ml.manager.rotationFormat))
}

// Close close the logger manager
func (lm *LoggerManager) Close() {
	lm.cancelFunc()

	lm.mu.Lock()
	defer lm.mu.Unlock()

	for _, logger := range lm.loggers {
		if logger.rotateWriter != nil {
			if err := logger.rotateWriter.Close(); err != nil {
				logger.logger.Errorf("Failed to close old rotate writer for module %s: %v", logger.module, err)
			}
		}
	}
}

// GetGlobalLogger returns the global logger
func GetGlobalLogger(manager *LoggerManager) *logrus.Logger {
	if manager == nil {
		return logrus.New()
	}
	return manager.globalLog
}

// WithRequestID adds request ID to log context
func (ml *ModuleLogger) WithRequestID(requestID string) *logrus.Entry {
	return ml.logger.WithField("request_id", requestID)
}

// WithFields adds multiple fields to log context
func (ml *ModuleLogger) WithFields(fields map[string]interface{}) *logrus.Entry {
	return ml.logger.WithFields(fields).WithField("module", ml.module)
}

// WithModule adds module name to log context
func (ml *ModuleLogger) WithModule() *logrus.Entry {
	return ml.logger.WithField("module", ml.module)
}

func (ml *ModuleLogger) WithAll(fctx *fiber.Ctx, fields map[string]interface{}) *logrus.Entry {
	ctx := fctx.Context()
	requestID := ctx.Value("requestid")
	if requestID == nil {
		requestID = ""
	}
	fields["request_id"] = requestID.(string)
	fields["module"] = ml.module
	return ml.logger.WithFields(fields)
}

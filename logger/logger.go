package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger 自定义日志结构
type Logger struct {
	level      LogLevel
	console    *log.Logger
	file       *log.Logger
	fileWriter *os.File
}

var defaultLogger *Logger

// Init 初始化日志系统
func Init(logDir string, level LogLevel) error {
	// 创建日志目录
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %v", err)
	}

	// 生成日志文件名（按日期）
	dateStr := time.Now().Format("2006-01-02")
	logFile := filepath.Join(logDir, fmt.Sprintf("app_%s.log", dateStr))

	// 打开日志文件
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return fmt.Errorf("failed to open log file: %v", err)
	}

	// 控制台输出（带颜色）
	consoleWriter := os.Stdout

	// 同时输出到控制台和文件
	multiWriter := io.MultiWriter(consoleWriter, file)

	defaultLogger = &Logger{
		level:      level,
		console:    log.New(consoleWriter, "", 0),
		file:       log.New(multiWriter, "", log.LstdFlags),
		fileWriter: file,
	}

	Info("Logger initialized successfully")
	return nil
}

// Close 关闭日志文件
func Close() {
	if defaultLogger != nil && defaultLogger.fileWriter != nil {
		defaultLogger.fileWriter.Close()
	}
}

// log 内部日志记录方法
func (l *Logger) log(level LogLevel, format string, v ...interface{}) {
	if level < l.level {
		return
	}

	msg := fmt.Sprintf(format, v...)
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logLine := fmt.Sprintf("[%s] %s %s", timestamp, level.String(), msg)

	// 输出到文件（带时间戳）
	l.file.Println(logLine)

	// 控制台带颜色输出
	if l.console != nil {
		coloredLevel := colorize(level, level.String())
		coloredLine := fmt.Sprintf("[%s] %s %s", timestamp, coloredLevel, msg)
		l.console.Println(coloredLine)
	}
}

// 颜色代码
func colorize(level LogLevel, text string) string {
	const (
		colorReset  = "\033[0m"
		colorRed    = "\033[31m"
		colorGreen  = "\033[32m"
		colorYellow = "\033[33m"
		colorBlue   = "\033[34m"
		colorPurple = "\033[35m"
	)

	switch level {
	case DEBUG:
		return colorBlue + text + colorReset
	case INFO:
		return colorGreen + text + colorReset
	case WARN:
		return colorYellow + text + colorReset
	case ERROR, FATAL:
		return colorRed + text + colorReset
	default:
		return text
	}
}

// Debug 调试日志
func Debug(format string, v ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.log(DEBUG, format, v...)
	}
}

// Info 信息日志
func Info(format string, v ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.log(INFO, format, v...)
	}
}

// Warn 警告日志
func Warn(format string, v ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.log(WARN, format, v...)
	}
}

// Error 错误日志
func Error(format string, v ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.log(ERROR, format, v...)
	}
}

// Fatal 致命错误日志
func Fatal(format string, v ...interface{}) {
	if defaultLogger != nil {
		defaultLogger.log(FATAL, format, v...)
	}
	os.Exit(1)
}

// GetLogLevel 从字符串获取日志级别
func GetLogLevel(level string) LogLevel {
	switch level {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	case "fatal":
		return FATAL
	default:
		return INFO
	}
}

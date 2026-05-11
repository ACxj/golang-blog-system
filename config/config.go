package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 应用配置结构体
type Config struct {
	// 服务器配置
	Server ServerConfig
	// 数据库配置
	Database DatabaseConfig
	// 日志配置
	Log LogConfig
	// JWT配置
	JWT JWTConfig
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port string
	Mode string // debug 或 release
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	// SQLite 专用
	DBPath string
	// 是否开启调试模式
	Debug bool
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string // debug, info, warn, error, fatal
	Dir    string
	Format string // text 或 json
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string
	Expire int // 过期时间（小时）
}

// GlobalConfig 全局配置实例
var GlobalConfig *Config

// Load 加载配置
func Load() (*Config, error) {
	// 先加载 .env 文件（如果存在）
	loadEnvFile(".env")

	cfg := &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", "8080"),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "sqlite"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", ""),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "blog_system"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			DBPath:   getEnv("DB_PATH", "blog.db"),
			Debug:    getEnvBool("GORM_DEBUG", false),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Dir:    getEnv("LOG_DIR", "logs"),
			Format: getEnv("LOG_FORMAT", "text"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			Expire: getEnvInt("JWT_EXPIRE", 24),
		},
	}

	GlobalConfig = cfg
	return cfg, nil
}

// loadEnvFile 加载 .env 文件
func loadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		// 文件不存在不报错
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 去除可能的引号
		value = strings.Trim(value, `"'`)

		// 设置环境变量
		os.Setenv(key, value)
	}

	return scanner.Err()
}

// getEnv 获取环境变量，如果不存在返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool 获取布尔类型的环境变量
func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return b
}

// getEnvInt 获取整数类型的环境变量
func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return i
}

// Validate 验证配置是否有效
func (c *Config) Validate() error {
	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}
	if c.JWT.Secret == "" {
		return fmt.Errorf("jwt secret is required")
	}
	if c.Server.Mode == "release" && c.JWT.Secret == "your-secret-key-change-in-production" {
		return fmt.Errorf("JWT_SECRET must be set in production mode")
	}
	if len(c.JWT.Secret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters long")
	}
	return nil
}

// IsDebug 是否为调试模式
func (c *Config) IsDebug() bool {
	return c.Server.Mode == "debug"
}

// IsProduction 是否为生产模式
func (c *Config) IsProduction() bool {
	return c.Server.Mode == "release"
}

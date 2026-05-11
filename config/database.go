package config

import (
	"blog_system/logger"
	"blog_system/models"
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() *gorm.DB {
	var err error
	cfg := GlobalConfig.Database

	// 根据环境设置 GORM 日志级别
	logMode := gormlogger.Silent
	if cfg.Debug {
		logMode = gormlogger.Info
	}

	// 根据驱动类型选择数据库
	switch cfg.Driver {
	case "sqlite":
		DB, err = gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
			Logger: gormlogger.Default.LogMode(logMode),
		})
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger: gormlogger.Default.LogMode(logMode),
		})
	default:
		logger.Fatal("Unsupported database driver: %s", cfg.Driver)
	}

	if err != nil {
		logger.Fatal("Failed to connect to database: %v", err)
	}

	err = DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
	if err != nil {
		logger.Fatal("Failed to migrate database: %v", err)
	}

	logger.Info("Database connected and migrated successfully [driver: %s]", cfg.Driver)
	return DB
}

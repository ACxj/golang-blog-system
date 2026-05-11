package main

import (
	"blog_system/config"
	"blog_system/handlers"
	"blog_system/logger"
	"blog_system/middleware"
	"blog_system/routes"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}

	// 初始化日志系统
	if err := logger.Init(cfg.Log.Dir, logger.GetLogLevel(cfg.Log.Level)); err != nil {
		panic(err)
	}
	defer logger.Close()

	logger.Info("Configuration loaded successfully")
	logger.Debug("Server mode: %s, Port: %s", cfg.Server.Mode, cfg.Server.Port)

	// 初始化数据库
	config.InitDB()

	// 初始化处理器
	userHandler := handlers.NewUserHandler()
	postHandler := handlers.NewPostHandler()
	commentHandler := handlers.NewCommentHandler()

	// 初始化路由
	router := routes.NewRouter(userHandler, postHandler, commentHandler)

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 禁用 Gin 的默认日志（使用我们自己的日志中间件）
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.RateLimitMiddleware(middleware.RateLimitConfig{
		Limit:      100,
		WindowSecs: 60,
	}))
	r.Use(middleware.Logger())
	r.Use(middleware.UnifiedErrorHandler())

	// 配置路由
	router.Setup(r)

	logger.Info("Server starting on :%s", cfg.Server.Port)
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal("Failed to start server: %v", err)
	}
}

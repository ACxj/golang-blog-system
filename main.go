package main

import (
	"blog_system/config"
	"blog_system/handlers"
	"blog_system/logger"
	"blog_system/middleware"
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

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 禁用 Gin 的默认日志（使用我们自己的）
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(customLogger())
	r.Use(errorHandler())

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), userHandler.GetProfile)
		}

		posts := api.Group("/posts")
		{
			posts.GET("", postHandler.GetPosts)
			posts.GET("/:id", postHandler.GetPost)
			posts.POST("", middleware.AuthMiddleware(), postHandler.CreatePost)
			posts.PUT("/:id", middleware.AuthMiddleware(), postHandler.UpdatePost)
			posts.DELETE("/:id", middleware.AuthMiddleware(), postHandler.DeletePost)
		}

		api.GET("/comments", commentHandler.GetCommentsByPost)
		api.POST("/comments", middleware.AuthMiddleware(), commentHandler.CreateComment)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	logger.Info("Server starting on :%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		logger.Fatal("Failed to start server: %v", err)
	}
}

// customLogger 自定义 Gin 日志中间件
func customLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		// 根据状态码选择日志级别
		if statusCode >= 500 {
			logger.Error("[HTTP] %s | %3d | %13v | %15s | %s",
				method, statusCode, latency, clientIP, path)
		} else if statusCode >= 400 {
			logger.Warn("[HTTP] %s | %3d | %13v | %15s | %s",
				method, statusCode, latency, clientIP, path)
		} else {
			logger.Info("[HTTP] %s | %3d | %13v | %15s | %s",
				method, statusCode, latency, clientIP, path)
		}
	}
}

func errorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			logger.Error("Request error: %v", err.Error())

			c.JSON(-1, gin.H{
				"error": err.Error(),
			})
		}
	}
}

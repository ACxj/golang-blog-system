package routes

import (
	"blog_system/handlers"
	"blog_system/middleware"
	"time"

	"github.com/gin-gonic/gin"
)

type Router struct {
	userHandler    *handlers.UserHandler
	postHandler    *handlers.PostHandler
	commentHandler *handlers.CommentHandler
}

func NewRouter(userHandler *handlers.UserHandler, postHandler *handlers.PostHandler, commentHandler *handlers.CommentHandler) *Router {
	return &Router{
		userHandler:    userHandler,
		postHandler:    postHandler,
		commentHandler: commentHandler,
	}
}

func (r *Router) Setup(engine *gin.Engine) {
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	api := engine.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.userHandler.Register)
			auth.POST("/login", r.userHandler.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), r.userHandler.GetProfile)
		}

		posts := api.Group("/posts")
		{
			posts.GET("", r.postHandler.GetPosts)
			posts.GET("/:id", r.postHandler.GetPost)
			posts.POST("", middleware.AuthMiddleware(), r.postHandler.CreatePost)
			posts.PUT("/:id", middleware.AuthMiddleware(), r.postHandler.UpdatePost)
			posts.DELETE("/:id", middleware.AuthMiddleware(), r.postHandler.DeletePost)
		}

		api.GET("/comments", r.commentHandler.GetCommentsByPost)
		api.POST("/comments", middleware.AuthMiddleware(), r.commentHandler.CreateComment)
	}
}

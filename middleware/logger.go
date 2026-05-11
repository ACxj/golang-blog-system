package middleware

import (
	"blog_system/logger"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	RequestIDKey     = "X-Request-ID"
	ContextRequestID = "request_id"
)

type ErrorResponse struct {
	Success   bool   `json:"success"`
	Error     string `json:"error"`
	RequestID string `json:"request_id,omitempty"`
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set(ContextRequestID, requestID)
		c.Header("X-Request-ID", requestID)

		c.Next()
	}
}

func UnifiedErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			requestID, _ := c.Get(ContextRequestID)

			logger.Error("[%s] Request error: %v", requestID, err.Error())

			if c.Writer.Written() {
				return
			}

			statusCode := c.Writer.Status()
			if statusCode == 0 || statusCode == -1 {
				statusCode = 500
			}

			c.JSON(statusCode, ErrorResponse{
				Success:   false,
				Error:     err.Error(),
				RequestID: requestID.(string),
			})
		}
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		requestID, _ := c.Get(ContextRequestID)

		if raw != "" {
			path = path + "?" + raw
		}

		logMsg := "[%s] %s | %3d | %13v | %15s | %s"

		if statusCode >= 500 {
			logger.Error(logMsg, requestID, method, statusCode, latency, clientIP, path)
		} else if statusCode >= 400 {
			logger.Warn(logMsg, requestID, method, statusCode, latency, clientIP, path)
		} else {
			logger.Info(logMsg, requestID, method, statusCode, latency, clientIP, path)
		}
	}
}

func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(ContextRequestID); exists {
		return requestID.(string)
	}
	return ""
}

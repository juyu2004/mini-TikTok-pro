package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
)

// Logger 日志中间件
func Logger(log *logger.Logger) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 计算耗时
		latency := time.Since(start)

		// 获取请求ID
		requestID, _ := c.Get("request_id")

		// 记录日志
		log.Info("HTTP Request",
			"method", c.Request.Method,
			"path", path,
			"query", raw,
			"status", c.Writer.Status(),
			"latency", latency,
			"client_ip", c.ClientIP(),
			"user_agent", c.Request.UserAgent(),
			"request_id", requestID,
		)
	})
}

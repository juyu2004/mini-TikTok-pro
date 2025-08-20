package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/minitiktok/mini-tiktok-pro/cmd/gateway/handlers"
	"github.com/minitiktok/mini-tiktok-pro/internal/config"
	"github.com/minitiktok/mini-tiktok-pro/internal/database"
	"github.com/minitiktok/mini-tiktok-pro/pkg/auth"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(cfg.Log.Level, cfg.Log.Format); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// 初始化数据库连接
	if err := database.Init(cfg); err != nil {
		logger.Fatal("Failed to connect to database", logger.ErrorField(err))
	}
	defer database.Close()

	// 初始化JWT管理器
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, time.Duration(cfg.JWT.ExpireHours)*time.Hour)

	// 初始化用户处理器
	userHandler, err := handlers.NewUserHandler(jwtManager)
	if err != nil {
		logger.Fatal("Failed to initialize user handler", logger.ErrorField(err))
	}

	// 初始化视频处理器
	videoHandler, err := handlers.NewVideoHandler()
	if err != nil {
		logger.Fatal("Failed to initialize video handler", logger.ErrorField(err))
	}

	// 设置Gin模式
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	router := gin.New()

	// 中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Unix(),
		})
	})

	// API路由
	api := router.Group("/api/v1")
	{
		// 用户相关API
		users := api.Group("/users")
		{
			users.POST("/register", userHandler.Register)
			users.POST("/login", userHandler.Login)
			users.GET("/:id", userHandler.GetUser)
		}

		// 需要认证的API
		authenticated := api.Group("/")
		authenticated.Use(authMiddleware(jwtManager))
		{
			// 用户相关
			authenticated.GET("/me", userHandler.GetCurrentUser)
			authenticated.PUT("/me", userHandler.UpdateCurrentUser)

			// 视频相关API
			authenticated.GET("/videos", videoHandler.GetVideos)
			authenticated.POST("/videos", videoHandler.UploadVideo)
			authenticated.GET("/videos/:id", videoHandler.GetVideo)
			authenticated.PUT("/videos/:id", videoHandler.UpdateVideo)
			authenticated.DELETE("/videos/:id", videoHandler.DeleteVideo)
			authenticated.GET("/user-videos/:user_id", videoHandler.GetUserVideos)

			// 社交相关API
			authenticated.GET("/social/followers", getFollowersHandler)
			authenticated.GET("/social/following", getFollowingHandler)
			authenticated.POST("/social/follow/:id", followUserHandler)
			authenticated.DELETE("/social/follow/:id", unfollowUserHandler)

			// 消息相关API
			authenticated.GET("/messages", getMessagesHandler)
			authenticated.POST("/messages", sendMessageHandler)

			// 推荐相关API
			authenticated.GET("/recommendations", getRecommendationsHandler)
		}
	}

	// 启动服务器
	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(cfg.Server.GatewayPort),
		Handler: router,
	}

	// 优雅关闭
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", logger.ErrorField(err))
		}
	}()

	logger.Info("Server started", logger.String("port", strconv.Itoa(cfg.Server.GatewayPort)))

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", logger.ErrorField(err))
	}

	logger.Info("Server exited")
}

// 认证中间件
func authMiddleware(jwtManager *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// 简单的token验证（实际应该验证JWT）
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
			c.Abort()
			return
		}

		// 设置模拟用户ID
		c.Set("user_id", int64(1))
		c.Next()
	}
}

// 其他处理器函数（待集成）

func getFollowersHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get followers endpoint - TODO: integrate with social service"})
}

func getFollowingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get following endpoint - TODO: integrate with social service"})
}

func followUserHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Follow user endpoint - TODO: integrate with social service"})
}

func unfollowUserHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Unfollow user endpoint - TODO: integrate with social service"})
}

func getMessagesHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get messages endpoint - TODO: integrate with message service"})
}

func sendMessageHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Send message endpoint - TODO: integrate with message service"})
}

func getRecommendationsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Get recommendations endpoint - TODO: integrate with recommendation service"})
}

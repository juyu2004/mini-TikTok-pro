package main

import (
	"fmt"
	"net"
	"os"

	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/internal/config"
	"github.com/minitiktok/mini-tiktok-pro/internal/database"
	"github.com/minitiktok/mini-tiktok-pro/internal/repository"
	"github.com/minitiktok/mini-tiktok-pro/internal/service"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/grpc"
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

	// 初始化数据库
	if err := database.Init(cfg); err != nil {
		logger.Fatal("Failed to connect to database", logger.ErrorField(err))
	}
	defer database.Close()

	// 初始化存储库
	db := database.GetDB()
	userRepo := repository.NewUserRepository(db)
	videoRepo := repository.NewVideoRepository(db)

	// 初始化服务
	videoService := service.NewVideoService(videoRepo, userRepo)

	// 创建gRPC服务器
	grpcServer := grpc.NewServer()

	// 注册服务
	api.RegisterVideoServiceServer(grpcServer, videoService.(api.VideoServiceServer))

	// 启动服务器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.VideoServicePort))
	if err != nil {
		logger.Fatal("Failed to listen", logger.ErrorField(err))
	}

	logger.Info("Video service started", 
		logger.String("address", fmt.Sprintf(":%d", cfg.Server.VideoServicePort)))

	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatal("Failed to serve", logger.ErrorField(err))
	}
}


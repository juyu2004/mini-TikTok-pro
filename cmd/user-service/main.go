package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/internal/config"
	"github.com/minitiktok/mini-tiktok-pro/internal/database"
	"github.com/minitiktok/mini-tiktok-pro/internal/repository"
	"github.com/minitiktok/mini-tiktok-pro/internal/service"
	"github.com/minitiktok/mini-tiktok-pro/pkg/auth"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var (
	Version   = "1.0.0"
	BuildTime = "unknown"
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

	logger.Info("Starting User Service",
		logger.String("version", Version),
		logger.String("build_time", BuildTime),
		logger.String("env", cfg.App.Env),
	)

	// 初始化数据库
	if err := database.Init(cfg); err != nil {
		logger.Fatal("Failed to initialize database", logger.ErrorField(err))
	}

	// 创建gRPC服务器
	grpcServer := grpc.NewServer()

	// 初始化JWT管理器
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, time.Duration(cfg.JWT.ExpireHours)*time.Hour)

	// 初始化仓库层
	userRepo := repository.NewUserRepository(database.DB)

	// 初始化服务层
	userService := service.NewUserService(userRepo, jwtManager)

	// 注册gRPC服务
	api.RegisterUserServiceServer(grpcServer, userService.(api.UserServiceServer))

	// 启用反射服务（用于调试）
	reflection.Register(grpcServer)

	// 创建监听器
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Server.UserServicePort))
	if err != nil {
		logger.Fatal("Failed to listen", logger.ErrorField(err))
	}

	// 启动gRPC服务器
	go func() {
		logger.Info("Starting gRPC server", logger.String("addr", lis.Addr().String()))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("Failed to serve gRPC", logger.ErrorField(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down User Service...")

	// 优雅关闭
	grpcServer.GracefulStop()

	logger.Info("User Service exited")
}

package grpc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/minitiktok/mini-tiktok-pro/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// ClientManager gRPC客户端管理器
type ClientManager struct {
	connections map[string]*grpc.ClientConn
	config      *Config
	mutex       sync.RWMutex
}

// Config gRPC客户端配置
type Config struct {
	UserServiceAddr     string
	VideoServiceAddr    string
	SocialServiceAddr   string
	MessageServiceAddr  string
	ConnectTimeout      time.Duration
	RequestTimeout      time.Duration
}

// NewClientManager 创建gRPC客户端管理器
func NewClientManager(config *Config) *ClientManager {
	return &ClientManager{
		connections: make(map[string]*grpc.ClientConn),
		config:      config,
	}
}

// GetUserServiceClient 获取用户服务客户端
func (cm *ClientManager) GetUserServiceClient() (api.UserServiceClient, error) {
	conn, err := cm.getConnection("user-service", cm.config.UserServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to get user service connection: %w", err)
	}
	return api.NewUserServiceClient(conn), nil
}

// GetVideoServiceClient 获取视频服务客户端
func (cm *ClientManager) GetVideoServiceClient() (interface{}, error) {
	conn, err := cm.getConnection("video-service", cm.config.VideoServiceAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to get video service connection: %w", err)
	}
	// TODO: 实现视频服务客户端
	return conn, nil
}

// getConnection 获取或创建gRPC连接
func (cm *ClientManager) getConnection(serviceName, addr string) (*grpc.ClientConn, error) {
	cm.mutex.RLock()
	if conn, exists := cm.connections[serviceName]; exists {
		cm.mutex.RUnlock()
		return conn, nil
	}
	cm.mutex.RUnlock()

	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	// 双重检查
	if conn, exists := cm.connections[serviceName]; exists {
		return conn, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), cm.config.ConnectTimeout)
	defer cancel()

	// 创建gRPC连接
	conn, err := grpc.DialContext(ctx, addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                30 * time.Second,
			Timeout:             5 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s at %s: %w", serviceName, addr, err)
	}

	cm.connections[serviceName] = conn
	return conn, nil
}

// Close 关闭所有连接
func (cm *ClientManager) Close() error {
	cm.mutex.Lock()
	defer cm.mutex.Unlock()

	var lastErr error
	for serviceName, conn := range cm.connections {
		if err := conn.Close(); err != nil {
			lastErr = fmt.Errorf("failed to close %s connection: %w", serviceName, err)
		}
		delete(cm.connections, serviceName)
	}

	return lastErr
}

// HealthCheck 健康检查
func (cm *ClientManager) HealthCheck() map[string]bool {
	cm.mutex.RLock()
	defer cm.mutex.RUnlock()

	health := make(map[string]bool)
	for serviceName, conn := range cm.connections {
		state := conn.GetState()
		health[serviceName] = state.String() == "READY"
	}

	return health
}

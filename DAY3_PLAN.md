# 第三天开发计划：用户服务与API网关集成

## 开发目标

将用户服务与API网关进行集成，实现真实的用户API调用，完成用户注册、登录、信息管理等功能的端到端测试。

## 具体任务

### 1. 实现gRPC客户端连接管理
**文件**: `pkg/grpc/client.go`
- 创建gRPC客户端连接池
- 实现服务发现机制
- 添加连接重试和健康检查
- 实现负载均衡

### 2. 更新API网关用户处理器
**文件**: `cmd/gateway/handlers/user_handler.go`
- 实现真实的用户注册API
- 实现真实的用户登录API
- 实现用户信息获取API
- 实现用户信息更新API
- 添加参数验证和错误处理

### 3. 实现认证中间件
**文件**: `cmd/gateway/middleware/auth.go`
- JWT令牌验证
- 用户上下文传递
- 权限检查
- 错误处理

### 4. 更新API网关主程序
**文件**: `cmd/gateway/main.go`
- 集成gRPC客户端
- 注册用户处理器
- 添加认证中间件
- 实现优雅关闭

### 5. 创建集成测试
**文件**: `scripts/test_integration.sh`
- 用户服务启动测试
- API网关集成测试
- 端到端功能测试
- 性能基准测试

## 代码实现

### 1. gRPC客户端管理

```go
// pkg/grpc/client.go
package grpc

import (
    "context"
    "time"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

type ClientManager struct {
    connections map[string]*grpc.ClientConn
    config      *Config
}

type Config struct {
    UserServiceAddr     string
    VideoServiceAddr    string
    SocialServiceAddr   string
    MessageServiceAddr  string
    ConnectTimeout      time.Duration
    RequestTimeout      time.Duration
}

func NewClientManager(config *Config) *ClientManager {
    return &ClientManager{
        connections: make(map[string]*grpc.ClientConn),
        config:      config,
    }
}

func (cm *ClientManager) GetUserServiceClient() (api.UserServiceClient, error) {
    conn, err := cm.getConnection("user-service", cm.config.UserServiceAddr)
    if err != nil {
        return nil, err
    }
    return api.NewUserServiceClient(conn), nil
}

func (cm *ClientManager) getConnection(serviceName, addr string) (*grpc.ClientConn, error) {
    if conn, exists := cm.connections[serviceName]; exists {
        return conn, nil
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), cm.config.ConnectTimeout)
    defer cancel()
    
    conn, err := grpc.DialContext(ctx, addr, 
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithBlock(),
    )
    if err != nil {
        return nil, err
    }
    
    cm.connections[serviceName] = conn
    return conn, nil
}
```

### 2. 用户处理器实现

```go
// cmd/gateway/handlers/user_handler.go
package handlers

import (
    "context"
    "net/http"
    "strconv"
    
    "github.com/gin-gonic/gin"
    "github.com/minitiktok/mini-tiktok-pro/api"
    "github.com/minitiktok/mini-tiktok-pro/pkg/grpc"
    "github.com/minitiktok/mini-tiktok-pro/pkg/logger"
)

type UserHandler struct {
    clientManager *grpc.ClientManager
    logger        *logger.Logger
}

func NewUserHandler(clientManager *grpc.ClientManager, logger *logger.Logger) *UserHandler {
    return &UserHandler{
        clientManager: clientManager,
        logger:        logger,
    }
}

func (h *UserHandler) Register(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required,min=3,max=20"`
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required,min=6"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    client, err := h.clientManager.GetUserServiceClient()
    if err != nil {
        h.logger.Error("Failed to get user service client", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Service unavailable"})
        return
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    resp, err := client.Register(ctx, &api.RegisterRequest{
        Username: req.Username,
        Email:    req.Email,
        Password: req.Password,
    })
    
    if err != nil {
        h.logger.Error("User registration failed", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
        return
    }
    
    c.JSON(http.StatusCreated, gin.H{
        "message": "User registered successfully",
        "user_id": resp.User.Id,
        "token":   resp.AccessToken,
    })
}

func (h *UserHandler) Login(c *gin.Context) {
    var req struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }
    
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    client, err := h.clientManager.GetUserServiceClient()
    if err != nil {
        h.logger.Error("Failed to get user service client", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Service unavailable"})
        return
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    resp, err := client.Login(ctx, &api.LoginRequest{
        Username: req.Username,
        Password: req.Password,
    })
    
    if err != nil {
        h.logger.Error("User login failed", "error", err)
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "message": "Login successful",
        "user":    resp.User,
        "token":   resp.AccessToken,
    })
}

func (h *UserHandler) GetUser(c *gin.Context) {
    userID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }
    
    client, err := h.clientManager.GetUserServiceClient()
    if err != nil {
        h.logger.Error("Failed to get user service client", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Service unavailable"})
        return
    }
    
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    resp, err := client.GetUser(ctx, &api.GetUserRequest{
        Id: userID,
    })
    
    if err != nil {
        h.logger.Error("Get user failed", "error", err)
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "user": resp.User,
    })
}
```

### 3. 认证中间件实现

```go
// cmd/gateway/middleware/auth.go
package middleware

import (
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
    "github.com/minitiktok/mini-tiktok-pro/pkg/auth"
)

type AuthMiddleware struct {
    jwtManager *auth.JWTManager
}

func NewAuthMiddleware(jwtManager *auth.JWTManager) *AuthMiddleware {
    return &AuthMiddleware{
        jwtManager: jwtManager,
    }
}

func (am *AuthMiddleware) Authenticate() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token format"})
            c.Abort()
            return
        }
        
        claims, err := am.jwtManager.ValidateToken(tokenString)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        // 将用户信息存储到上下文中
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        
        c.Next()
    }
}

func (am *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.Next()
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.Next()
            return
        }
        
        claims, err := am.jwtManager.ValidateToken(tokenString)
        if err != nil {
            c.Next()
            return
        }
        
        c.Set("user_id", claims.UserID)
        c.Set("username", claims.Username)
        
        c.Next()
    }
}
```

### 4. 更新API网关主程序

```go
// cmd/gateway/main.go (更新)
package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/minitiktok/mini-tiktok-pro/internal/config"
    "github.com/minitiktok/mini-tiktok-pro/internal/database"
    "github.com/minitiktok/mini-tiktok-pro/pkg/auth"
    "github.com/minitiktok/mini-tiktok-pro/pkg/grpc"
    "github.com/minitiktok/mini-tiktok-pro/pkg/logger"
    "cmd/gateway/handlers"
    "cmd/gateway/middleware"
)

func main() {
    // 加载配置
    cfg := config.Load()
    
    // 初始化日志
    log := logger.New(cfg.Log.Level)
    
    // 初始化数据库连接
    db, err := database.New(cfg.Database)
    if err != nil {
        log.Fatal("Failed to connect to database", "error", err)
    }
    
    // 初始化JWT管理器
    jwtManager := auth.NewJWTManager(cfg.JWT.Secret, time.Duration(cfg.JWT.Expiration)*time.Hour)
    
    // 初始化gRPC客户端管理器
    clientManager := grpc.NewClientManager(&grpc.Config{
        UserServiceAddr:    cfg.Services.UserService,
        VideoServiceAddr:   cfg.Services.VideoService,
        SocialServiceAddr:  cfg.Services.SocialService,
        MessageServiceAddr: cfg.Services.MessageService,
        ConnectTimeout:     5 * time.Second,
        RequestTimeout:     10 * time.Second,
    })
    
    // 初始化处理器
    userHandler := handlers.NewUserHandler(clientManager, log)
    
    // 初始化中间件
    authMiddleware := middleware.NewAuthMiddleware(jwtManager)
    
    // 设置Gin模式
    if cfg.App.Environment == "production" {
        gin.SetMode(gin.ReleaseMode)
    }
    
    // 创建路由
    router := gin.New()
    
    // 中间件
    router.Use(gin.Logger())
    router.Use(gin.Recovery())
    router.Use(middleware.CORS())
    router.Use(middleware.RequestID())
    router.Use(middleware.Logger(log))
    router.Use(middleware.Metrics())
    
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
            users.PUT("/profile", authMiddleware.Authenticate(), userHandler.UpdateProfile)
        }
        
        // 需要认证的API
        authenticated := api.Group("/")
        authenticated.Use(authMiddleware.Authenticate())
        {
            // 用户相关
            authenticated.GET("/me", userHandler.GetCurrentUser)
            authenticated.PUT("/me", userHandler.UpdateCurrentUser)
            
            // 其他服务API (暂时返回模拟数据)
            authenticated.GET("/videos", handlers.GetVideos)
            authenticated.POST("/videos", handlers.CreateVideo)
            authenticated.GET("/videos/:id", handlers.GetVideo)
            authenticated.DELETE("/videos/:id", handlers.DeleteVideo)
            
            authenticated.GET("/social/followers", handlers.GetFollowers)
            authenticated.GET("/social/following", handlers.GetFollowing)
            authenticated.POST("/social/follow/:id", handlers.FollowUser)
            authenticated.DELETE("/social/follow/:id", handlers.UnfollowUser)
            
            authenticated.GET("/messages", handlers.GetMessages)
            authenticated.POST("/messages", handlers.SendMessage)
            
            authenticated.GET("/recommendations", handlers.GetRecommendations)
        }
    }
    
    // 启动服务器
    srv := &http.Server{
        Addr:    ":" + cfg.App.Port,
        Handler: router,
    }
    
    // 优雅关闭
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Failed to start server", "error", err)
        }
    }()
    
    log.Info("Server started", "port", cfg.App.Port)
    
    // 等待中断信号
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    log.Info("Shutting down server...")
    
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown", "error", err)
    }
    
    log.Info("Server exited")
}
```

## 测试计划

### 1. 单元测试
```bash
# 测试gRPC客户端
go test ./pkg/grpc

# 测试用户处理器
go test ./cmd/gateway/handlers

# 测试认证中间件
go test ./cmd/gateway/middleware
```

### 2. 集成测试
```bash
# 启动用户服务
go run cmd/user-service/main.go

# 启动API网关
go run cmd/gateway/main.go

# 运行集成测试
./scripts/test_integration.sh
```

### 3. 端到端测试
```bash
# 测试用户注册
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"123456"}'

# 测试用户登录
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"123456"}'

# 测试获取用户信息
curl -X GET http://localhost:8080/api/v1/users/1 \
  -H "Authorization: Bearer <token>"
```

## 预期效果

### 功能效果
- 用户注册功能正常工作
- 用户登录返回JWT令牌
- 用户信息获取和更新正常
- 认证中间件正确验证令牌
- API网关正确路由到用户服务

### 性能效果
- API响应时间 < 100ms
- 并发用户支持 > 1000
- 错误率 < 1%

### 架构效果
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Client   │───▶│  API Gateway    │───▶│  User Service   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
                              │                        │
                              ▼                        ▼
                       ┌─────────────────┐    ┌─────────────────┐
                       │  JWT Auth       │    │   PostgreSQL    │
                       └─────────────────┘    └─────────────────┘
```

## 完成标准

1. **功能完整性**: 所有用户相关API正常工作
2. **错误处理**: 完善的错误处理和日志记录
3. **性能要求**: 满足性能基准测试要求
4. **代码质量**: 通过代码审查和测试覆盖
5. **文档完整**: 更新API文档和部署文档

## 下一步计划

完成第三天任务后，将进入第四天：视频服务核心功能实现，包括视频上传、存储、处理等功能。

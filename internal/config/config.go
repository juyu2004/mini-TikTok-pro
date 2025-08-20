package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config 应用配置结构
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	MinIO    MinIOConfig
	RabbitMQ RabbitMQConfig
	Consul   ConsulConfig
	JWT      JWTConfig
	Server   ServerConfig
	Services ServicesConfig
	Log      LogConfig
	Monitor  MonitorConfig
	Upload   UploadConfig
	Email    EmailConfig
	Security SecurityConfig
}

// AppConfig 应用基础配置
type AppConfig struct {
	Env     string
	Debug   bool
	Name    string
	Version string
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

// MinIOConfig MinIO配置
type MinIOConfig struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
	Region    string
}

// RabbitMQConfig RabbitMQ配置
type RabbitMQConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	VHost    string
}

// ConsulConfig Consul配置
type ConsulConfig struct {
	Host  string
	Port  int
	Token string
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret             string
	ExpireHours        int
	RefreshExpireHours int
}

// ServerConfig 服务器配置
type ServerConfig struct {
	GatewayPort          int
	UserServicePort      int
	VideoServicePort     int
	SocialServicePort    int
	MessageServicePort   int
	RecommendServicePort int
	FeedServicePort      int
}

// ServicesConfig 服务地址配置
type ServicesConfig struct {
	UserService      string
	VideoService     string
	SocialService    string
	MessageService   string
	RecommendService string
	FeedService      string
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string
	Format string
}

// MonitorConfig 监控配置
type MonitorConfig struct {
	PrometheusPort int
	GrafanaPort    int
	JaegerPort     int
}

// UploadConfig 文件上传配置
type UploadConfig struct {
	MaxFileSize       string
	AllowedVideoTypes []string
	AllowedImageTypes []string
}

// EmailConfig 邮件配置
type EmailConfig struct {
	Host     string
	Port     int
	User     string
	Password string
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	CORSAllowedOrigins   []string
	CORSAllowedMethods   []string
	CORSAllowedHeaders   []string
	CORSExposedHeaders   []string
	CORSAllowCredentials bool
}

// Load 加载配置
func Load() (*Config, error) {
	// 加载 .env 文件
	if err := godotenv.Load(); err != nil {
		// 如果 .env 文件不存在，使用默认值
		fmt.Println("Warning: .env file not found, using default values")
	}

	config := &Config{
		App: AppConfig{
			Env:     getEnv("ENV", "development"),
			Debug:   getEnvBool("DEBUG", true),
			Name:    getEnv("APP_NAME", "mini-tiktok"),
			Version: getEnv("VERSION", "1.0.0"),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnvInt("DB_PORT", 5432),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "password"),
			Name:            getEnv("DB_NAME", "minitiktok"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 100),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 10),
			ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 3600*time.Second),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
			PoolSize: getEnvInt("REDIS_POOL_SIZE", 10),
		},
		MinIO: MinIOConfig{
			Endpoint:  getEnv("MINIO_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("MINIO_ACCESS_KEY", "minioadmin"),
			SecretKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
			Bucket:    getEnv("MINIO_BUCKET", "videos"),
			UseSSL:    getEnvBool("MINIO_USE_SSL", false),
			Region:    getEnv("MINIO_REGION", "us-east-1"),
		},
		RabbitMQ: RabbitMQConfig{
			Host:     getEnv("RABBITMQ_HOST", "localhost"),
			Port:     getEnvInt("RABBITMQ_PORT", 5672),
			User:     getEnv("RABBITMQ_USER", "guest"),
			Password: getEnv("RABBITMQ_PASSWORD", "guest"),
			VHost:    getEnv("RABBITMQ_VHOST", "/"),
		},
		Consul: ConsulConfig{
			Host:  getEnv("CONSUL_HOST", "localhost"),
			Port:  getEnvInt("CONSUL_PORT", 8500),
			Token: getEnv("CONSUL_TOKEN", ""),
		},
		JWT: JWTConfig{
			Secret:             getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
			ExpireHours:        getEnvInt("JWT_EXPIRE_HOURS", 24),
			RefreshExpireHours: getEnvInt("JWT_REFRESH_EXPIRE_HOURS", 168),
		},
		Server: ServerConfig{
			GatewayPort:          getEnvInt("GATEWAY_PORT", 8080),
			UserServicePort:      getEnvInt("USER_SERVICE_PORT", 50051),
			VideoServicePort:     getEnvInt("VIDEO_SERVICE_PORT", 50052),
			SocialServicePort:    getEnvInt("SOCIAL_SERVICE_PORT", 50053),
			MessageServicePort:   getEnvInt("MESSAGE_SERVICE_PORT", 50054),
			RecommendServicePort: getEnvInt("RECOMMEND_SERVICE_PORT", 50055),
			FeedServicePort:      getEnvInt("FEED_SERVICE_PORT", 50056),
		},
		Services: ServicesConfig{
			UserService:      getEnv("USER_SERVICE_ADDR", "localhost:50051"),
			VideoService:     getEnv("VIDEO_SERVICE_ADDR", "localhost:50052"),
			SocialService:    getEnv("SOCIAL_SERVICE_ADDR", "localhost:50053"),
			MessageService:   getEnv("MESSAGE_SERVICE_ADDR", "localhost:50054"),
			RecommendService: getEnv("RECOMMEND_SERVICE_ADDR", "localhost:50055"),
			FeedService:      getEnv("FEED_SERVICE_ADDR", "localhost:50056"),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "debug"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
		Monitor: MonitorConfig{
			PrometheusPort: getEnvInt("PROMETHEUS_PORT", 9090),
			GrafanaPort:    getEnvInt("GRAFANA_PORT", 3000),
			JaegerPort:     getEnvInt("JAEGER_PORT", 16686),
		},
		Upload: UploadConfig{
			MaxFileSize:       getEnv("MAX_FILE_SIZE", "100MB"),
			AllowedVideoTypes: getEnvSlice("ALLOWED_VIDEO_TYPES", []string{"mp4", "avi", "mov", "wmv", "flv", "webm"}),
			AllowedImageTypes: getEnvSlice("ALLOWED_IMAGE_TYPES", []string{"jpg", "jpeg", "png", "gif", "webp"}),
		},
		Email: EmailConfig{
			Host:     getEnv("SMTP_HOST", "smtp.gmail.com"),
			Port:     getEnvInt("SMTP_PORT", 587),
			User:     getEnv("SMTP_USER", ""),
			Password: getEnv("SMTP_PASSWORD", ""),
		},
		Security: SecurityConfig{
			CORSAllowedOrigins:   getEnvSlice("CORS_ALLOWED_ORIGINS", []string{"*"}),
			CORSAllowedMethods:   getEnvSlice("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
			CORSAllowedHeaders:   getEnvSlice("CORS_ALLOWED_HEADERS", []string{"*"}),
			CORSExposedHeaders:   getEnvSlice("CORS_EXPOSED_HEADERS", []string{"*"}),
			CORSAllowCredentials: getEnvBool("CORS_ALLOW_CREDENTIALS", true),
		},
	}

	return config, nil
}

// GetDSN 获取数据库连接字符串
func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host, c.Database.Port, c.Database.User, c.Database.Password, c.Database.Name, c.Database.SSLMode)
}

// GetRedisAddr 获取Redis地址
func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", c.Redis.Host, c.Redis.Port)
}

// GetRabbitMQURL 获取RabbitMQ连接URL
func (c *Config) GetRabbitMQURL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d%s", c.RabbitMQ.User, c.RabbitMQ.Password, c.RabbitMQ.Host, c.RabbitMQ.Port, c.RabbitMQ.VHost)
}

// GetConsulAddr 获取Consul地址
func (c *Config) GetConsulAddr() string {
	return fmt.Sprintf("%s:%d", c.Consul.Host, c.Consul.Port)
}

// 辅助函数
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		// 简单的逗号分隔解析
		// 在实际项目中可能需要更复杂的解析逻辑
		return []string{value}
	}
	return defaultValue
}

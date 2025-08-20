package service

import (
	"context"
	"errors"
	"time"

	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/internal/models"
	"github.com/minitiktok/mini-tiktok-pro/internal/repository"
	"github.com/minitiktok/mini-tiktok-pro/pkg/auth"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UserService 用户服务接口
type UserService interface {
	Register(ctx context.Context, req *api.RegisterRequest) (*api.RegisterResponse, error)
	Login(ctx context.Context, req *api.LoginRequest) (*api.LoginResponse, error)
	GetUser(ctx context.Context, req *api.GetUserRequest) (*api.GetUserResponse, error)
	UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserResponse, error)
	GetUsers(ctx context.Context, req *api.GetUsersRequest) (*api.GetUsersResponse, error)
	DeleteUser(ctx context.Context, req *api.DeleteUserRequest) (*api.DeleteUserResponse, error)
	ValidateToken(ctx context.Context, req *api.ValidateTokenRequest) (*api.ValidateTokenResponse, error)
	RefreshToken(ctx context.Context, req *api.RefreshTokenRequest) (*api.RefreshTokenResponse, error)
}

// userService 用户服务实现
type userService struct {
	api.UnimplementedUserServiceServer
	userRepo   repository.UserRepository
	jwtManager *auth.JWTManager
}

// NewUserService 创建用户服务
func NewUserService(userRepo repository.UserRepository, jwtManager *auth.JWTManager) UserService {
	return &userService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// Register 用户注册
func (s *userService) Register(ctx context.Context, req *api.RegisterRequest) (*api.RegisterResponse, error) {
	// 参数验证
	if req.Username == "" || req.Password == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "username, password and email are required")
	}

	// 验证密码强度
	if err := auth.ValidatePassword(req.Password); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// 检查用户名是否已存在
	existingUser, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err == nil && existingUser != nil {
		return nil, status.Error(codes.AlreadyExists, "username already exists")
	}

	// 检查邮箱是否已存在
	existingUser, err = s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, status.Error(codes.AlreadyExists, "email already exists")
	}

	// 密码加密
	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		logger.Error("Failed to hash password", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to process password")
	}

	// 创建用户
	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Nickname:     req.Nickname,
		IsActive:     true,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		logger.Error("Failed to create user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	// 生成JWT令牌
	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Error("Failed to generate access token", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	refreshToken, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Error("Failed to generate refresh token", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to generate refresh token")
	}

	return &api.RegisterResponse{
		Success: true,
		Message: "User registered successfully",
		User: &api.User{
			Id:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Bio:      user.Bio,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// Login 用户登录
func (s *userService) Login(ctx context.Context, req *api.LoginRequest) (*api.LoginResponse, error) {
	// 参数验证
	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	// 获取用户信息
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		logger.Error("Failed to get user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	// 验证密码
	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		return nil, status.Error(codes.Unauthenticated, "invalid password")
	}

	// 检查用户状态
	if !user.IsActive {
		return nil, status.Error(codes.PermissionDenied, "user account is disabled")
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	err = s.userRepo.Update(ctx, user)
	if err != nil {
		logger.Error("Failed to update last login time", logger.ErrorField(err))
		// 不返回错误，继续处理登录
	}

	// 生成JWT令牌
	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Error("Failed to generate access token", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	refreshToken, err := s.jwtManager.GenerateToken(user.ID, user.Username)
	if err != nil {
		logger.Error("Failed to generate refresh token", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to generate refresh token")
	}

	return &api.LoginResponse{
		Success: true,
		Message: "Login successful",
		User: &api.User{
			Id:       user.ID,
			Username: user.Username,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Bio:      user.Bio,
		},
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// GetUser 获取用户信息
func (s *userService) GetUser(ctx context.Context, req *api.GetUserRequest) (*api.GetUserResponse, error) {
	// 参数验证
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		logger.Error("Failed to get user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	return &api.GetUserResponse{
		Success: true,
		Message: "User retrieved successfully",
		User: &api.User{
			Id:             user.ID,
			Username:       user.Username,
			Nickname:       user.Nickname,
			Avatar:         user.Avatar,
			Bio:            user.Bio,
			FollowersCount: user.FollowersCount,
			FollowingCount: user.FollowingCount,
			VideosCount:    user.VideosCount,
			LikesCount:     user.LikesCount,
			IsVerified:     user.IsVerified,
		},
	}, nil
}

// UpdateUser 更新用户信息
func (s *userService) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserResponse, error) {
	// 参数验证
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		logger.Error("Failed to get user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	// 更新用户信息
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}

	// 保存更新
	err = s.userRepo.Update(ctx, user)
	if err != nil {
		logger.Error("Failed to update user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	return &api.UpdateUserResponse{
		Success: true,
		Message: "User updated successfully",
		User: &api.User{
			Id:             user.ID,
			Username:       user.Username,
			Nickname:       user.Nickname,
			Avatar:         user.Avatar,
			Bio:            user.Bio,
			FollowersCount: user.FollowersCount,
			FollowingCount: user.FollowingCount,
			VideosCount:    user.VideosCount,
			LikesCount:     user.LikesCount,
			IsVerified:     user.IsVerified,
		},
	}, nil
}

// GetUsers 获取用户列表
func (s *userService) GetUsers(ctx context.Context, req *api.GetUsersRequest) (*api.GetUsersResponse, error) {
	// 参数验证
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Size <= 0 || req.Size > 100 {
		req.Size = 20
	}

	offset := (req.Page - 1) * req.Size

	// 获取用户列表
	users, total, err := s.userRepo.List(ctx, int(offset), int(req.Size))
	if err != nil {
		logger.Error("Failed to get users", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to get users")
	}

	// 转换为API响应格式
	userList := make([]*api.User, len(users))
	for i, user := range users {
		userList[i] = &api.User{
			Id:             user.ID,
			Username:       user.Username,
			Nickname:       user.Nickname,
			Avatar:         user.Avatar,
			Bio:            user.Bio,
			FollowersCount: user.FollowersCount,
			FollowingCount: user.FollowingCount,
			VideosCount:    user.VideosCount,
			LikesCount:     user.LikesCount,
			IsVerified:     user.IsVerified,
		}
	}

	return &api.GetUsersResponse{
		Success: true,
		Message: "Users retrieved successfully",
		Users:   userList,
		Total:   int32(total),
		Page:    req.Page,
		Size:    req.Size,
	}, nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(ctx context.Context, req *api.DeleteUserRequest) (*api.DeleteUserResponse, error) {
	// 参数验证
	if req.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	// 检查用户是否存在
	_, err := s.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		logger.Error("Failed to get user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	// 删除用户
	err = s.userRepo.Delete(ctx, req.UserId)
	if err != nil {
		logger.Error("Failed to delete user", logger.ErrorField(err))
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	return &api.DeleteUserResponse{
		Success: true,
		Message: "User deleted successfully",
	}, nil
}

// ValidateToken 验证令牌
func (s *userService) ValidateToken(ctx context.Context, req *api.ValidateTokenRequest) (*api.ValidateTokenResponse, error) {
	// 参数验证
	if req.Token == "" {
		return nil, status.Error(codes.InvalidArgument, "token is required")
	}

	// 验证令牌
	claims, err := s.jwtManager.ValidateToken(req.Token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	return &api.ValidateTokenResponse{
		Valid:   true,
		UserId:  claims.UserID,
		Message: "Token is valid",
	}, nil
}

// RefreshToken 刷新令牌
func (s *userService) RefreshToken(ctx context.Context, req *api.RefreshTokenRequest) (*api.RefreshTokenResponse, error) {
	// 参数验证
	if req.RefreshToken == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	// 刷新令牌
	newToken, err := s.jwtManager.RefreshToken(req.RefreshToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}

	return &api.RefreshTokenResponse{
		Success:      true,
		Message:      "Token refreshed successfully",
		AccessToken:  newToken,
		RefreshToken: req.RefreshToken,
	}, nil
}

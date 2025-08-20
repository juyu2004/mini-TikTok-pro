package service

import (
	"context"
	"fmt"

	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/internal/models"
	"github.com/minitiktok/mini-tiktok-pro/internal/repository"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SocialService interface {
	api.SocialServiceServer
}

type socialService struct {
	api.UnimplementedSocialServiceServer
	socialRepo repository.SocialRepository
	userRepo   repository.UserRepository
}

func NewSocialService(socialRepo repository.SocialRepository, userRepo repository.UserRepository) SocialService {
	return &socialService{
		socialRepo: socialRepo,
		userRepo:   userRepo,
	}
}

// 关注用户
func (s *socialService) FollowUser(ctx context.Context, req *api.FollowUserRequest) (*api.FollowUserResponse, error) {
	if err := s.socialRepo.FollowUser(ctx, req.FollowerId, req.FollowingId); err != nil {
		logger.Error("Failed to follow user", logger.ErrorField(err))
		return &api.FollowUserResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &api.FollowUserResponse{
		Success: true,
		Message: "User followed successfully",
	}, nil
}

// 取消关注
func (s *socialService) UnfollowUser(ctx context.Context, req *api.UnfollowUserRequest) (*api.UnfollowUserResponse, error) {
	if err := s.socialRepo.UnfollowUser(ctx, req.FollowerId, req.FollowingId); err != nil {
		logger.Error("Failed to unfollow user", logger.ErrorField(err))
		return &api.UnfollowUserResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &api.UnfollowUserResponse{
		Success: true,
		Message: "User unfollowed successfully",
	}, nil
}

// 获取关注列表
func (s *socialService) GetFollowing(ctx context.Context, req *api.GetFollowingRequest) (*api.GetFollowingResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.socialRepo.GetFollowing(ctx, req.UserId, limit, offset)
	if err != nil {
		logger.Error("Failed to get following list", logger.ErrorField(err))
		return &api.GetFollowingResponse{
			Success: false,
			Message: "Failed to get following list",
		}, nil
	}

	protoUsers := make([]*api.User, len(users))
	for i, user := range users {
		protoUsers[i] = s.userToProto(user)
	}

	return &api.GetFollowingResponse{
		Success: true,
		Message: "Following list retrieved successfully",
		Users:   protoUsers,
		Total:   int32(len(protoUsers)),
	}, nil
}

// 获取粉丝列表
func (s *socialService) GetFollowers(ctx context.Context, req *api.GetFollowersRequest) (*api.GetFollowersResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.socialRepo.GetFollowers(ctx, req.UserId, limit, offset)
	if err != nil {
		logger.Error("Failed to get followers list", logger.ErrorField(err))
		return &api.GetFollowersResponse{
			Success: false,
			Message: "Failed to get followers list",
		}, nil
	}

	protoUsers := make([]*api.User, len(users))
	for i, user := range users {
		protoUsers[i] = s.userToProto(user)
	}

	return &api.GetFollowersResponse{
		Success: true,
		Message: "Followers list retrieved successfully",
		Users:   protoUsers,
		Total:   int32(len(protoUsers)),
	}, nil
}

// 点赞视频
func (s *socialService) LikeVideo(ctx context.Context, req *api.LikeVideoRequest) (*api.LikeVideoResponse, error) {
	if err := s.socialRepo.LikeVideo(ctx, req.UserId, req.VideoId); err != nil {
		logger.Error("Failed to like video", logger.ErrorField(err))
		return &api.LikeVideoResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &api.LikeVideoResponse{
		Success: true,
		Message: "Video liked successfully",
	}, nil
}

// 取消点赞
func (s *socialService) UnlikeVideo(ctx context.Context, req *api.UnlikeVideoRequest) (*api.UnlikeVideoResponse, error) {
	if err := s.socialRepo.UnlikeVideo(ctx, req.UserId, req.VideoId); err != nil {
		logger.Error("Failed to unlike video", logger.ErrorField(err))
		return &api.UnlikeVideoResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &api.UnlikeVideoResponse{
		Success: true,
		Message: "Video unliked successfully",
	}, nil
}

// 获取视频点赞列表
func (s *socialService) GetVideoLikes(ctx context.Context, req *api.GetVideoLikesRequest) (*api.GetVideoLikesResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.socialRepo.GetVideoLikes(ctx, req.VideoId, limit, offset)
	if err != nil {
		logger.Error("Failed to get video likes", logger.ErrorField(err))
		return &api.GetVideoLikesResponse{
			Success: false,
			Message: "Failed to get video likes",
		}, nil
	}

	protoUsers := make([]*api.User, len(users))
	for i, user := range users {
		protoUsers[i] = s.userToProto(user)
	}

	return &api.GetVideoLikesResponse{
		Success: true,
		Message: "Video likes retrieved successfully",
		Users:   protoUsers,
		Total:   int32(len(protoUsers)),
	}, nil
}

// 添加评论
func (s *socialService) AddComment(ctx context.Context, req *api.AddCommentRequest) (*api.AddCommentResponse, error) {
	var parentID *int64
	if req.ParentId > 0 {
		parentID = &req.ParentId
	}

	comment := &models.Comment{
		UserID:   req.UserId,
		VideoID:  req.VideoId,
		Content:  req.Content,
		ParentID: parentID,
	}

	if err := s.socialRepo.AddComment(ctx, comment); err != nil {
		logger.Error("Failed to add comment", logger.ErrorField(err))
		return &api.AddCommentResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// 获取用户信息
	user, err := s.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		logger.Error("Failed to get user for comment", logger.ErrorField(err))
	} else {
		comment.User = user
	}

	return &api.AddCommentResponse{
		Success: true,
		Message: "Comment added successfully",
		Comment: s.commentToProto(comment),
	}, nil
}

// 删除评论
func (s *socialService) DeleteComment(ctx context.Context, req *api.DeleteCommentRequest) (*api.DeleteCommentResponse, error) {
	if err := s.socialRepo.DeleteComment(ctx, req.CommentId, req.UserId); err != nil {
		logger.Error("Failed to delete comment", logger.ErrorField(err))
		return &api.DeleteCommentResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &api.DeleteCommentResponse{
		Success: true,
		Message: "Comment deleted successfully",
	}, nil
}

// 获取视频评论
func (s *socialService) GetVideoComments(ctx context.Context, req *api.GetVideoCommentsRequest) (*api.GetVideoCommentsResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	comments, err := s.socialRepo.GetVideoComments(ctx, req.VideoId, limit, offset)
	if err != nil {
		logger.Error("Failed to get video comments", logger.ErrorField(err))
		return &api.GetVideoCommentsResponse{
			Success: false,
			Message: "Failed to get video comments",
		}, nil
	}

	protoComments := make([]*api.Comment, len(comments))
	for i, comment := range comments {
		protoComments[i] = s.commentToProto(comment)
	}

	return &api.GetVideoCommentsResponse{
		Success:  true,
		Message:  "Video comments retrieved successfully",
		Comments: protoComments,
		Total:    int32(len(protoComments)),
	}, nil
}

// 获取用户评论
func (s *socialService) GetUserComments(ctx context.Context, req *api.GetUserCommentsRequest) (*api.GetUserCommentsResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	comments, err := s.socialRepo.GetUserComments(ctx, req.UserId, limit, offset)
	if err != nil {
		logger.Error("Failed to get user comments", logger.ErrorField(err))
		return &api.GetUserCommentsResponse{
			Success: false,
			Message: "Failed to get user comments",
		}, nil
	}

	protoComments := make([]*api.Comment, len(comments))
	for i, comment := range comments {
		protoComments[i] = s.commentToProto(comment)
	}

	return &api.GetUserCommentsResponse{
		Success:  true,
		Message:  "User comments retrieved successfully",
		Comments: protoComments,
		Total:    int32(len(protoComments)),
	}, nil
}

// 分享视频
func (s *socialService) ShareVideo(ctx context.Context, req *api.ShareVideoRequest) (*api.ShareVideoResponse, error) {
	if err := s.socialRepo.ShareVideo(ctx, req.UserId, req.VideoId, req.Platform); err != nil {
		logger.Error("Failed to share video", logger.ErrorField(err))
		return &api.ShareVideoResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	// 生成分享URL
	shareURL := fmt.Sprintf("/api/v1/videos/%d/share?platform=%s", req.VideoId, req.Platform)

	return &api.ShareVideoResponse{
		Success:  true,
		Message:  "Video shared successfully",
		ShareUrl: shareURL,
	}, nil
}

// 获取视频分享统计
func (s *socialService) GetVideoShareStats(ctx context.Context, req *api.GetVideoShareStatsRequest) (*api.GetVideoShareStatsResponse, error) {
	totalShares, platformStats, err := s.socialRepo.GetVideoShareStats(ctx, req.VideoId)
	if err != nil {
		logger.Error("Failed to get video share stats", logger.ErrorField(err))
		return &api.GetVideoShareStatsResponse{
			Success: false,
			Message: "Failed to get video share stats",
		}, nil
	}

	protoPlatformStats := make([]*api.ShareStats, len(platformStats))
	for i, stat := range platformStats {
		protoPlatformStats[i] = &api.ShareStats{
			Platform: stat.Platform,
			Count:    stat.Count,
		}
	}

	return &api.GetVideoShareStatsResponse{
		Success:       true,
		Message:       "Video share stats retrieved successfully",
		TotalShares:   totalShares,
		PlatformStats: protoPlatformStats,
	}, nil
}

// 辅助方法：转换用户模型到protobuf
func (s *socialService) userToProto(user *models.User) *api.User {
	return &api.User{
		Id:             user.ID,
		Username:       user.Username,
		Email:          user.Email,
		Avatar:         user.Avatar,
		Nickname:       user.Nickname,
		Bio:            user.Bio,
		FollowersCount: user.FollowersCount,
		FollowingCount: user.FollowingCount,
		VideosCount:    user.VideosCount,
		LikesCount:     user.LikesCount,
		IsVerified:     user.IsVerified,
		CreatedAt:      timestamppb.New(user.CreatedAt),
		UpdatedAt:      timestamppb.New(user.UpdatedAt),
	}
}

// 辅助方法：转换评论模型到protobuf
func (s *socialService) commentToProto(comment *models.Comment) *api.Comment {
	var parentID int64
	if comment.ParentID != nil {
		parentID = *comment.ParentID
	}

	protoComment := &api.Comment{
		Id:           comment.ID,
		UserId:       comment.UserID,
		VideoId:      comment.VideoID,
		Content:      comment.Content,
		ParentId:     parentID,
		LikesCount:   comment.LikesCount,
		RepliesCount: comment.RepliesCount,
		CreatedAt:    timestamppb.New(comment.CreatedAt),
		UpdatedAt:    timestamppb.New(comment.UpdatedAt),
	}

	// 添加用户信息
	if comment.User != nil {
		protoComment.User = s.userToProto(comment.User)
	}

	return protoComment
}

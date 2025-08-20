package repository

import (
	"context"
	"fmt"

	"github.com/minitiktok/mini-tiktok-pro/internal/models"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"gorm.io/gorm"
)

type SocialRepository interface {
	// 关注关系
	FollowUser(ctx context.Context, followerID, followingID int64) error
	UnfollowUser(ctx context.Context, followerID, followingID int64) error
	GetFollowing(ctx context.Context, userID int64, limit, offset int) ([]*models.User, error)
	GetFollowers(ctx context.Context, userID int64, limit, offset int) ([]*models.User, error)
	IsFollowing(ctx context.Context, followerID, followingID int64) (bool, error)

	// 点赞功能
	LikeVideo(ctx context.Context, userID, videoID int64) error
	UnlikeVideo(ctx context.Context, userID, videoID int64) error
	GetVideoLikes(ctx context.Context, videoID int64, limit, offset int) ([]*models.User, error)
	IsVideoLiked(ctx context.Context, userID, videoID int64) (bool, error)

	// 评论功能
	AddComment(ctx context.Context, comment *models.Comment) error
	DeleteComment(ctx context.Context, commentID, userID int64) error
	GetVideoComments(ctx context.Context, videoID int64, limit, offset int) ([]*models.Comment, error)
	GetUserComments(ctx context.Context, userID int64, limit, offset int) ([]*models.Comment, error)

	// 分享功能
	ShareVideo(ctx context.Context, userID, videoID int64, platform string) error
	GetVideoShareStats(ctx context.Context, videoID int64) (int32, []*models.ShareStats, error)
}

type socialRepository struct {
	db *gorm.DB
}

func NewSocialRepository(db *gorm.DB) SocialRepository {
	return &socialRepository{db: db}
}

// 关注用户
func (r *socialRepository) FollowUser(ctx context.Context, followerID, followingID int64) error {
	if followerID == followingID {
		return fmt.Errorf("cannot follow yourself")
	}

	// 检查是否已经关注
	isFollowing, err := r.IsFollowing(ctx, followerID, followingID)
	if err != nil {
		return err
	}
	if isFollowing {
		return fmt.Errorf("already following this user")
	}

	// 创建关注关系
	follow := &models.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
	}

	if err := r.db.WithContext(ctx).Create(follow).Error; err != nil {
		logger.Error("Failed to create follow relationship", logger.ErrorField(err))
		return fmt.Errorf("failed to follow user: %w", err)
	}

	// 更新用户统计
	if err := r.updateUserStats(ctx, followerID, followingID, 1); err != nil {
		logger.Error("Failed to update user stats", logger.ErrorField(err))
	}

	return nil
}

// 取消关注
func (r *socialRepository) UnfollowUser(ctx context.Context, followerID, followingID int64) error {
	// 检查是否已经关注
	isFollowing, err := r.IsFollowing(ctx, followerID, followingID)
	if err != nil {
		return err
	}
	if !isFollowing {
		return fmt.Errorf("not following this user")
	}

	// 删除关注关系
	if err := r.db.WithContext(ctx).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Delete(&models.Follow{}).Error; err != nil {
		logger.Error("Failed to delete follow relationship", logger.ErrorField(err))
		return fmt.Errorf("failed to unfollow user: %w", err)
	}

	// 更新用户统计
	if err := r.updateUserStats(ctx, followerID, followingID, -1); err != nil {
		logger.Error("Failed to update user stats", logger.ErrorField(err))
	}

	return nil
}

// 获取关注列表
func (r *socialRepository) GetFollowing(ctx context.Context, userID int64, limit, offset int) ([]*models.User, error) {
	var users []*models.User

	if err := r.db.WithContext(ctx).
		Joins("JOIN follows ON follows.following_id = users.id").
		Where("follows.follower_id = ?", userID).
		Order("follows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error; err != nil {
		logger.Error("Failed to get following list", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get following list: %w", err)
	}

	return users, nil
}

// 获取粉丝列表
func (r *socialRepository) GetFollowers(ctx context.Context, userID int64, limit, offset int) ([]*models.User, error) {
	var users []*models.User

	if err := r.db.WithContext(ctx).
		Joins("JOIN follows ON follows.follower_id = users.id").
		Where("follows.following_id = ?", userID).
		Order("follows.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error; err != nil {
		logger.Error("Failed to get followers list", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get followers list: %w", err)
	}

	return users, nil
}

// 检查是否关注
func (r *socialRepository) IsFollowing(ctx context.Context, followerID, followingID int64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&models.Follow{}).
		Where("follower_id = ? AND following_id = ?", followerID, followingID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// 点赞视频
func (r *socialRepository) LikeVideo(ctx context.Context, userID, videoID int64) error {
	// 检查是否已经点赞
	isLiked, err := r.IsVideoLiked(ctx, userID, videoID)
	if err != nil {
		return err
	}
	if isLiked {
		return fmt.Errorf("already liked this video")
	}

	// 创建点赞记录
	like := &models.VideoLike{
		UserID:  userID,
		VideoID: videoID,
	}

	if err := r.db.WithContext(ctx).Create(like).Error; err != nil {
		logger.Error("Failed to create video like", logger.ErrorField(err))
		return fmt.Errorf("failed to like video: %w", err)
	}

	// 更新视频点赞数
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", videoID).
		UpdateColumn("likes_count", gorm.Expr("likes_count + 1")).Error; err != nil {
		logger.Error("Failed to update video likes count", logger.ErrorField(err))
	}

	return nil
}

// 取消点赞
func (r *socialRepository) UnlikeVideo(ctx context.Context, userID, videoID int64) error {
	// 检查是否已经点赞
	isLiked, err := r.IsVideoLiked(ctx, userID, videoID)
	if err != nil {
		return err
	}
	if !isLiked {
		return fmt.Errorf("not liked this video")
	}

	// 删除点赞记录
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND video_id = ?", userID, videoID).
		Delete(&models.VideoLike{}).Error; err != nil {
		logger.Error("Failed to delete video like", logger.ErrorField(err))
		return fmt.Errorf("failed to unlike video: %w", err)
	}

	// 更新视频点赞数
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", videoID).
		UpdateColumn("likes_count", gorm.Expr("likes_count - 1")).Error; err != nil {
		logger.Error("Failed to update video likes count", logger.ErrorField(err))
	}

	return nil
}

// 获取视频点赞列表
func (r *socialRepository) GetVideoLikes(ctx context.Context, videoID int64, limit, offset int) ([]*models.User, error) {
	var users []*models.User

	if err := r.db.WithContext(ctx).
		Joins("JOIN video_likes ON video_likes.user_id = users.id").
		Where("video_likes.video_id = ?", videoID).
		Order("video_likes.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&users).Error; err != nil {
		logger.Error("Failed to get video likes", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get video likes: %w", err)
	}

	return users, nil
}

// 检查视频是否被点赞
func (r *socialRepository) IsVideoLiked(ctx context.Context, userID, videoID int64) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&models.VideoLike{}).
		Where("user_id = ? AND video_id = ?", userID, videoID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// 添加评论
func (r *socialRepository) AddComment(ctx context.Context, comment *models.Comment) error {
	if err := r.db.WithContext(ctx).Create(comment).Error; err != nil {
		logger.Error("Failed to create comment", logger.ErrorField(err))
		return fmt.Errorf("failed to add comment: %w", err)
	}

	// 更新视频评论数
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", comment.VideoID).
		UpdateColumn("comments_count", gorm.Expr("comments_count + 1")).Error; err != nil {
		logger.Error("Failed to update video comments count", logger.ErrorField(err))
	}

	return nil
}

// 删除评论
func (r *socialRepository) DeleteComment(ctx context.Context, commentID, userID int64) error {
	// 检查评论是否存在且属于该用户
	var comment models.Comment
	if err := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", commentID, userID).
		First(&comment).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("comment not found or not owned by user")
		}
		return err
	}

	// 删除评论
	if err := r.db.WithContext(ctx).Delete(&comment).Error; err != nil {
		logger.Error("Failed to delete comment", logger.ErrorField(err))
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	// 更新视频评论数
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", comment.VideoID).
		UpdateColumn("comments_count", gorm.Expr("comments_count - 1")).Error; err != nil {
		logger.Error("Failed to update video comments count", logger.ErrorField(err))
	}

	return nil
}

// 获取视频评论
func (r *socialRepository) GetVideoComments(ctx context.Context, videoID int64, limit, offset int) ([]*models.Comment, error) {
	var comments []*models.Comment

	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("video_id = ? AND parent_id IS NULL", videoID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&comments).Error; err != nil {
		logger.Error("Failed to get video comments", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get video comments: %w", err)
	}

	return comments, nil
}

// 获取用户评论
func (r *socialRepository) GetUserComments(ctx context.Context, userID int64, limit, offset int) ([]*models.Comment, error) {
	var comments []*models.Comment

	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&comments).Error; err != nil {
		logger.Error("Failed to get user comments", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get user comments: %w", err)
	}

	return comments, nil
}

// 分享视频
func (r *socialRepository) ShareVideo(ctx context.Context, userID, videoID int64, platform string) error {
	share := &models.VideoShare{
		UserID:   userID,
		VideoID:  videoID,
		Platform: platform,
	}

	if err := r.db.WithContext(ctx).Create(share).Error; err != nil {
		logger.Error("Failed to create video share", logger.ErrorField(err))
		return fmt.Errorf("failed to share video: %w", err)
	}

	// 更新视频分享数
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", videoID).
		UpdateColumn("shares_count", gorm.Expr("shares_count + 1")).Error; err != nil {
		logger.Error("Failed to update video shares count", logger.ErrorField(err))
	}

	return nil
}

// 获取视频分享统计
func (r *socialRepository) GetVideoShareStats(ctx context.Context, videoID int64) (int32, []*models.ShareStats, error) {
	var totalShares int64
	if err := r.db.WithContext(ctx).
		Model(&models.VideoShare{}).
		Where("video_id = ?", videoID).
		Count(&totalShares).Error; err != nil {
		return 0, nil, err
	}

	var platformStats []*models.ShareStats
	if err := r.db.WithContext(ctx).
		Model(&models.VideoShare{}).
		Select("platform, COUNT(*) as count").
		Where("video_id = ?", videoID).
		Group("platform").
		Find(&platformStats).Error; err != nil {
		logger.Error("Failed to get platform share stats", logger.ErrorField(err))
	}

	return int32(totalShares), platformStats, nil
}

// 更新用户统计
func (r *socialRepository) updateUserStats(ctx context.Context, followerID, followingID int64, delta int) error {
	// 更新关注者的关注数
	if err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", followerID).
		UpdateColumn("following_count", gorm.Expr("following_count + ?", delta)).Error; err != nil {
		return err
	}

	// 更新被关注者的粉丝数
	if err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", followingID).
		UpdateColumn("followers_count", gorm.Expr("followers_count + ?", delta)).Error; err != nil {
		return err
	}

	return nil
}

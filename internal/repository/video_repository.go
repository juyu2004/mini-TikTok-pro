package repository

import (
	"context"
	"fmt"

	"github.com/minitiktok/mini-tiktok-pro/internal/models"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"gorm.io/gorm"
)

type VideoRepository interface {
	Create(ctx context.Context, video *models.Video) error
	GetByID(ctx context.Context, id int64) (*models.Video, error)
	GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Video, error)
	GetAll(ctx context.Context, limit, offset int) ([]*models.Video, error)
	Update(ctx context.Context, video *models.Video) error
	Delete(ctx context.Context, id int64) error
	IncrementViews(ctx context.Context, id int64) error
	GetByCategory(ctx context.Context, category string, limit, offset int) ([]*models.Video, error)
	Search(ctx context.Context, keyword string, limit, offset int) ([]*models.Video, error)
}

type videoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) VideoRepository {
	return &videoRepository{db: db}
}

func (r *videoRepository) Create(ctx context.Context, video *models.Video) error {
	if err := r.db.WithContext(ctx).Create(video).Error; err != nil {
		logger.Error("Failed to create video", logger.ErrorField(err))
		return fmt.Errorf("failed to create video: %w", err)
	}
	return nil
}

func (r *videoRepository) GetByID(ctx context.Context, id int64) (*models.Video, error) {
	var video models.Video
	if err := r.db.WithContext(ctx).
		Preload("User").
		First(&video, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("video not found")
		}
		logger.Error("Failed to get video by ID", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get video: %w", err)
	}
	return &video, nil
}

func (r *videoRepository) GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Video, error) {
	var videos []*models.Video
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error; err != nil {
		logger.Error("Failed to get videos by user ID", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get videos: %w", err)
	}
	return videos, nil
}

func (r *videoRepository) GetAll(ctx context.Context, limit, offset int) ([]*models.Video, error) {
	var videos []*models.Video
	if err := r.db.WithContext(ctx).
		Preload("User").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error; err != nil {
		logger.Error("Failed to get all videos", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get videos: %w", err)
	}
	return videos, nil
}

func (r *videoRepository) Update(ctx context.Context, video *models.Video) error {
	if err := r.db.WithContext(ctx).Save(video).Error; err != nil {
		logger.Error("Failed to update video", logger.ErrorField(err))
		return fmt.Errorf("failed to update video: %w", err)
	}
	return nil
}

func (r *videoRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&models.Video{}, id).Error; err != nil {
		logger.Error("Failed to delete video", logger.ErrorField(err))
		return fmt.Errorf("failed to delete video: %w", err)
	}
	return nil
}

func (r *videoRepository) IncrementViews(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).
		Model(&models.Video{}).
		Where("id = ?", id).
		UpdateColumn("views_count", gorm.Expr("views_count + 1")).Error; err != nil {
		logger.Error("Failed to increment video views", logger.ErrorField(err))
		return fmt.Errorf("failed to increment views: %w", err)
	}
	return nil
}

func (r *videoRepository) GetByCategory(ctx context.Context, category string, limit, offset int) ([]*models.Video, error) {
	var videos []*models.Video
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("category = ?", category).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error; err != nil {
		logger.Error("Failed to get videos by category", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to get videos: %w", err)
	}
	return videos, nil
}

func (r *videoRepository) Search(ctx context.Context, keyword string, limit, offset int) ([]*models.Video, error) {
	var videos []*models.Video
	searchPattern := "%" + keyword + "%"
	if err := r.db.WithContext(ctx).
		Preload("User").
		Where("title ILIKE ? OR description ILIKE ?", searchPattern, searchPattern).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&videos).Error; err != nil {
		logger.Error("Failed to search videos", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to search videos: %w", err)
	}
	return videos, nil
}

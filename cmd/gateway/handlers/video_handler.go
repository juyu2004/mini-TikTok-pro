package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type VideoHandler struct {
	videoClient api.VideoServiceClient
}

func NewVideoHandler() (*VideoHandler, error) {
	// 连接视频服务
	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &VideoHandler{
		videoClient: api.NewVideoServiceClient(conn),
	}, nil
}

// 上传视频
func (h *VideoHandler) UploadVideo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
		IsPublic    bool   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := h.videoClient.UploadVideo(ctx, &api.UploadVideoRequest{
		UserId:      userID.(int64),
		Title:       req.Title,
		Description: req.Description,
		Filename:    req.Filename,
		ContentType: req.ContentType,
		IsPublic:    req.IsPublic,
	})

	if err != nil {
		logger.Error("Failed to upload video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Video uploaded successfully",
		"video": gin.H{
			"id":             resp.Video.Id,
			"title":          resp.Video.Title,
			"description":    resp.Video.Description,
			"file_path":      resp.Video.FilePath,
			"thumbnail_path": resp.Video.ThumbnailPath,
			"duration":       resp.Video.Duration,
			"status":         resp.Video.Status,
		},
	})
}

// 获取视频列表
func (h *VideoHandler) GetVideos(c *gin.Context) {
	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")
	category := c.Query("category")
	keyword := c.Query("keyword")

	page, _ := strconv.ParseInt(pageStr, 10, 32)
	size, _ := strconv.ParseInt(sizeStr, 10, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.videoClient.GetVideos(ctx, &api.GetVideosRequest{
		Page:     int32(page),
		Size:     int32(size),
		Category: category,
		Keyword:  keyword,
	})

	if err != nil {
		logger.Error("Failed to get videos", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get videos"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	videos := make([]gin.H, len(resp.Videos))
	for i, video := range resp.Videos {
		videos[i] = gin.H{
			"id":             video.Id,
			"user_id":        video.UserId,
			"title":          video.Title,
			"description":    video.Description,
			"file_path":      video.FilePath,
			"thumbnail_path": video.ThumbnailPath,
			"duration":       video.Duration,
			"views_count":    video.ViewsCount,
			"likes_count":    video.LikesCount,
			"shares_count":   video.SharesCount,
			"status":         video.Status,
			"created_at":     video.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"videos": videos,
		"total":  resp.Total,
	})
}

// 获取单个视频
func (h *VideoHandler) GetVideo(c *gin.Context) {
	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.videoClient.GetVideo(ctx, &api.GetVideoRequest{
		VideoId: videoID,
	})

	if err != nil {
		logger.Error("Failed to get video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusNotFound, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"video": gin.H{
			"id":             resp.Video.Id,
			"user_id":        resp.Video.UserId,
			"title":          resp.Video.Title,
			"description":    resp.Video.Description,
			"file_path":      resp.Video.FilePath,
			"thumbnail_path": resp.Video.ThumbnailPath,
			"duration":       resp.Video.Duration,
			"views_count":    resp.Video.ViewsCount,
			"likes_count":    resp.Video.LikesCount,
			"shares_count":   resp.Video.SharesCount,
			"status":         resp.Video.Status,
			"created_at":     resp.Video.CreatedAt,
		},
	})
}

// 更新视频
func (h *VideoHandler) UpdateVideo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID"})
		return
	}

	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		IsPublic    bool   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.videoClient.UpdateVideo(ctx, &api.UpdateVideoRequest{
		VideoId:     videoID,
		UserId:      userID.(int64),
		Title:       req.Title,
		Description: req.Description,
		IsPublic:    req.IsPublic,
	})

	if err != nil {
		logger.Error("Failed to update video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Video updated successfully",
		"video": gin.H{
			"id":             resp.Video.Id,
			"title":          resp.Video.Title,
			"description":    resp.Video.Description,
			"file_path":      resp.Video.FilePath,
			"thumbnail_path": resp.Video.ThumbnailPath,
			"is_public":      resp.Video.IsPublic,
		},
	})
}

// 删除视频
func (h *VideoHandler) DeleteVideo(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.videoClient.DeleteVideo(ctx, &api.DeleteVideoRequest{
		VideoId: videoID,
		UserId:  userID.(int64),
	})

	if err != nil {
		logger.Error("Failed to delete video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Video deleted successfully",
	})
}

// 获取用户视频
func (h *VideoHandler) GetUserVideos(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")
	page, _ := strconv.ParseInt(pageStr, 10, 32)
	size, _ := strconv.ParseInt(sizeStr, 10, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.videoClient.GetUserVideos(ctx, &api.GetUserVideosRequest{
		UserId: userID,
		Page:   int32(page),
		Size:   int32(size),
	})

	if err != nil {
		logger.Error("Failed to get user videos", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user videos"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	videos := make([]gin.H, len(resp.Videos))
	for i, video := range resp.Videos {
		videos[i] = gin.H{
			"id":             video.Id,
			"title":          video.Title,
			"description":    video.Description,
			"file_path":      video.FilePath,
			"thumbnail_path": video.ThumbnailPath,
			"duration":       video.Duration,
			"views_count":    video.ViewsCount,
			"likes_count":    video.LikesCount,
			"shares_count":   video.SharesCount,
			"status":         video.Status,
			"created_at":     video.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"videos": videos,
		"total":  resp.Total,
	})
}

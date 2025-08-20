package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minitiktok/mini-tiktok-pro/api"
	"github.com/minitiktok/mini-tiktok-pro/internal/models"
	"github.com/minitiktok/mini-tiktok-pro/internal/repository"
	"github.com/minitiktok/mini-tiktok-pro/pkg/logger"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type VideoService interface {
	api.VideoServiceServer
}

type videoService struct {
	api.UnimplementedVideoServiceServer
	videoRepo repository.VideoRepository
	userRepo  repository.UserRepository
	uploadDir string
}

func NewVideoService(videoRepo repository.VideoRepository, userRepo repository.UserRepository) VideoService {
	// 创建上传目录
	uploadDir := "uploads/videos"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		logger.Error("Failed to create upload directory", logger.ErrorField(err))
	}

	return &videoService{
		videoRepo: videoRepo,
		userRepo:  userRepo,
		uploadDir: uploadDir,
	}
}

func (s *videoService) UploadVideo(ctx context.Context, req *api.UploadVideoRequest) (*api.UploadVideoResponse, error) {
	// 验证用户是否存在
	user, err := s.userRepo.GetByID(ctx, req.UserId)
	if err != nil {
		return &api.UploadVideoResponse{
			Success: false,
			Message: "User not found",
		}, nil
	}

	// 生成唯一文件名
	videoID := uuid.New().String()
	videoExt := ".mp4" // 默认扩展名
	videoFileName := fmt.Sprintf("%s%s", videoID, videoExt)
	videoPath := filepath.Join(s.uploadDir, videoFileName)

	// 这里应该处理实际的文件上传，暂时创建一个模拟文件
	if err := s.createMockVideoFile(videoPath); err != nil {
		return &api.UploadVideoResponse{
			Success: false,
			Message: "Failed to save video file",
		}, nil
	}

	// 生成缩略图（模拟）
	thumbnailFileName := fmt.Sprintf("%s_thumb.jpg", videoID)
	thumbnailPath := filepath.Join(s.uploadDir, thumbnailFileName)
	if err := s.createMockThumbnail(thumbnailPath); err != nil {
		logger.Error("Failed to generate thumbnail", logger.ErrorField(err))
		// 缩略图生成失败不影响视频上传
	}

	// 创建视频记录
	video := &models.Video{
		UserID:        req.UserId,
		Title:         req.Title,
		Description:   req.Description,
		FilePath:      fmt.Sprintf("/uploads/videos/%s", videoFileName),
		ThumbnailPath: fmt.Sprintf("/uploads/videos/%s", thumbnailFileName),
		Status:        "processing", // 初始状态为处理中
		User:          user,
	}

	if err := s.videoRepo.Create(ctx, video); err != nil {
		return &api.UploadVideoResponse{
			Success: false,
			Message: "Failed to save video information",
		}, nil
	}

	// 异步处理视频转码（这里简化为直接设置为已完成）
	go s.processVideo(video.ID)

	return &api.UploadVideoResponse{
		Success: true,
		Message: "Video uploaded successfully",
		Video:   s.modelToProto(video),
	}, nil
}

func (s *videoService) GetVideo(ctx context.Context, req *api.GetVideoRequest) (*api.GetVideoResponse, error) {
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return &api.GetVideoResponse{
			Success: false,
			Message: "Video not found",
		}, nil
	}

	// 增加观看次数
	if err := s.videoRepo.IncrementViews(ctx, req.VideoId); err != nil {
		logger.Error("Failed to increment video views", logger.ErrorField(err))
	}

	return &api.GetVideoResponse{
		Success: true,
		Message: "Video retrieved successfully",
		Video:   s.modelToProto(video),
	}, nil
}

func (s *videoService) GetVideos(ctx context.Context, req *api.GetVideosRequest) (*api.GetVideosResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20 // 默认限制
	}
	if limit > 100 {
		limit = 100 // 最大限制
	}

	var videos []*models.Video
	var err error

	switch {
	case req.Category != "":
		videos, err = s.videoRepo.GetByCategory(ctx, req.Category, limit, offset)
	case req.Keyword != "":
		videos, err = s.videoRepo.Search(ctx, req.Keyword, limit, offset)
	default:
		videos, err = s.videoRepo.GetAll(ctx, limit, offset)
	}

	if err != nil {
		return &api.GetVideosResponse{
			Success: false,
			Message: "Failed to get videos",
		}, nil
	}

	protoVideos := make([]*api.Video, len(videos))
	for i, video := range videos {
		protoVideos[i] = s.modelToProto(video)
	}

	return &api.GetVideosResponse{
		Success: true,
		Message: "Videos retrieved successfully",
		Videos:  protoVideos,
		Total:   int32(len(protoVideos)),
	}, nil
}

func (s *videoService) UpdateVideo(ctx context.Context, req *api.UpdateVideoRequest) (*api.UpdateVideoResponse, error) {
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return &api.UpdateVideoResponse{
			Success: false,
			Message: "Video not found",
		}, nil
	}

	// 检查权限（只有视频所有者可以更新）
	if video.UserID != req.UserId {
		return &api.UpdateVideoResponse{
			Success: false,
			Message: "Permission denied",
		}, nil
	}

	// 更新字段
	if req.Title != "" {
		video.Title = req.Title
	}
	if req.Description != "" {
		video.Description = req.Description
	}

	if err := s.videoRepo.Update(ctx, video); err != nil {
		return &api.UpdateVideoResponse{
			Success: false,
			Message: "Failed to update video",
		}, nil
	}

	return &api.UpdateVideoResponse{
		Success: true,
		Message: "Video updated successfully",
		Video:   s.modelToProto(video),
	}, nil
}

func (s *videoService) DeleteVideo(ctx context.Context, req *api.DeleteVideoRequest) (*api.DeleteVideoResponse, error) {
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return &api.DeleteVideoResponse{
			Success: false,
			Message: "Video not found",
		}, nil
	}

	// 检查权限
	if video.UserID != req.UserId {
		return &api.DeleteVideoResponse{
			Success: false,
			Message: "Permission denied",
		}, nil
	}

	// 删除文件
	if err := s.deleteVideoFiles(video); err != nil {
		logger.Error("Failed to delete video files", logger.ErrorField(err))
		// 文件删除失败不影响数据库记录删除
	}

	// 删除数据库记录
	if err := s.videoRepo.Delete(ctx, req.VideoId); err != nil {
		return &api.DeleteVideoResponse{
			Success: false,
			Message: "Failed to delete video",
		}, nil
	}

	return &api.DeleteVideoResponse{
		Success: true,
		Message: "Video deleted successfully",
	}, nil
}

func (s *videoService) GetUserVideos(ctx context.Context, req *api.GetUserVideosRequest) (*api.GetUserVideosResponse, error) {
	limit := int(req.Size)
	offset := (int(req.Page) - 1) * limit

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	videos, err := s.videoRepo.GetByUserID(ctx, req.UserId, limit, offset)
	if err != nil {
		return &api.GetUserVideosResponse{
			Success: false,
			Message: "Failed to get user videos",
		}, nil
	}

	protoVideos := make([]*api.Video, len(videos))
	for i, video := range videos {
		protoVideos[i] = s.modelToProto(video)
	}

	return &api.GetUserVideosResponse{
		Success: true,
		Message: "User videos retrieved successfully",
		Videos:  protoVideos,
		Total:   int32(len(protoVideos)),
	}, nil
}

func (s *videoService) GetVideoStream(req *api.GetVideoStreamRequest, stream api.VideoService_GetVideoStreamServer) error {
	ctx := stream.Context()
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return fmt.Errorf("video not found: %w", err)
	}

	// 模拟发送视频流数据块
	chunkSize := 1024 * 64 // 64KB chunks
	totalSize := video.FileSize
	if totalSize == 0 {
		totalSize = 1024 * 1024 // 默认1MB
	}

	for start := int64(0); start < totalSize; start += int64(chunkSize) {
		end := start + int64(chunkSize)
		if end > totalSize {
			end = totalSize
		}

		// 模拟读取视频数据
		videoData := make([]byte, end-start)
		for i := range videoData {
			videoData[i] = byte(i % 256) // 模拟数据
		}

		response := &api.GetVideoStreamResponse{
			VideoData:   videoData,
			StartByte:   start,
			EndByte:     end,
			TotalSize:   totalSize,
			ContentType: "video/mp4",
		}

		if err := stream.Send(response); err != nil {
			return fmt.Errorf("failed to send stream: %w", err)
		}
	}

	return nil
}

func (s *videoService) GenerateThumbnail(ctx context.Context, req *api.GenerateThumbnailRequest) (*api.GenerateThumbnailResponse, error) {
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return &api.GenerateThumbnailResponse{
			Success: false,
			Message: "Video not found",
		}, nil
	}

	// 生成缩略图（模拟）
	thumbnailID := uuid.New().String()
	thumbnailFileName := fmt.Sprintf("%s_thumb_%s.jpg", strconv.FormatInt(video.ID, 10), thumbnailID)
	thumbnailPath := filepath.Join(s.uploadDir, thumbnailFileName)

	if err := s.createMockThumbnail(thumbnailPath); err != nil {
		return &api.GenerateThumbnailResponse{
			Success: false,
			Message: "Failed to generate thumbnail",
		}, nil
	}

	thumbnailURL := fmt.Sprintf("/uploads/videos/%s", thumbnailFileName)

	// 更新视频记录
	video.ThumbnailPath = thumbnailURL
	if err := s.videoRepo.Update(ctx, video); err != nil {
		logger.Error("Failed to update video thumbnail", logger.ErrorField(err))
	}

	return &api.GenerateThumbnailResponse{
		Success:       true,
		Message:       "Thumbnail generated successfully",
		ThumbnailPath: thumbnailURL,
	}, nil
}

func (s *videoService) TranscodeVideo(ctx context.Context, req *api.TranscodeVideoRequest) (*api.TranscodeVideoResponse, error) {
	video, err := s.videoRepo.GetByID(ctx, req.VideoId)
	if err != nil {
		return &api.TranscodeVideoResponse{
			Success: false,
			Message: "Video not found",
		}, nil
	}

	// 模拟转码过程
	go func() {
		time.Sleep(5 * time.Second) // 模拟转码时间

		// 更新视频状态为已完成
		video.Status = "completed"
		if err := s.videoRepo.Update(context.Background(), video); err != nil {
			logger.Error("Failed to update video status after transcoding", logger.ErrorField(err))
		}

		logger.Info("Video transcoding completed", logger.Int64("video_id", video.ID))
	}()

	return &api.TranscodeVideoResponse{
		Success:        true,
		Message:        "Video transcoding started",
		TranscodedPath: fmt.Sprintf("/uploads/videos/transcoded_%d.mp4", req.VideoId),
		Duration:       video.Duration,
		FileSize:       video.FileSize,
	}, nil
}

// 辅助方法
func (s *videoService) modelToProto(video *models.Video) *api.Video {
	protoVideo := &api.Video{
		Id:            video.ID,
		UserId:        video.UserID,
		Title:         video.Title,
		Description:   video.Description,
		FilePath:      video.FilePath,
		ThumbnailPath: video.ThumbnailPath,
		Duration:      video.Duration,
		FileSize:      video.FileSize,
		ViewsCount:    video.ViewsCount,
		LikesCount:    video.LikesCount,
		SharesCount:   video.SharesCount,
		Status:        video.Status,
		CreatedAt:     timestamppb.New(video.CreatedAt),
		UpdatedAt:     timestamppb.New(video.UpdatedAt),
	}

	// 注意：Video protobuf 没有User字段，只有UserId
	// 如果需要用户信息，应该在API层单独获取

	return protoVideo
}

func (s *videoService) createMockVideoFile(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 写入一些模拟数据
	_, err = file.WriteString("Mock video content")
	return err
}

func (s *videoService) createMockThumbnail(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 写入一些模拟数据
	_, err = file.WriteString("Mock thumbnail content")
	return err
}

func (s *videoService) deleteVideoFiles(video *models.Video) error {
	// 删除视频文件
	if video.FilePath != "" {
		videoPath := strings.TrimPrefix(video.FilePath, "/")
		if err := os.Remove(videoPath); err != nil && !os.IsNotExist(err) {
			logger.Error("Failed to delete video file", logger.ErrorField(err))
		}
	}

	// 删除缩略图文件
	if video.ThumbnailPath != "" {
		thumbnailPath := strings.TrimPrefix(video.ThumbnailPath, "/")
		if err := os.Remove(thumbnailPath); err != nil && !os.IsNotExist(err) {
			logger.Error("Failed to delete thumbnail file", logger.ErrorField(err))
		}
	}

	return nil
}

func (s *videoService) processVideo(videoID int64) {
	// 模拟视频处理过程
	time.Sleep(10 * time.Second)

	ctx := context.Background()
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		logger.Error("Failed to get video for processing", logger.ErrorField(err))
		return
	}

	// 更新状态为已完成
	video.Status = "completed"
	if err := s.videoRepo.Update(ctx, video); err != nil {
		logger.Error("Failed to update video status", logger.ErrorField(err))
		return
	}

	logger.Info("Video processing completed", logger.Int64("video_id", videoID))
}

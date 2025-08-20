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

type SocialHandler struct {
	socialClient api.SocialServiceClient
}

func NewSocialHandler() (*SocialHandler, error) {
	// 连接社交服务
	conn, err := grpc.Dial("localhost:50053", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &SocialHandler{
		socialClient: api.NewSocialServiceClient(conn),
	}, nil
}

// 关注用户
func (h *SocialHandler) FollowUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	targetIDStr := c.Param("id")
	targetID, err := strconv.ParseInt(targetIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.socialClient.FollowUser(ctx, &api.FollowUserRequest{
		FollowerId:  userID.(int64),
		FollowingId: targetID,
	})

	if err != nil {
		logger.Error("Failed to follow user", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to follow user"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User followed successfully",
	})
}

// 取消关注
func (h *SocialHandler) UnfollowUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	targetIDStr := c.Param("id")
	targetID, err := strconv.ParseInt(targetIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := h.socialClient.UnfollowUser(ctx, &api.UnfollowUserRequest{
		FollowerId:  userID.(int64),
		FollowingId: targetID,
	})

	if err != nil {
		logger.Error("Failed to unfollow user", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unfollow user"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User unfollowed successfully",
	})
}

// 获取关注列表
func (h *SocialHandler) GetFollowing(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")
	page, _ := strconv.ParseInt(pageStr, 10, 32)
	size, _ := strconv.ParseInt(sizeStr, 10, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.socialClient.GetFollowing(ctx, &api.GetFollowingRequest{
		UserId: userID.(int64),
		Page:   int32(page),
		Size:   int32(size),
	})

	if err != nil {
		logger.Error("Failed to get following list", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get following list"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	users := make([]gin.H, len(resp.Users))
	for i, user := range resp.Users {
		users[i] = gin.H{
			"id":              user.Id,
			"username":        user.Username,
			"email":           user.Email,
			"avatar":          user.Avatar,
			"nickname":        user.Nickname,
			"bio":             user.Bio,
			"followers_count": user.FollowersCount,
			"following_count": user.FollowingCount,
			"videos_count":    user.VideosCount,
			"likes_count":     user.LikesCount,
			"is_verified":     user.IsVerified,
			"created_at":      user.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": resp.Total,
	})
}

// 获取粉丝列表
func (h *SocialHandler) GetFollowers(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")
	page, _ := strconv.ParseInt(pageStr, 10, 32)
	size, _ := strconv.ParseInt(sizeStr, 10, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.socialClient.GetFollowers(ctx, &api.GetFollowersRequest{
		UserId: userID.(int64),
		Page:   int32(page),
		Size:   int32(size),
	})

	if err != nil {
		logger.Error("Failed to get followers list", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get followers list"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	users := make([]gin.H, len(resp.Users))
	for i, user := range resp.Users {
		users[i] = gin.H{
			"id":              user.Id,
			"username":        user.Username,
			"email":           user.Email,
			"avatar":          user.Avatar,
			"nickname":        user.Nickname,
			"bio":             user.Bio,
			"followers_count": user.FollowersCount,
			"following_count": user.FollowingCount,
			"videos_count":    user.VideosCount,
			"likes_count":     user.LikesCount,
			"is_verified":     user.IsVerified,
			"created_at":      user.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"total": resp.Total,
	})
}

// 点赞视频
func (h *SocialHandler) LikeVideo(c *gin.Context) {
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

	resp, err := h.socialClient.LikeVideo(ctx, &api.LikeVideoRequest{
		UserId:  userID.(int64),
		VideoId: videoID,
	})

	if err != nil {
		logger.Error("Failed to like video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Video liked successfully",
	})
}

// 取消点赞
func (h *SocialHandler) UnlikeVideo(c *gin.Context) {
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

	resp, err := h.socialClient.UnlikeVideo(ctx, &api.UnlikeVideoRequest{
		UserId:  userID.(int64),
		VideoId: videoID,
	})

	if err != nil {
		logger.Error("Failed to unlike video", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike video"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Video unliked successfully",
	})
}

// 添加评论
func (h *SocialHandler) AddComment(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req struct {
		Content  string `json:"content" binding:"required"`
		ParentID int64  `json:"parent_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	resp, err := h.socialClient.AddComment(ctx, &api.AddCommentRequest{
		UserId:   userID.(int64),
		VideoId:  videoID,
		Content:  req.Content,
		ParentId: req.ParentID,
	})

	if err != nil {
		logger.Error("Failed to add comment", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add comment"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Comment added successfully",
		"comment": gin.H{
			"id":            resp.Comment.Id,
			"content":       resp.Comment.Content,
			"user_id":       resp.Comment.UserId,
			"video_id":      resp.Comment.VideoId,
			"parent_id":     resp.Comment.ParentId,
			"likes_count":   resp.Comment.LikesCount,
			"replies_count": resp.Comment.RepliesCount,
			"created_at":    resp.Comment.CreatedAt,
			"user": gin.H{
				"id":       resp.Comment.User.Id,
				"username": resp.Comment.User.Username,
				"avatar":   resp.Comment.User.Avatar,
			},
		},
	})
}

// 获取视频评论
func (h *SocialHandler) GetVideoComments(c *gin.Context) {
	videoIDStr := c.Param("id")
	videoID, err := strconv.ParseInt(videoIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid video ID"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "20")
	page, _ := strconv.ParseInt(pageStr, 10, 32)
	size, _ := strconv.ParseInt(sizeStr, 10, 32)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.socialClient.GetVideoComments(ctx, &api.GetVideoCommentsRequest{
		VideoId: videoID,
		Page:    int32(page),
		Size:    int32(size),
	})

	if err != nil {
		logger.Error("Failed to get video comments", logger.ErrorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get video comments"})
		return
	}

	if !resp.Success {
		c.JSON(http.StatusBadRequest, gin.H{"error": resp.Message})
		return
	}

	comments := make([]gin.H, len(resp.Comments))
	for i, comment := range resp.Comments {
		comments[i] = gin.H{
			"id":            comment.Id,
			"content":       comment.Content,
			"user_id":       comment.UserId,
			"video_id":      comment.VideoId,
			"parent_id":     comment.ParentId,
			"likes_count":   comment.LikesCount,
			"replies_count": comment.RepliesCount,
			"created_at":    comment.CreatedAt,
			"user": gin.H{
				"id":       comment.User.Id,
				"username": comment.User.Username,
				"avatar":   comment.User.Avatar,
			},
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"comments": comments,
		"total":    resp.Total,
	})
}

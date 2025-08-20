package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetRecommendations 获取推荐内容
func GetRecommendations(c *gin.Context) {
	// 模拟推荐数据
	recommendations := []gin.H{
		{
			"id":          1,
			"title":       "推荐视频1",
			"description": "这是一个推荐的视频",
			"url":         "https://example.com/recommend1.mp4",
			"thumbnail":   "https://example.com/thumb1.jpg",
			"user_id":     1,
			"views":       5000,
			"likes":       500,
			"score":       0.95,
			"created_at":  "2024-01-01T00:00:00Z",
		},
		{
			"id":          2,
			"title":       "推荐视频2",
			"description": "这是另一个推荐的视频",
			"url":         "https://example.com/recommend2.mp4",
			"thumbnail":   "https://example.com/thumb2.jpg",
			"user_id":     2,
			"views":       3000,
			"likes":       300,
			"score":       0.88,
			"created_at":  "2024-01-02T00:00:00Z",
		},
		{
			"id":          3,
			"title":       "推荐视频3",
			"description": "第三个推荐的视频",
			"url":         "https://example.com/recommend3.mp4",
			"thumbnail":   "https://example.com/thumb3.jpg",
			"user_id":     3,
			"views":       2000,
			"likes":       200,
			"score":       0.82,
			"created_at":  "2024-01-03T00:00:00Z",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendations": recommendations,
		"total":           len(recommendations),
		"algorithm":       "collaborative_filtering",
	})
}

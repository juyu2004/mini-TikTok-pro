package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetMessages 获取消息列表
func GetMessages(c *gin.Context) {
	// 模拟数据
	messages := []gin.H{
		{
			"id":          1,
			"sender_id":   1,
			"receiver_id": 2,
			"content":     "你好！",
			"type":        "text",
			"created_at":  "2024-01-01T00:00:00Z",
		},
		{
			"id":          2,
			"sender_id":   2,
			"receiver_id": 1,
			"content":     "你好，很高兴认识你！",
			"type":        "text",
			"created_at":  "2024-01-01T00:01:00Z",
		},
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
		"total":    len(messages),
	})
}

// SendMessage 发送消息
func SendMessage(c *gin.Context) {
	var req struct {
		ReceiverID int64  `json:"receiver_id" binding:"required"`
		Content    string `json:"content" binding:"required"`
		Type       string `json:"type" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 模拟发送消息
	message := gin.H{
		"id":          3,
		"sender_id":   1,
		"receiver_id": req.ReceiverID,
		"content":     req.Content,
		"type":        req.Type,
		"created_at":  "2024-01-01T00:02:00Z",
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Message sent successfully",
		"data":    message,
	})
}

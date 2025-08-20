package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID             int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	Username       string         `json:"username" gorm:"uniqueIndex;not null;size:50"`
	Email          string         `json:"email" gorm:"uniqueIndex;not null;size:100"`
	PasswordHash   string         `json:"-" gorm:"not null;size:255"`
	Nickname       string         `json:"nickname" gorm:"size:50"`
	Avatar         string         `json:"avatar" gorm:"size:255"`
	Bio            string         `json:"bio" gorm:"size:500"`
	FollowersCount int32          `json:"followers_count" gorm:"default:0"`
	FollowingCount int32          `json:"following_count" gorm:"default:0"`
	VideosCount    int32          `json:"videos_count" gorm:"default:0"`
	LikesCount     int32          `json:"likes_count" gorm:"default:0"`
	IsVerified     bool           `json:"is_verified" gorm:"default:false"`
	IsActive       bool           `json:"is_active" gorm:"default:true"`
	LastLoginAt    *time.Time     `json:"last_login_at"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate 创建前的钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now()
	}
	if u.UpdatedAt.IsZero() {
		u.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	u.UpdatedAt = time.Now()
	return nil
}

// ToProto 转换为protobuf消息
func (u *User) ToProto() *User {
	return &User{
		ID:             u.ID,
		Username:       u.Username,
		Email:          u.Email,
		Nickname:       u.Nickname,
		Avatar:         u.Avatar,
		Bio:            u.Bio,
		FollowersCount: u.FollowersCount,
		FollowingCount: u.FollowingCount,
		VideosCount:    u.VideosCount,
		LikesCount:     u.LikesCount,
		IsVerified:     u.IsVerified,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}

// UserProfile 用户资料（用于展示）
type UserProfile struct {
	ID             int64     `json:"id"`
	Username       string    `json:"username"`
	Nickname       string    `json:"nickname"`
	Avatar         string    `json:"avatar"`
	Bio            string    `json:"bio"`
	FollowersCount int32     `json:"followers_count"`
	FollowingCount int32     `json:"following_count"`
	VideosCount    int32     `json:"videos_count"`
	LikesCount     int32     `json:"likes_count"`
	IsVerified     bool      `json:"is_verified"`
	IsFollowing    bool      `json:"is_following"`
	CreatedAt      time.Time `json:"created_at"`
}

// UserStats 用户统计信息
type UserStats struct {
	UserID         int64 `json:"user_id"`
	FollowersCount int32 `json:"followers_count"`
	FollowingCount int32 `json:"following_count"`
	VideosCount    int32 `json:"videos_count"`
	LikesCount     int32 `json:"likes_count"`
	ViewsCount     int32 `json:"views_count"`
}

// UserSearch 用户搜索
type UserSearch struct {
	Keyword string `json:"keyword"`
	Page    int32  `json:"page"`
	Size    int32  `json:"size"`
	Total   int32  `json:"total"`
	Users   []User `json:"users"`
}

// UserAuth 用户认证信息
type UserAuth struct {
	UserID       int64     `json:"user_id"`
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// UserSession 用户会话
type UserSession struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64     `json:"user_id" gorm:"not null;index"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null;size:255"`
	IP        string    `json:"ip" gorm:"size:45"`
	UserAgent string    `json:"user_agent" gorm:"size:500"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserSession) TableName() string {
	return "user_sessions"
}

// UserVerification 用户验证
type UserVerification struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64     `json:"user_id" gorm:"not null;index"`
	Type      string    `json:"type" gorm:"not null;size:20"` // email, phone, id_card
	Code      string    `json:"code" gorm:"not null;size:10"`
	Status    string    `json:"status" gorm:"not null;size:20"` // pending, verified, failed
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserVerification) TableName() string {
	return "user_verifications"
}

// UserSettings 用户设置
type UserSettings struct {
	ID                    int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID                int64     `json:"user_id" gorm:"uniqueIndex;not null"`
	EmailNotification     bool      `json:"email_notification" gorm:"default:true"`
	PushNotification      bool      `json:"push_notification" gorm:"default:true"`
	PrivateAccount        bool      `json:"private_account" gorm:"default:false"`
	AllowComments         bool      `json:"allow_comments" gorm:"default:true"`
	AllowDuets            bool      `json:"allow_duets" gorm:"default:true"`
	AllowStitches         bool      `json:"allow_stitches" gorm:"default:true"`
	ShowLikedVideos       bool      `json:"show_liked_videos" gorm:"default:true"`
	ShowFollowingActivity bool      `json:"show_following_activity" gorm:"default:true"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// TableName 指定表名
func (UserSettings) TableName() string {
	return "user_settings"
}

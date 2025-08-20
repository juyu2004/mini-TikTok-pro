package models

import (
	"time"

	"gorm.io/gorm"
)

// Follow 关注关系模型
type Follow struct {
	ID          int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	FollowerID  int64          `json:"follower_id" gorm:"not null;index:idx_follower_following"`
	FollowingID int64          `json:"following_id" gorm:"not null;index:idx_follower_following"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	Follower  *User `json:"follower,omitempty" gorm:"foreignKey:FollowerID"`
	Following *User `json:"following,omitempty" gorm:"foreignKey:FollowingID"`
}

// TableName 指定表名
func (Follow) TableName() string {
	return "follows"
}

// BeforeCreate 创建前的钩子
func (f *Follow) BeforeCreate(tx *gorm.DB) error {
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now()
	}
	if f.UpdatedAt.IsZero() {
		f.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (f *Follow) BeforeUpdate(tx *gorm.DB) error {
	f.UpdatedAt = time.Now()
	return nil
}

// VideoLike 视频点赞模型
type VideoLike struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64          `json:"user_id" gorm:"not null;index:idx_user_video"`
	VideoID   int64          `json:"video_id" gorm:"not null;index:idx_user_video"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User  *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Video *Video `json:"video,omitempty" gorm:"foreignKey:VideoID"`
}

// TableName 指定表名
func (VideoLike) TableName() string {
	return "video_likes"
}

// BeforeCreate 创建前的钩子
func (vl *VideoLike) BeforeCreate(tx *gorm.DB) error {
	if vl.CreatedAt.IsZero() {
		vl.CreatedAt = time.Now()
	}
	if vl.UpdatedAt.IsZero() {
		vl.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (vl *VideoLike) BeforeUpdate(tx *gorm.DB) error {
	vl.UpdatedAt = time.Now()
	return nil
}

// Comment 评论模型
type Comment struct {
	ID           int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID       int64          `json:"user_id" gorm:"not null;index"`
	VideoID      int64          `json:"video_id" gorm:"not null;index"`
	Content      string         `json:"content" gorm:"not null;size:1000"`
	ParentID     *int64         `json:"parent_id" gorm:"index"` // 父评论ID，用于回复
	LikesCount   int32          `json:"likes_count" gorm:"default:0"`
	RepliesCount int32          `json:"replies_count" gorm:"default:0"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User    *User         `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Video   *Video        `json:"video,omitempty" gorm:"foreignKey:VideoID"`
	Parent  *Comment      `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Replies []Comment     `json:"replies,omitempty" gorm:"foreignKey:ParentID"`
	Likes   []CommentLike `json:"likes,omitempty" gorm:"foreignKey:CommentID"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}

// BeforeCreate 创建前的钩子
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now()
	}
	if c.UpdatedAt.IsZero() {
		c.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (c *Comment) BeforeUpdate(tx *gorm.DB) error {
	c.UpdatedAt = time.Now()
	return nil
}

// CommentLike 评论点赞模型
type CommentLike struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64          `json:"user_id" gorm:"not null;index:idx_user_comment"`
	CommentID int64          `json:"comment_id" gorm:"not null;index:idx_user_comment"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User    *User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Comment *Comment `json:"comment,omitempty" gorm:"foreignKey:CommentID"`
}

// TableName 指定表名
func (CommentLike) TableName() string {
	return "comment_likes"
}

// BeforeCreate 创建前的钩子
func (cl *CommentLike) BeforeCreate(tx *gorm.DB) error {
	if cl.CreatedAt.IsZero() {
		cl.CreatedAt = time.Now()
	}
	if cl.UpdatedAt.IsZero() {
		cl.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (cl *CommentLike) BeforeUpdate(tx *gorm.DB) error {
	cl.UpdatedAt = time.Now()
	return nil
}

// VideoShare 视频分享模型
type VideoShare struct {
	ID        int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    int64          `json:"user_id" gorm:"not null;index"`
	VideoID   int64          `json:"video_id" gorm:"not null;index"`
	Platform  string         `json:"platform" gorm:"not null;size:50"` // 分享平台
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联
	User  *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Video *Video `json:"video,omitempty" gorm:"foreignKey:VideoID"`
}

// TableName 指定表名
func (VideoShare) TableName() string {
	return "video_shares"
}

// BeforeCreate 创建前的钩子
func (vs *VideoShare) BeforeCreate(tx *gorm.DB) error {
	if vs.CreatedAt.IsZero() {
		vs.CreatedAt = time.Now()
	}
	if vs.UpdatedAt.IsZero() {
		vs.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (vs *VideoShare) BeforeUpdate(tx *gorm.DB) error {
	vs.UpdatedAt = time.Now()
	return nil
}

// ShareStats 分享统计模型
type ShareStats struct {
	Platform string `json:"platform" gorm:"primaryKey;size:50"`
	Count    int32  `json:"count" gorm:"default:0"`
}

// TableName 指定表名
func (ShareStats) TableName() string {
	return "share_stats"
}

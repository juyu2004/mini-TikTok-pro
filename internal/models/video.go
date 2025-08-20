package models

import (
	"time"

	"gorm.io/gorm"
)

// Video 视频模型
type Video struct {
	ID            int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID        int64          `json:"user_id" gorm:"not null;index"`
	Title         string         `json:"title" gorm:"not null;size:200"`
	Description   string         `json:"description" gorm:"size:1000"`
	FilePath      string         `json:"file_path" gorm:"not null;size:500"`
	ThumbnailPath string         `json:"thumbnail_path" gorm:"size:500"`
	Duration      int32          `json:"duration" gorm:"default:0"` // 秒
	FileSize      int64          `json:"file_size" gorm:"default:0"` // 字节
	Format        string         `json:"format" gorm:"size:20"`
	Width         int32          `json:"width" gorm:"default:0"`
	Height        int32          `json:"height" gorm:"default:0"`
	ViewsCount    int32          `json:"views_count" gorm:"default:0"`
	LikesCount    int32          `json:"likes_count" gorm:"default:0"`
	CommentsCount int32          `json:"comments_count" gorm:"default:0"`
	SharesCount   int32          `json:"shares_count" gorm:"default:0"`
	IsPublic      bool           `json:"is_public" gorm:"default:true"`
	Status        string         `json:"status" gorm:"default:'processing';size:20"` // processing, ready, failed
	Category      string         `json:"category" gorm:"size:50"`
	Tags          string         `json:"tags" gorm:"size:500"`
	Location      string         `json:"location" gorm:"size:100"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	
	// 关联
	User     *User       `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Comments []Comment   `json:"comments,omitempty" gorm:"foreignKey:VideoID"`
	Likes    []VideoLike `json:"likes,omitempty" gorm:"foreignKey:VideoID"`
}

// TableName 指定表名
func (Video) TableName() string {
	return "videos"
}

// BeforeCreate 创建前的钩子
func (v *Video) BeforeCreate(tx *gorm.DB) error {
	if v.CreatedAt.IsZero() {
		v.CreatedAt = time.Now()
	}
	if v.UpdatedAt.IsZero() {
		v.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (v *Video) BeforeUpdate(tx *gorm.DB) error {
	v.UpdatedAt = time.Now()
	return nil
}

// ToProto 转换为protobuf消息
func (v *Video) ToProto() *Video {
	return &Video{
		ID:            v.ID,
		UserID:        v.UserID,
		Title:         v.Title,
		Description:   v.Description,
		FilePath:      v.FilePath,
		ThumbnailPath: v.ThumbnailPath,
		Duration:      v.Duration,
		FileSize:      v.FileSize,
		Format:        v.Format,
		Width:         v.Width,
		Height:        v.Height,
		ViewsCount:    v.ViewsCount,
		LikesCount:    v.LikesCount,
		CommentsCount: v.CommentsCount,
		SharesCount:   v.SharesCount,
		IsPublic:      v.IsPublic,
		Status:        v.Status,
		CreatedAt:     v.CreatedAt,
		UpdatedAt:     v.UpdatedAt,
	}
}





// VideoView 视频观看记录
type VideoView struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    *int64    `json:"user_id" gorm:"index"` // 可以为空，表示匿名用户
	VideoID   int64     `json:"video_id" gorm:"not null;index"`
	IP        string    `json:"ip" gorm:"size:45"`
	UserAgent string    `json:"user_agent" gorm:"size:500"`
	Duration  int32     `json:"duration" gorm:"default:0"` // 观看时长（秒）
	CreatedAt time.Time `json:"created_at"`
	
	// 关联
	User  *User  `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Video *Video `json:"video,omitempty" gorm:"foreignKey:VideoID"`
}

// TableName 指定表名
func (VideoView) TableName() string {
	return "video_views"
}

// BeforeCreate 创建前的钩子
func (vv *VideoView) BeforeCreate(tx *gorm.DB) error {
	if vv.CreatedAt.IsZero() {
		vv.CreatedAt = time.Now()
	}
	return nil
}



// VideoCategory 视频分类
type VideoCategory struct {
	ID          int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"not null;size:50"`
	Description string    `json:"description" gorm:"size:200"`
	Icon        string    `json:"icon" gorm:"size:100"`
	Sort        int32     `json:"sort" gorm:"default:0"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 指定表名
func (VideoCategory) TableName() string {
	return "video_categories"
}

// BeforeCreate 创建前的钩子
func (vc *VideoCategory) BeforeCreate(tx *gorm.DB) error {
	if vc.CreatedAt.IsZero() {
		vc.CreatedAt = time.Now()
	}
	if vc.UpdatedAt.IsZero() {
		vc.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (vc *VideoCategory) BeforeUpdate(tx *gorm.DB) error {
	vc.UpdatedAt = time.Now()
	return nil
}

// VideoTag 视频标签
type VideoTag struct {
	ID        int64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"not null;size:50;uniqueIndex"`
	Count     int32     `json:"count" gorm:"default:0"`
	IsHot     bool      `json:"is_hot" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (VideoTag) TableName() string {
	return "video_tags"
}

// BeforeCreate 创建前的钩子
func (vt *VideoTag) BeforeCreate(tx *gorm.DB) error {
	if vt.CreatedAt.IsZero() {
		vt.CreatedAt = time.Now()
	}
	if vt.UpdatedAt.IsZero() {
		vt.UpdatedAt = time.Now()
	}
	return nil
}

// BeforeUpdate 更新前的钩子
func (vt *VideoTag) BeforeUpdate(tx *gorm.DB) error {
	vt.UpdatedAt = time.Now()
	return nil
}

// VideoTagRelation 视频标签关系
type VideoTagRelation struct {
	ID      int64 `json:"id" gorm:"primaryKey;autoIncrement"`
	VideoID int64 `json:"video_id" gorm:"not null;index"`
	TagID   int64 `json:"tag_id" gorm:"not null;index"`
	
	// 关联
	Video *Video   `json:"video,omitempty" gorm:"foreignKey:VideoID"`
	Tag   *VideoTag `json:"tag,omitempty" gorm:"foreignKey:TagID"`
}

// TableName 指定表名
func (VideoTagRelation) TableName() string {
	return "video_tag_relations"
}

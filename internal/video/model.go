package video

import "time"

// videos.status 的取值。用常量代替 0/1/2 这种魔法数字
const (
	StatusProcessing uint8 = 0 // 处理中：记录已建、文件还没落地或还没校验
	StatusPublished  uint8 = 1 // 可播放：Feed 只查这个
	StatusDeleted    uint8 = 2 // 已删除（软删）
)

type Video struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	AccountID    uint64    `gorm:"not null" json:"account_id"`
	Title        string    `gorm:"size:128;not null;default:''" json:"title"`
	PlayURL      string    `gorm:"size:255;not null" json:"play_url"`
	CoverURL     string    `gorm:"size:255;not null;default:''" json:"cover_url"`
	Status       uint8     `gorm:"not null;default:0" json:"status"`
	LikeCount    uint64    `gorm:"not null;default:0" json:"like_count"`
	CommentCount uint64    `gorm:"not null;default:0" json:"comment_count"`
	CreatedAt    time.Time `gorm:"type:datetime(3)" json:"created_at"`
}

// GORM 默认会把 Video 映射成 videos，显式更安全
func (Video) TableName() string {
	return "videos"
}

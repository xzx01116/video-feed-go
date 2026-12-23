package video

import (
	"time"

	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

// Create 插入一条记录，调用后 v.ID 会被 GORM 自动回填成自增主键
func (r *Repo) Create(v *Video) error {
	return r.db.Create(v).Error
}

// MarkPublished 文件落盘成功后，把记录从处理中改成可播放
func (r *Repo) MarkPublished(id uint64, playURL string) error {
	result := r.db.Model(&Video{}).Where("id = ? AND status = ?", id, StatusProcessing).
		Updates(map[string]any{
			"play_url": playURL,
			"status":   StatusPublished,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repo) GetByID(id uint64) (*Video, error) {
	var v Video
	if err := r.db.First(&v, id).Error; err != nil {
		return nil, err
	}
	return &v, nil
}

// DeleteByID 落盘失败时回收那条占位记录，避免留下 status=0 的脏数据
func (r *Repo) DeleteByID(id uint64) error {
	return r.db.Delete(&Video{}, id).Error
}

// DeleteProcessingByID 只删除处于处理中的视频记录
func (r *Repo) DeleteProcessingByID(id uint64) (bool, error) {
	result := r.db.Where("id = ? AND status = ?", id, StatusProcessing).Delete(&Video{})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

// 实现查询最新视频
func (r *Repo) ListLatest(cursorTime *time.Time, cursorID uint64, limit int) ([]Video, error) {
	var videos []Video
	// 先限定只查已发布的视频
	query := r.db.Where("status = ?", StatusPublished)
	// 有游标时，继续限定查询范围
	if cursorTime != nil {
		query = query.Where(
			"created_at < ? OR (created_at = ? AND id < ?)",
			*cursorTime, *cursorTime, cursorID,
		)
	}
	err := query.
		Order("created_at DESC, id DESC"). // Order 让最新的视频排在前面
		Limit(limit).                      // Limit 限制返回条数
		Find(&videos).Error                // 把查到的记录写入 videos

	return videos, err

}

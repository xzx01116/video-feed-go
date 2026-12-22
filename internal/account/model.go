package account

import "time"

type Account struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:32;not null" json:"username"`
	PasswordHash string    `gorm:"size:100;not null" json:"-"` // 任何把这个结构体直接返回给前端的代码，密码哈希都不会泄漏出去
	Nickname     string    `gorm:"size:32;not null;default:''" json:"nickname"`
	AvatarURL    string    `gorm:"size:255;not null;default:''" json:"avatar_url"`
	CreatedAt    time.Time `gorm:"type:datetime(3)" json:"created_at"`
	UpdatedAt    time.Time `gorm:"type:datetime(3)" json:"updated_at"`
}

// 显示定义这个结构体对应的表名
func (Account) TableName() string {
	return "accounts"
}

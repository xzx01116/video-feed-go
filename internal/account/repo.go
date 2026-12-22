package account

import "gorm.io/gorm"

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Create(a *Account) error {
	return r.db.Create(a).Error
}

func (r *Repo) GetByUsername(username string) (*Account, error) {
	var a Account
	if err := r.db.Where("username = ?", username).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// 配合中间件，中间件拿到id，调用这个接口可以得到完整账号信息
func (r *Repo) GetByID(id uint64) (*Account, error) { // 参数类型uint64 必须和`claims.AccountID一致，否则调用处要强转
	var a Account
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

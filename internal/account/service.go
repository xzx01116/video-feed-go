package account

import (
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 哨兵错误
var (
	ErrUsernameTaken      = errors.New("username already taken") // 重复的用户名
	ErrInvalidInput       = errors.New("invalid input")          // 用户输入的参数格式不对
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountNotFound    = errors.New("account not found") // 账号不存在
)

type Service struct {
	repo *Repo
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(username, password string) (*Account, error) {
	username = strings.TrimSpace(username)       //避免" xzx " 和"xzx"变成两条记录
	if len(username) < 3 || len(username) > 32 { // 建表时 VARCHAR(32)
		return nil, ErrInvalidInput
	}
	if len(password) < 6 || len(password) > 72 { // bcrypt 的 物理上限 ，超过 72 字节会被静默截断
		return nil, ErrInvalidInput
	}
	// 把明文换成不可逆的哈希，同时自带随机盐。同样的密码每次结果都不同
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	a := &Account{
		Username:     username,
		PasswordHash: string(hash),
		Nickname:     username,
	}
	if err := s.repo.Create(a); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrUsernameTaken
		}
		return nil, err
	}
	return a, nil
}

func (s *Service) Login(username, password string) (*Account, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrInvalidInput
	}
	a, err := s.repo.GetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	return a, nil
}

// handler 只依赖 service,所以这一层也要写
func (s *Service) GetByID(id uint64) (*Account, error) {
	a, err := s.repo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return a, nil
}

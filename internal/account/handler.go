package account

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"video-feed/internal/pkg/middleware"
	"video-feed/internal/pkg/token"
)

type Handler struct {
	svc    *Service
	secret string
	ttl    time.Duration
}

func NewHandler(svc *Service, secret string, ttl time.Duration) *Handler {
	return &Handler{svc: svc, secret: secret, ttl: ttl}
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

func (h *Handler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数不合法"})
		return
	}
	a, err := h.svc.Register(req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrUsernameTaken):
			// `409 Conflict` 表示"请求和服务器当前状态冲突"——用户名已被占用正是这个语义
			c.JSON(http.StatusConflict, gin.H{"code": 409, "msg": "用户名已存在"})
		case errors.Is(err, ErrInvalidInput):
			// 客户端参数有问题
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "用户名或密码格式不合法"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "服务异常"})
		}
		return
	}
	// HTTP 状态码200,业务码code: 0 （常见约定，0 表示成功）
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": a})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数不合法"})
		return
	}
	a, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			// 401 = 没通过身份验证
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "用户名或密码错误"})
		case errors.Is(err, ErrInvalidInput):
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "用户名和密码不能为空"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "服务异常"})
		}
		return
	}
	// 只放 id 进 payload，不放用户名——id 是内部标识，不会变；用户名理论上可以改
	tk, err := token.Generate(h.secret, a.ID, h.ttl)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "服务异常"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"token":   tk,
			"account": a,
		},
	})

}

func (h *Handler) Me(c *gin.Context) {
	idAny, ok := c.Get(middleware.CtxAccountID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未登录"})
		return
	}
	a, err := h.svc.GetByID(idAny.(uint64))
	if err != nil {
		switch {
		case errors.Is(err, ErrAccountNotFound):
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号不存在"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "服务异常"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": a})
}

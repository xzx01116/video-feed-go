package video

import (
	"errors"
	"log"
	"net/http"
	"video-feed/internal/pkg/middleware"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

// Upload 处理视频上传请求
func (h *Handler) Upload(c *gin.Context) {
	// 1. 获取当前登录用户 ID
	idAny, ok := c.Get(middleware.CtxAccountID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "未登录",
		})
		return
	}
	// 2. 类型断言
	accountID, ok := idAny.(uint64)
	if !ok {
		log.Printf("invalid accountID type: %T", idAny)
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  "服务异常，请稍后重试",
		})
		return
	}
	// 限制整个 HTTP 请求体大小，额外预留 1MiB 给表单字段
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		MaxFileSize+(1<<20),
	)
	// 3. 获取上传的视频文件
	file, err := c.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"code": 413,
				"msg":  "上传请求体过大",
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "请正确上传视频文件",
		})
		return
	}
	// 4. 获取视频标题
	title := c.PostForm("title")
	// 5. 调用 Service 层处理视频上传
	v, err := h.svc.Upload(accountID, title, file)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidTitle):
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "视频标题不能为空且不能超过128个字符",
			})

		case errors.Is(err, ErrFileEmpty):
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "上传文件不能为空",
			})

		case errors.Is(err, ErrFileTooLarge):
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "视频大小不能超过50MB",
			})

		case errors.Is(err, ErrInvalidMP4):
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"msg":  "仅支持MP4格式的视频",
			})

		default:
			log.Printf("upload video failed, accountID=%d, err=%v",
				accountID, err)

			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "服务异常，请稍后重试",
			})
		}
		return
	}

	// 6. 上传成功，返回视频信息
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": v,
	})
}

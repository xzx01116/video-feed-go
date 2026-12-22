package middleware

import (
	"net/http"
	"strings"
	"video-feed/internal/pkg/token"

	"github.com/gin-gonic/gin"
)

const CtxAccountID = "account_id"

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization") // 从请求头里取Authorization: Bearer eyJhbGci...
		if !strings.HasPrefix(h, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "缺少登录凭证"})
			return
		}
		// 把`Bearer ` 前缀切掉，然后验签
		claims, err := token.Parse(secret, strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "登录已过期，请重新登录"})
			return
		}
		// 把 token 里的用户 id 写进 本次请求的上下文，后面 handler 用`c.Get(CtxAccountID)` 就能拿到，不用再解析一遍 token。
		c.Set(CtxAccountID, claims.AccountID)
		c.Next()
	}
}

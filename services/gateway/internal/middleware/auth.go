package middleware

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
)

const ContextUserKey = "auth_user"

// AuthUser 存储在 Gin Context 中的用户信息结构
type AuthUser struct {
	ID       uint
	Username string
}

// AuthRequired 强制鉴权中间件：如果 Token 验证失败，将直接中断请求并返回 401
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := parseUser(c)
		if !ok {
			// 在返回错误前，主动读取并丢弃 Request Body
			// 这是为了防止客户端正在上传大文件时，由于后端提前关闭连接导致客户端报 ERR_CONNECTION_RESET 错误
			errStr := c.GetString("auth_error")
			io.Copy(io.Discard, c.Request.Body)
			c.Request.Body.Close()
			c.JSON(http.StatusOK, gin.H{"code": errcode.Unauthorized, "msg": errcode.GetMsg(errcode.Unauthorized) + " " + errStr})
			c.Abort() // 中断后续的 Handler 执行
			return
		}
		// 验证通过，将用户信息存入 Context 供后续业务逻辑使用
		c.Set(ContextUserKey, u)
		c.Next()
	}
}

// OptionalAuth 可选鉴权中间件：尝试解析 Token，但不强制要求，解析失败也会继续执行后续逻辑
func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u, ok := parseUser(c); ok {
			c.Set(ContextUserKey, u)
		}
		c.Next()
	}
}

// parseUser 统一的 Token 解析逻辑，支持 Header 中的 "Token" 或 "Authorization" 字段
func parseUser(c *gin.Context) (*AuthUser, bool) {
	// 1. 尝试从自定义 Header "Token" 获取
	token := c.GetHeader("Token")
	if token == "" {
		// 2. 尝试从标准 "Authorization" 获取，支持 Bearer 格式
		token = c.GetHeader("Authorization")
		if strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = strings.TrimSpace(token[7:])
		}
	}
	if token == "" {
		return nil, false
	}
	// 3. 调用 JWT 库进行解析与合法性验证
	claims, err := auth.ParseToken(token)
	if err != nil {
		// 记录错误原因到 Context，方便 AuthRequired 返回具体的失败原因
		c.Set("auth_error", err.Error())
		return nil, false
	}
	return &AuthUser{ID: claims.UserID, Username: claims.Username}, true
}

// GetUser 辅助函数：从 Gin Context 中快速提取已登录的用户对象
func GetUser(c *gin.Context) (*AuthUser, bool) {
	v, ok := c.Get(ContextUserKey)
	if !ok {
		return nil, false
	}
	u, ok := v.(*AuthUser)
	return u, ok
}

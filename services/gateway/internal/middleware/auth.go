package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
)

const ContextUserKey = "auth_user"

type AuthUser struct {
	ID       uint
	Username string
}

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		u, ok := parseUser(c)
		if !ok {
			c.JSON(http.StatusOK, gin.H{"code": errcode.Unauthorized, "msg": errcode.GetMsg(errcode.Unauthorized)})
			c.Abort()
			return
		}
		c.Set(ContextUserKey, u)
		c.Next()
	}
}

func OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if u, ok := parseUser(c); ok {
			c.Set(ContextUserKey, u)
		}
		c.Next()
	}
}

func parseUser(c *gin.Context) (*AuthUser, bool) {
	token := c.GetHeader("Token")
	if token == "" {
		token = c.GetHeader("Authorization")
		if strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = strings.TrimSpace(token[7:])
		}
	}
	if token == "" {
		return nil, false
	}
	claims, err := auth.ParseToken(token)
	if err != nil {
		return nil, false
	}
	return &AuthUser{ID: claims.UserID, Username: claims.Username}, true
}

func GetUser(c *gin.Context) (*AuthUser, bool) {
	v, ok := c.Get(ContextUserKey)
	if !ok {
		return nil, false
	}
	u, ok := v.(*AuthUser)
	return u, ok
}

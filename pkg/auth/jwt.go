package auth

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 定义 JWT 载荷结构，包含用户 ID 和用户名
type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// jwtSecret 从环境变量获取 JWT 密钥，若未配置则使用开发默认值
func jwtSecret() []byte {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		s = "shortvideo-dev-secret-change-in-production"
	}
	return []byte(s)
}

// IssueToken 为用户签发一个有效期为 7 天的 JWT Token
func IssueToken(userID uint, username string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			// 过期时间：7天后
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			// 签发时间：现在
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}
	// 使用 HS256 算法签名
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(jwtSecret())
}

// ParseToken 验证并解析 JWT Token 字符串
func ParseToken(tokenStr string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		return jwtSecret(), nil
	})
	if err != nil {
		return nil, err
	}
	// 断言并检查有效性
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// UserIDString 将 uint 格式的 UserID 转换为 AIGC 业务使用的字符串格式 (如: u123)
func UserIDString(id uint) string {
	return "u" + strconv.FormatUint(uint64(id), 10)
}

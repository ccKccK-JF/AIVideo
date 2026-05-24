package handler

import (
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"shortvideo/services/gateway/internal/middleware"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
)

func (a *API) Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Nickname string `json:"nickname"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "请填写用户名和密�?)
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if utf8.RuneCountInString(req.Username) < 3 || utf8.RuneCountInString(req.Password) < 6 {
		a.Fail(c, errcode.ParamError, "用户名至�?位，密码至少6�?)
		return
	}
	if _, err := a.Store.GetUserByUsername(req.Username); err == nil {
		a.Fail(c, errcode.ParamError, "用户名已存在")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		a.Fail(c, errcode.InternalServer, "")
		return
	}
	nick := strings.TrimSpace(req.Nickname)
	if nick == "" {
		nick = req.Username
	}
	u := &model.User{Username: req.Username, PasswordHash: hash, Nickname: nick}
	if err := a.Store.CreateUser(u); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	token, err := auth.IssueToken(u.ID, u.Username)
	if err != nil {
		a.Fail(c, errcode.InternalServer, "")
		return
	}
	a.OK(c, gin.H{
		"token": token,
		"user": gin.H{"id": u.ID, "username": u.Username, "nickname": u.Nickname},
	})
}

func (a *API) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	u, err := a.Store.GetUserByUsername(strings.TrimSpace(req.Username))
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		a.Fail(c, errcode.Unauthorized, "用户名或密码错误")
		return
	}
	token, err := auth.IssueToken(u.ID, u.Username)
	if err != nil {
		a.Fail(c, errcode.InternalServer, "")
		return
	}
	a.OK(c, gin.H{
		"token": token,
		"user": gin.H{"id": u.ID, "username": u.Username, "nickname": u.Nickname},
	})
}

func (a *API) Me(c *gin.Context) {
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "")
		return
	}
	user, err := a.Store.GetUser(u.ID)
	if err != nil {
		a.Fail(c, errcode.Unauthorized, "")
		return
	}
	a.OK(c, gin.H{"id": user.ID, "username": user.Username, "nickname": user.Nickname})
}

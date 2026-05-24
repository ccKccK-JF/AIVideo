package handler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/services/gateway/internal/middleware"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"

	"github.com/gin-gonic/gin"
)

func (a *API) videoItem(v model.Video) gin.H {
	item := gin.H{
		"id": v.ID, "user_id": v.UserID, "title": v.Title, "cover": v.Cover, "desc": v.Desc,
		"episodes": v.Episodes, "video_url": v.VideoURL,
		"created_at": v.CreatedAt.Format("2006-01-02 15:04:05"),
		"is_mine":    false,
	}
	if ep, err := a.Store.FirstEpisodeByVideo(v.ID); err == nil {
		item["episode_id"] = ep.ID
		item["analysis_status"] = ep.AnalysisStatus
		if ep.PlotSummary != "" {
			item["desc"] = ep.PlotSummary
		}
		if v.VideoURL == "" {
			item["video_url"] = ep.VideoURL
		}
	}
	return item
}

func (a *API) ListMyVideos(c *gin.Context) {
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "")
		return
	}
	list, err := a.Store.ListVideosByUser(u.ID)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	out := make([]gin.H, 0, len(list))
	for _, v := range list {
		item := a.videoItem(v)
		item["is_mine"] = true
		out = append(out, item)
	}
	a.OK(c, out)
}

func (a *API) DeleteVideo(c *gin.Context) {
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "")
		return
	}
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	v, err := a.Store.GetVideo(id)
	if err != nil {
		a.Fail(c, errcode.VideoNotFound, "")
		return
	}
	if v.UserID != u.ID {
		a.Fail(c, errcode.Unauthorized, "无权删除该视频")
		return
	}
	eps, _ := a.Store.ListEpisodesByVideo(id)
	for _, ep := range eps {
		if ep.LocalPath != "" {
			_ = os.Remove(ep.LocalPath)
		}
	}
	if v.VideoURL != "" && strings.HasPrefix(v.VideoURL, "/uploads/") {
		_ = os.Remove(filepath.Join(".", v.VideoURL))
	}
	if err := a.Store.DeleteVideo(id); err != nil {
		a.Fail(c, errcode.DBError, "删除失败")
		return
	}
	a.OK(c, gin.H{"deleted": true, "id": id})
}

func (a *API) UploadVideoAuth(c *gin.Context) {
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "请先登录")
		return
	}
	title := c.PostForm("title")
	file, err := c.FormFile("video")
	if err != nil {
		logger.L().Error("FormFile error: " + err.Error())
		io.Copy(io.Discard, c.Request.Body)
		c.Request.Body.Close()
		a.Fail(c, errcode.ParamError, "上传视频失败: "+err.Error())
		return
	}
	safeName := filepath.Base(file.Filename)
	safeName = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, safeName)
	filename := fmt.Sprintf("%d_%d_%s", u.ID, time.Now().Unix(), safeName)
	savePath := filepath.Join("./uploads", filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		logger.L().Error("SaveUploadedFile error: " + err.Error())
		a.Fail(c, errcode.InternalServer, "保存视频失败")
		return
	}
	v := &model.Video{
		UserID:    u.ID,
		Title:     title,
		Cover:     "https://picsum.photos/400/600?random=" + strconv.FormatInt(time.Now().Unix(), 10),
		Episodes:  1,
		VideoURL:  "/uploads/" + filename,
		CreatedAt: time.Now(),
	}
	if err := a.Store.CreateVideo(v); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	ep := &model.Episode{
		VideoID:        v.ID,
		Number:         1,
		Duration:       0,
		VideoURL:       v.VideoURL,
		Title:          "第1集",
		LocalPath:      savePath,
		AnalysisStatus: "processing",
	}
	if err := a.Store.DB.Create(ep).Error; err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	if a.Analyzer != nil {
		a.Analyzer.RunAsync(ep.ID, title, savePath)
	}
	a.OK(c, gin.H{
		"id": v.ID, "title": v.Title, "cover": v.Cover,
		"video_url": v.VideoURL, "created_at": v.CreatedAt.Format("2006-01-02 15:04:05"),
		"episode_id": ep.ID, "analysis_status": "processing",
	})
}

// resolveInteractUserID 登录用户用账号 ID，游客用客户端传的匿名 ID
func resolveInteractUserID(c *gin.Context, fallback string) string {
	if u, ok := middleware.GetUser(c); ok {
		return auth.UserIDString(u.ID)
	}
	return fallback
}

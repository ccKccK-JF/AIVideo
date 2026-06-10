package handler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/oss"
	"shortvideo/pkg/redis"
	"shortvideo/services/gateway/internal/middleware"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/store"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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
	// 清除广场视频列表缓存
	redis.Get().Del(c.Request.Context(), "cache:videos:list")
	a.OK(c, gin.H{"deleted": true, "id": id})
}

// UpdateVideoAuth 更新视频信息
func (a *API) UpdateVideoAuth(c *gin.Context) {
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "请先登录")
		return
	}
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	var req struct {
		Title string `json:"title"`
		Desc  string `json:"desc"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}

	v, err := a.Store.GetVideo(id)
	if err != nil {
		a.Fail(c, errcode.VideoNotFound, "")
		return
	}
	if v.UserID != u.ID {
		a.Fail(c, errcode.Unauthorized, "无权修改该视频")
		return
	}

	if err := a.Store.UpdateVideoInfo(id, req.Title, req.Desc); err != nil {
		a.Fail(c, errcode.DBError, "更新失败")
		return
	}
	
	// 清除广场视频列表缓存
	redis.Get().Del(c.Request.Context(), "cache:videos:list")
	a.OK(c, gin.H{"updated": true, "id": id})
}

// UploadVideoAuth 处理带有身份验证的视频上传
func (a *API) UploadVideoAuth(c *gin.Context) {
	// 1. 验证用户登录态
	u, ok := middleware.GetUser(c)
	if !ok {
		a.Fail(c, errcode.Unauthorized, "请先登录")
		return
	}
	title := c.PostForm("title")
	desc := c.PostForm("desc")

	// 2. 获取上传的文件
	file, err := c.FormFile("video")
	if err != nil {
		logger.L().Error("FormFile error: " + err.Error())
		// 优雅丢弃未读数据，防止连接重置 (ERR_CONNECTION_RESET)
		io.Copy(io.Discard, c.Request.Body)
		c.Request.Body.Close()
		a.Fail(c, errcode.ParamError, "上传视频失败: "+err.Error())
		return
	}

	// 3. 文件名安全处理：防止路径穿越和特殊字符问题
	safeName := filepath.Base(file.Filename)
	safeName = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, safeName)

	// 生成唯一的本地存储文件名
	filename := fmt.Sprintf("%d_%d_%s", u.ID, time.Now().Unix(), safeName)
	savePath := filepath.Join("./uploads", filename)

	// 4. 保存文件到本地磁盘 (保留本地副本用于帧提取等本地分析)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		logger.L().Error("SaveUploadedFile error: " + err.Error())
		a.Fail(c, errcode.InternalServer, "保存视频失败")
		return
	}

	// 4.1 尝试上传到公网 OSS (为了让百炼等外部 AI 服务能够下载)
	videoURL := "/uploads/" + filename
	ossURL, err := oss.UploadFile(c.Request.Context(), file, "videos/"+filename)
	if err == nil && ossURL != "" {
		videoURL = ossURL // 上传成功，使用公网 URL
		logger.L().Info("Video uploaded to OSS", zap.String("url", videoURL))
	} else {
		logger.L().Warn("Failed to upload to OSS, fallback to local URL", zap.Error(err))
	}

	// 5. 数据库记录创建：视频主表
	v := &model.Video{
		UserID:    u.ID,
		Title:     title,
		Desc:      desc,
		Cover:     "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=" + title + "&image_size=portrait_4_3", // 使用 AI 生成一张封面
		Episodes:  1,
		VideoURL:  videoURL,
		CreatedAt: time.Now(),
	}
	if err := a.Store.CreateVideo(v); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}

	// 6. 数据库记录创建：剧集明细表
	ep := &model.Episode{
		VideoID:        v.ID,
		Number:         1,
		Duration:       0,
		VideoURL:       v.VideoURL,
		Title:          "第1集",
		LocalPath:      savePath,
		AnalysisStatus: "processing", // 初始状态为处理中
	}
	if err := a.Store.DB.Create(ep).Error; err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}

	// 7. 触发异步 AI 剧情分析任务
	if a.Analyzer != nil {
		a.Analyzer.RunAsync(ep.ID, title, desc, savePath)
	}

	// 8. 清除广场视频列表缓存，确保新上传（processing 状态）立即可见
	redis.Get().Del(c.Request.Context(), "cache:videos:list")

	// 9. 返回成功响应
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

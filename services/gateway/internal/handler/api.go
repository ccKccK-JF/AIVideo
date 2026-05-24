package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"shortvideo/services/gateway/internal/middleware"
	"shortvideo/services/gateway/internal/model"
	"shortvideo/services/gateway/internal/service"
	"shortvideo/services/gateway/internal/store"
	"shortvideo/pkg/auth"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/redis"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type API struct {
	Store       *store.Store
	Interaction *service.InteractionService
	AIGC        *service.AIGCService
	Analyzer    *service.VideoAnalyzer
	Hub         *Hub
	Log         *zap.Logger
}

func (a *API) OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": data})
}

func (a *API) Fail(c *gin.Context, code int, msg string) {
	if msg == "" {
		msg = errcode.GetMsg(code)
	}
	c.JSON(http.StatusOK, gin.H{"code": code, "msg": msg})
}

func (a *API) ListVideos(c *gin.Context) {
	ctx := c.Request.Context()
	cacheKey := "cache:videos:list"

	rdb := redis.Get()
	if cachedData, err := rdb.Get(ctx, cacheKey).Result(); err == nil {
		var out []gin.H
		if err := json.Unmarshal([]byte(cachedData), &out); err == nil {
			a.OK(c, out)
			return
		}
	}

	list, err := a.Store.ListVideos()
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	out := make([]gin.H, 0, len(list))
	for _, v := range list {
		ep, err := a.Store.FirstEpisodeByVideo(v.ID)
		if err != nil || ep.AnalysisStatus != "ready" {
			// 如果第一集还没分析完或�?AIGC 还没生成完，不展示在广场
			continue
		}

		item := gin.H{
			"id": v.ID, "title": v.Title, "cover": v.Cover, "desc": v.Desc,
			"episodes": v.Episodes, "video_url": v.VideoURL,
			"like_count": v.LikeCount, "comment_count": v.CommentCount,
			"created_at": v.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		item["episode_id"] = ep.ID
		item["analysis_status"] = ep.AnalysisStatus
		if ep.PlotSummary != "" {
			item["desc"] = ep.PlotSummary
		}
		if v.VideoURL == "" {
			item["video_url"] = ep.VideoURL
		}
		out = append(out, item)
	}

	if raw, err := json.Marshal(out); err == nil {
		rdb.Set(ctx, cacheKey, raw, 5*time.Minute)
	}

	a.OK(c, out)
}

func (a *API) GetVideo(c *gin.Context) {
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
	a.OK(c, v)
}

// UploadVideo 保留兼容，实际走需登录�?UploadVideoAuth
func (a *API) UploadVideo(c *gin.Context) {
	a.UploadVideoAuth(c)
}

func (a *API) ListHighlights(c *gin.Context) {
	epID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	list, err := a.Store.ListHighlights(epID)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	ctx := c.Request.Context()
	for i := range list {
		cnt, _ := a.Interaction.GetCount(ctx, list[i].ID)
		list[i].Content = list[i].Content
		_ = cnt
	}
	type hlResp struct {
		model.Highlight
		TotalCount int64 `json:"total_count"`
	}
	out := make([]hlResp, len(list))
	for i, h := range list {
		cnt, _ := a.Interaction.GetCount(ctx, h.ID)
		out[i] = hlResp{Highlight: h, TotalCount: cnt}
	}
	a.OK(c, out)
}

func (a *API) HighlightStats(c *gin.Context) {
	hlID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	cnt, _ := a.Interaction.GetCount(c.Request.Context(), hlID)
	a.OK(c, gin.H{"highlight_id": hlID, "total": cnt})
}

func (a *API) Interact(c *gin.Context) {
	var req struct {
		UserID      string `json:"user_id" binding:"required"`
		HighlightID uint   `json:"highlight_id" binding:"required"`
		EpisodeID   uint   `json:"episode_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	hl, err := a.Store.GetHighlight(req.HighlightID)
	if err != nil {
		a.Fail(c, errcode.HighlightNotFound, "")
		return
	}
	epID := req.EpisodeID
	if epID == 0 {
		epID = hl.EpisodeID
	}
	uid := resolveInteractUserID(c, req.UserID)
	total, ok, err := a.Interaction.Record(c.Request.Context(), epID, req.HighlightID, uid, hl.Type)
	if err != nil {
		a.Fail(c, errcode.RedisError, "")
		return
	}
	if !ok {
		a.Fail(c, errcode.InteractionDuplicate, "")
		return
	}
	room := strconv.FormatUint(uint64(epID), 10)
	var emoji string
	var comp map[string]interface{}
	if err := json.Unmarshal([]byte(hl.ComponentJSON), &comp); err == nil {
		if e, ok := comp["emoji"].(string); ok {
			emoji = e
		}
	}
	if emoji == "" {
		emoji = "🔥"
	}
	a.Hub.BroadcastJSON(room, gin.H{
		"type": "count_update", "highlight_id": req.HighlightID, "total": total,
		"highlight_content": hl.Content,
		"emoji":             emoji,
	})
	recent, _ := a.Interaction.GetRecent(c.Request.Context(), epID, 12)
	a.Hub.BroadcastJSON(room, gin.H{"type": "recent_feed", "items": recent})
	a.OK(c, gin.H{"new_count": total})
}

func (a *API) EpisodeRecent(c *gin.Context) {
	epID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	items, _ := a.Interaction.GetRecent(c.Request.Context(), epID, 20)
	a.OK(c, items)
}

func (a *API) ListBranchPoints(c *gin.Context) {
	epID, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	list, err := a.Store.ListBranchPoints(epID)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	out := make([]gin.H, len(list))
	for i, b := range list {
		var opts []string
		_ = json.Unmarshal([]byte(b.OptionsJSON), &opts)
		out[i] = gin.H{
			"id": b.ID, "episode_id": b.EpisodeID, "trigger_type": b.TriggerType,
			"time_point_ms": b.TimePointMs, "time_point": b.TimePointMs / 1000,
			"options": opts, "prompt_hint": b.PromptHint,
		}
	}
	a.OK(c, out)
}

func (a *API) GenerateBranch(c *gin.Context) {
	var req struct {
		UserID        string `json:"user_id"`
		EpisodeID     uint   `json:"episode_id" binding:"required"`
		BranchPointID uint   `json:"branch_point_id" binding:"required"`
		Choice        string `json:"choice"`
		Prompt        string `json:"prompt"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	if req.UserID == "" {
		if u, ok := middleware.GetUser(c); ok {
			req.UserID = auth.UserIDString(u.ID)
		} else {
			req.UserID = "guest_" + strconv.FormatInt(time.Now().UnixNano(), 36)
		}
	}
	g, err := a.AIGC.Generate(req.UserID, req.EpisodeID, req.BranchPointID, req.Choice, req.Prompt)
	if err != nil {
		a.Fail(c, errcode.AIGCError, "生成失败")
		return
	}
	a.OK(c, g)
}

func (a *API) ListGenerated(c *gin.Context) {
	epID, _ := store.ParseUintID(c.DefaultQuery("episode_id", "0"))
	list, err := a.Store.ListGenerated(epID, 30)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	a.OK(c, list)
}

func (a *API) GetGenerated(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	g, err := a.Store.GetGenerated(id)
	if err != nil {
		a.Fail(c, errcode.NotFound, "")
		return
	}
	a.OK(c, g)
}

func (a *API) LikeGenerated(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	userID := c.Query("user_id")
	if userID == "" {
		var body struct {
			UserID string `json:"user_id"`
		}
		_ = c.ShouldBindJSON(&body)
		userID = body.UserID
	}
	if userID == "" {
		a.Fail(c, errcode.ParamError, "user_id required")
		return
	}
	has, _ := a.Store.HasLike(id, userID)
	if has {
		a.Fail(c, errcode.ParamError, "已点�?)
		return
	}
	if err := a.Store.AddLike(id, userID); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrGeneratedLike(id, 1)
	g, _ := a.Store.GetGenerated(id)
	a.OK(c, gin.H{"like_count": g.LikeCount})
}

func (a *API) UnlikeGenerated(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	userID := c.Query("user_id")
	if err := a.Store.RemoveLike(id, userID); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrGeneratedLike(id, -1)
	g, _ := a.Store.GetGenerated(id)
	a.OK(c, gin.H{"like_count": g.LikeCount})
}

func (a *API) ListComments(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	list, err := a.Store.ListComments(id)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	a.OK(c, list)
}

func (a *API) AddComment(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Body   string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	cm := &model.Comment{ContentID: id, UserID: req.UserID, Body: req.Body}
	if err := a.Store.AddComment(cm); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrGeneratedComment(id)
	a.OK(c, cm)
}

func (a *API) GetEpisode(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	ep, err := a.Store.GetEpisode(id)
	if err != nil {
		a.Fail(c, errcode.EpisodeNotFound, "")
		return
	}
	a.OK(c, gin.H{
		"id": ep.ID, "video_id": ep.VideoID, "number": ep.Number,
		"duration": ep.Duration, "url": ep.VideoURL, "title": ep.Title,
		"analysis_status": ep.AnalysisStatus, "plot_summary": ep.PlotSummary,
	})
}

func (a *API) GetEpisodeAnalysis(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	ep, err := a.Store.GetEpisode(id)
	if err != nil {
		a.Fail(c, errcode.EpisodeNotFound, "")
		return
	}
	hl, _ := a.Store.ListHighlights(id)
	bp, _ := a.Store.ListBranchPoints(id)
	a.OK(c, gin.H{
		"analysis_status":     ep.AnalysisStatus,
		"plot_summary":        ep.PlotSummary,
		"duration":            ep.Duration,
		"highlights_count":    len(hl),
		"branch_points_count": len(bp),
	})
}

func (a *API) LikeVideo(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	userID := resolveInteractUserID(c, c.Query("user_id"))
	if userID == "" {
		a.Fail(c, errcode.ParamError, "user_id required")
		return
	}
	has, _ := a.Store.HasVideoLike(id, userID)
	if has {
		a.Fail(c, errcode.ParamError, "已点�?)
		return
	}
	if err := a.Store.AddVideoLike(id, userID); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrVideoLike(id, 1)
	redis.Get().Del(c.Request.Context(), "cache:videos:list")
	v, _ := a.Store.GetVideo(id)
	a.OK(c, gin.H{"like_count": v.LikeCount})
}

func (a *API) UnlikeVideo(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	userID := resolveInteractUserID(c, c.Query("user_id"))
	if err := a.Store.RemoveVideoLike(id, userID); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrVideoLike(id, -1)
	redis.Get().Del(c.Request.Context(), "cache:videos:list")
	v, _ := a.Store.GetVideo(id)
	a.OK(c, gin.H{"like_count": v.LikeCount})
}

func (a *API) ListVideoComments(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	list, err := a.Store.ListVideoComments(id)
	if err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	a.OK(c, list)
}

func (a *API) AddVideoComment(c *gin.Context) {
	id, err := store.ParseUintID(c.Param("id"))
	if err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	var req struct {
		UserID string `json:"user_id" binding:"required"`
		Body   string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		a.Fail(c, errcode.ParamError, "")
		return
	}
	uid := resolveInteractUserID(c, req.UserID)
	cm := &model.VideoComment{VideoID: id, UserID: uid, Body: req.Body}
	if err := a.Store.AddVideoComment(cm.VideoID, cm.UserID, cm.Body); err != nil {
		a.Fail(c, errcode.DBError, "")
		return
	}
	_ = a.Store.IncrVideoComment(id)
	redis.Get().Del(c.Request.Context(), "cache:videos:list")
	a.OK(c, cm)
}

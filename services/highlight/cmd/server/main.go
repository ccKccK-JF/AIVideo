package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"
	"go.uber.org/zap"
)

type Highlight struct {
	ID         int    `json:"id"`
	EpisodeID  int    `json:"episode_id"`
	TimePoint  int    `json:"time_point"`
	Type       string `json:"type"`
	Content    string `json:"content"`
	CreateTime int64  `json:"create_time"`
}

var demoHighlights = []Highlight{
	{ID: 1, EpisodeID: 1, TimePoint: 15, Type: "like", Content: "主角被扇耳光，怒目而视"},
	{ID: 2, EpisodeID: 1, TimePoint: 45, Type: "love", Content: "男主出现，英雄救�?},
	{ID: 3, EpisodeID: 1, TimePoint: 75, Type: "surprise", Content: "女主亮出身份，全场震�?},
}

func main() {
	defer utils.MustRecover()
	logger.Init(&logger.Config{
		ServiceName: "highlight",
		Level:       "info",
		Filename:     "logs/highlight.log",
		MaxSize:      100,
		MaxBackups:   10,
		MaxAge:       30,
	})
	log := logger.L()
	defer log.Sync()
	log.Info("highlight service started")

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "highlight"})
	})
	r.GET("/api/v1/episodes/:id/highlights", func(c *gin.Context) {
		log.Info("query highlights")
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": demoHighlights})
	})
	r.POST("/api/v1/highlights", func(c *gin.Context) {
		var req Highlight
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": errcode.ParamError, "msg": errcode.GetMsg(errcode.ParamError)})
			return
		}
		demoHighlights = append(demoHighlights, req)
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success)})
	})
	log.Info("highlight server starting on :8082")
	if err := r.Run(":8082"); err != nil {
		log.Fatal("highlight start failed", zap.Error(err))
	}
}

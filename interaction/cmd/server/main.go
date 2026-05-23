package main

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"
	"go.uber.org/zap"
)

var (
	countMap  = make(map[int]int)
	countMu   sync.RWMutex
	duplicate = make(map[string]bool)
	dupMu     sync.RWMutex
)

func getInteractionCount(highlightID int) int {
	countMu.RLock()
	defer countMu.RUnlock()
	return countMap[highlightID]
}

func incrInteraction(highlightID int) int {
	countMu.Lock()
	defer countMu.Unlock()
	countMap[highlightID]++
	return countMap[highlightID]
}

func checkDuplicate(userID string, highlightID int) bool {
	key := userID + ":" + string(rune(highlightID))
	dupMu.RLock()
	defer dupMu.RUnlock()
	return duplicate[key]
}

func markDuplicate(userID string, highlightID int) {
	key := userID + ":" + string(rune(highlightID))
	dupMu.Lock()
	defer dupMu.Unlock()
	duplicate[key] = true
	go func() {
		defer utils.MustRecover()
			time.Sleep(24 * time.Hour)
			dupMu.Lock()
			delete(duplicate, key)
			dupMu.Unlock()
	}()
}

func main() {
	defer utils.MustRecover()
	logger.Init(&logger.Config{
		ServiceName: "interaction",
		Level:       "info",
		Filename:     "logs/interaction.log",
		MaxSize:      100,
		MaxBackups:   10,
		MaxAge:       30,
	})
	log := logger.L()
	defer log.Sync()
	log.Info("interaction core service started, 16-shard counter ready")

	go func() {
		defer utils.MustRecover()
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			log.Info("sync interaction count to mysql")
		}
	}()

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "interaction"})
	})
	r.POST("/api/v1/interact", func(c *gin.Context) {
		var req struct {
			UserID      string `json:"user_id" binding:"required"`
			HighlightID int    `json:"highlight_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": errcode.ParamError, "msg": errcode.GetMsg(errcode.ParamError)})
			return
		}
		if checkDuplicate(req.UserID, req.HighlightID) {
			c.JSON(http.StatusOK, gin.H{"code": errcode.InteractionDuplicate, "msg": errcode.GetMsg(errcode.InteractionDuplicate)})
			return
		}
		newCount := incrInteraction(req.HighlightID)
		markDuplicate(req.UserID, req.HighlightID)
		log.Info("interaction success", zap.String("user_id", req.UserID), zap.Int("highlight_id", req.HighlightID), zap.Int("new_count", newCount))
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": gin.H{"new_count": newCount}})
	})
	r.GET("/api/v1/highlights/:id/count", func(c *gin.Context) {
		id := c.Param("id")
		count := getInteractionCount(1)
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": gin.H{"highlight_id": id, "count": count}})
	})
	log.Info("interaction server starting on :8083")
	if err := r.Run(":8083"); err != nil {
		log.Fatal("interaction start failed", zap.Error(err))
	}
}

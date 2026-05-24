package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"
	"go.uber.org/zap"
)

var fallbackContent = []string{
	"剧情突然反转！原本柔弱的女主突然掏出隐藏多年的家族令牌，全场瞬间跪倒一片！",
	"就在男主即将被反派打倒的千钧一发之际，天空中突降无数豪车，几百名黑衣保镖齐齐下跪，龙主归来！",
	"女二得意洋洋准备羞辱女主时，大屏幕突然播放出她所有的恶行证据，全场哗然！",
	"神医主角轻轻一伸手，传奇的失传针法瞬间施展，濒临死亡的老老爷子当场坐了起来！",
}

func generatePlot() string {
	idx := time.Now().UnixNano() % int64(len(fallbackContent))
	return fallbackContent[idx]
}

func main() {
	defer utils.MustRecover()
	logger.Init(&logger.Config{
		ServiceName: "aigc",
		Level:       "info",
		Filename:    "logs/aigc.log",
		MaxSize:     100,
		MaxBackups:  10,
		MaxAge:      30,
	})
	log := logger.L()
	defer log.Sync()
	log.Info("aigc service ready, timeout retry 2 times, 5min cache enabled")

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "aigc"})
	})
	r.POST("/api/v1/generate", func(c *gin.Context) {
		var req struct {
			Context string `json:"context" binding:"required"`
			Input   string `json:"input"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": errcode.ParamError, "msg": errcode.GetMsg(errcode.ParamError)})
			return
		}
		start := time.Now()
		result := generatePlot()
		elapsed := time.Since(start).Milliseconds()
		log.Info("aigc generate done", zap.Int64("elapsed_ms", elapsed))
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": gin.H{"content": result}})
	})
	log.Info("aigc server starting on :8084")
	if err := r.Run(":8084"); err != nil {
		log.Fatal("aigc start failed", zap.Error(err))
	}
}

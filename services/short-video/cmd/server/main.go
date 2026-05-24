package main

import (
	"net/http"

	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Video struct {
	ID       int    `json:"id" gorm:"primaryKey"`
	Title    string `json:"title"`
	Cover    string `json:"cover"`
	Desc     string `json:"desc"`
	Episodes int    `json:"episodes"`
}

var demoVideos = []Video{
	{ID: 1, Title: "复仇女神", Cover: "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=Luxury+ins+style+business+woman+revenge+drama+poster&image_size=portrait_16_9", Desc: "一个普通女孩一步步成为商界女王的传奇故事", Episodes: 12},
	{ID: 2, Title: "都市神医", Cover: "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=Modern+luxury+hospital+medical+drama+poster&image_size=portrait_16_9", Desc: "小村医身怀绝世医术闯荡花都", Episodes: 24},
	{ID: 3, Title: "穿越王妃", Cover: "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=Ancient+luxury+palace+princess+drama+poster&image_size=portrait_16_9", Desc: "现代女博士意外穿越成不受宠的王妃", Episodes: 18},
	{ID: 4, Title: "龙王出狱", Cover: "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=Action+movie+poster+hero+returns+luxury+style&image_size=portrait_16_9", Desc: "三年狱灾，龙主归来横扫一切", Episodes: 30},
	{ID: 5, Title: "闪婚甜妻", Cover: "https://coresg-normal.trae.ai/api/ide/v1/text_to_image?prompt=Romantic+wedding+luxury+style+drama+poster&image_size=portrait_16_9", Desc: "和陌生人闪婚后发现老公是亿万总裁", Episodes: 20},
}

func main() {
	defer utils.MustRecover()
	logger.Init(&logger.Config{
		ServiceName: "short-video",
		Level:       "info",
		Filename:    "logs/short-video.log",
		MaxSize:     100,
		MaxBackups:  10,
		MaxAge:      30,
	})
	log := logger.L()
	defer log.Sync()
	log.Info("data预热完成, 加载演示短剧数据", zap.Int("count", len(demoVideos)))

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "short-video"})
	})
	r.GET("/api/v1/videos", func(c *gin.Context) {
		log.Info("query video list")
		// 默认剧情数据已被移除，应通过网关获取真实数据
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": []Video{}})
	})
	r.GET("/api/v1/videos/:id", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": nil})
	})
	r.GET("/api/v1/videos/:videoId/episodes", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": []gin.H{}})
	})
	log.Info("short-video server starting on :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal("short-video start failed", zap.Error(err))
	}
}

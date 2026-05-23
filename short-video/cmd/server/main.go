package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"shortvideo/pkg/errcode"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/utils"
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
	{ID: 1, Title: "复仇女神", Cover: "https://picsum.photos/400/600?random=1", Desc: "一个普通女孩一步步成为商界女王的传奇故事", Episodes: 12},
	{ID: 2, Title: "都市神医", Cover: "https://picsum.photos/400/600?random=2", Desc: "小村医身怀绝世医术闯花都", Episodes: 24},
	{ID: 3, Title: "穿越王妃", Cover: "https://picsum.photos/400/600?random=3", Desc: "现代女博士意外穿越成不受宠的王妃", Episodes: 18},
	{ID: 4, Title: "龙王出狱", Cover: "https://picsum.photos/400/600?random=4", Desc: "三年狱灾，龙主归来横扫一切", Episodes: 30},
	{ID: 5, Title: "闪婚甜妻", Cover: "https://picsum.photos/400/600?random=5", Desc: "和陌生人闪婚后发现老公是亿万总裁", Episodes: 20},
	{ID: 6, Title: "总裁的替身", Cover: "https://picsum.photos/400/600?random=6", Desc: "她代替姐姐嫁给他，却动了真心", Episodes: 15},
	{ID: 7, Title: "修仙归来", Cover: "https://picsum.photos/400/600?random=7", Desc: "仙界大能回归校园开启都市传奇", Episodes: 25},
	{ID: 8, Title: "一胎二宝", Cover: "https://picsum.photos/400/600?random=8", Desc: "六年后她带两萌宝回国，总裁爹地追上门", Episodes: 22},
	{ID: 9, Title: "神秘老爸", Cover: "https://picsum.photos/400/600?random=9", Desc: "宝宝被拐五年，强势老爸救回女儿宠上天", Episodes: 16},
	{ID: 10, Title: "一念永恒", Cover: "https://picsum.photos/400/600?random=10", Desc: "山村少年踏上修仙路，一念可通神", Episodes: 40},
}

func main() {
	defer utils.MustRecover()
	logger.Init(&logger.Config{
		ServiceName: "short-video",
		Level:       "info",
		Filename:     "logs/short-video.log",
		MaxSize:      100,
		MaxBackups:   10,
		MaxAge:       30,
	})
	log := logger.L()
	defer log.Sync()
	log.Info("data预热完成, 加载10部短剧演示数据", zap.Int("count", len(demoVideos)))

	r := gin.New()
	r.Use(gin.Recovery())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "short-video"})
	})
	r.GET("/api/v1/videos", func(c *gin.Context) {
		log.Info("query video list")
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": demoVideos})
	})
	r.GET("/api/v1/videos/:id", func(c *gin.Context) {
		var v Video
		id := c.Param("id")
		for _, video := range demoVideos {
			if string(rune(video.ID)) == id || id == string(rune(video.ID)) {
				v = video
				break
			}
		}
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": v})
	})
	r.GET("/api/v1/videos/:videoId/episodes", func(c *gin.Context) {
		var eps []gin.H
		for i := 1; i <= 12; i++ {
			eps = append(eps, gin.H{"id": i, "video_id": 1, "number": i, "duration": 120, "url": "https://example.com/video/1.mp4"})
		}
		c.JSON(http.StatusOK, gin.H{"code": errcode.Success, "msg": errcode.GetMsg(errcode.Success), "data": eps})
	})
	log.Info("short-video server starting on :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal("short-video start failed", zap.Error(err))
	}
}

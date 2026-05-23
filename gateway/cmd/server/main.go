package main

import (
	"os"

	"github.com/gin-gonic/gin"
	"shortvideo/gateway/internal/handler"
	"shortvideo/gateway/internal/middleware"
	"shortvideo/gateway/internal/service"
	"shortvideo/gateway/internal/store"
	"shortvideo/pkg/logger"
	"shortvideo/pkg/redis"
	"shortvideo/pkg/utils"
	"go.uber.org/zap"
)

func main() {
	defer utils.MustRecover()
	os.MkdirAll("./uploads", 0755)
	os.MkdirAll("./logs", 0755)

	logger.Init(&logger.Config{
		ServiceName: "gateway",
		Level:       "info",
		Filename:    "logs/gateway.log",
		MaxSize:     100,
		MaxBackups:  10,
		MaxAge:      30,
	})
	log := logger.L()
	defer log.Sync()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379"
	}
	if err := redis.Init(&redis.Config{Addrs: []string{redisAddr}}); err != nil {
		log.Fatal("redis init failed", zap.Error(err))
	}
	defer redis.Close()

	st, err := store.NewFromEnv()
	if err != nil {
		log.Fatal("store init failed", zap.Error(err))
	}

	hub := handler.NewHub()
	api := &handler.API{
		Store:       st,
		Interaction: service.NewInteractionService(),
		AIGC:        service.NewAIGCService(st),
		Analyzer:    service.NewVideoAnalyzer(st),
		Hub:         hub,
		Log:         log,
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.GlobalRateLimit())
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "gateway"})
	})
	r.GET("/ws", handler.WsHandler(hub))
	r.Static("/uploads", "./uploads")

	v1 := r.Group("/api/v1")
	{
		v1.POST("/auth/register", api.Register)
		v1.POST("/auth/login", api.Login)
		v1.GET("/auth/me", middleware.AuthRequired(), api.Me)

		v1.GET("/videos", api.ListVideos)
		v1.GET("/videos/mine", middleware.AuthRequired(), api.ListMyVideos)
		v1.GET("/videos/:id", api.GetVideo)
		v1.POST("/videos/upload", middleware.AuthRequired(), api.UploadVideoAuth)
		v1.DELETE("/videos/:id", middleware.AuthRequired(), api.DeleteVideo)
		v1.POST("/videos/:id/like", api.LikeVideo)
		v1.DELETE("/videos/:id/like", api.UnlikeVideo)
		v1.GET("/videos/:id/comments", api.ListVideoComments)
		v1.POST("/videos/:id/comments", api.AddVideoComment)

		v1.GET("/episodes/:id", api.GetEpisode)
		v1.GET("/episodes/:id/analysis", api.GetEpisodeAnalysis)
		v1.GET("/episodes/:id/highlights", api.ListHighlights)
		v1.GET("/episodes/:id/branch-points", api.ListBranchPoints)
		v1.GET("/episodes/:id/recent-interactions", api.EpisodeRecent)

		v1.GET("/highlights/:id/stats", api.HighlightStats)
		v1.POST("/interact", middleware.IPRateLimit(), api.Interact)

		v1.POST("/branches/generate", api.GenerateBranch)
		v1.GET("/generated", api.ListGenerated)
		v1.GET("/generated/:id", api.GetGenerated)
		v1.POST("/generated/:id/like", api.LikeGenerated)
		v1.DELETE("/generated/:id/like", api.UnlikeGenerated)
		v1.GET("/generated/:id/comments", api.ListComments)
		v1.POST("/generated/:id/comments", api.AddComment)
	}

	log.Info("gateway server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("gateway start failed", zap.Error(err))
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Token")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	}
}

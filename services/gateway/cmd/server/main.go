package main

import (
	"os"

	"shortvideo/pkg/logger"
	"shortvideo/pkg/oss"
	"shortvideo/pkg/redis"
	"shortvideo/pkg/utils"
	"shortvideo/services/gateway/internal/handler"
	"shortvideo/services/gateway/internal/middleware"
	"shortvideo/services/gateway/internal/service"
	"shortvideo/services/gateway/internal/store"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// 1. 基础环境初始化
	defer utils.MustRecover()      // 全局异常恢复，防止主进程意外退出
	os.MkdirAll("./uploads", 0755) // 创建视频上传存储目录
	os.MkdirAll("./logs", 0755)    // 创建日志存储目录

	// 2. 初始化日志组件 (Zap)
	logger.Init(&logger.Config{
		ServiceName: "gateway",
		Level:       "info",
		Filename:    "logs/gateway.log",
		MaxSize:     100, // 每个日志文件最大 100MB
		MaxBackups:  10,  // 最多保留 10 个备份
		MaxAge:      30,  // 最多保留 30 天
	})
	log := logger.L()
	defer log.Sync()

	// 3. 初始化 Redis 连接（用于缓存视频列表和互动计数）
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "redis:6379"
	}
	if err := redis.Init(&redis.Config{Addrs: []string{redisAddr}}); err != nil {
		log.Fatal("redis init failed", zap.Error(err))
	}
	defer redis.Close()

	// 3.1 初始化 OSS 客户端
	if err := oss.Init(); err != nil {
		log.Warn("oss init failed (local fallback enabled)", zap.Error(err))
	}

	// 4. 初始化数据库存储层 (GORM + MySQL)
	st, err := store.NewFromEnv()
	if err != nil {
		log.Fatal("store init failed", zap.Error(err))
	}

	// 5. 初始化业务服务组件
	hub := handler.NewHub()                   // WebSocket 消息枢纽
	aigcSvc := service.NewAIGCService(st)     // AIGC 视频生成服务
	api := &handler.API{                      // API 处理器集合
		Store:       st,
		Interaction: service.NewInteractionService(), // 互动统计服务
		AIGC:        aigcSvc,
		Analyzer:    service.NewVideoAnalyzer(st, aigcSvc), // 视频 AI 分析器
		Hub:         hub,
		Log:         log,
	}

	// 6. 配置 Gin 路由
	r := gin.New()
	r.Use(gin.Logger())                   // 打印请求日志
	r.Use(gin.Recovery())                 // 捕获 Panic
	r.Use(middleware.GlobalRateLimit())   // 全局限流保护
	r.Use(corsMiddleware())               // 跨域处理

	// 基础路由
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "gateway"})
	})
	r.GET("/ws", handler.WsHandler(hub)) // WebSocket 入口
	r.Static("/uploads", "./uploads")    // 静态文件服务：视频播放地址

	// 核心业务 API 路由组
	v1 := r.Group("/api/v1")
	{
		// 用户与认证
		v1.POST("/auth/register", api.Register)
		v1.POST("/auth/login", api.Login)
		v1.GET("/auth/me", middleware.AuthRequired(), api.Me)

		// 视频广场与管理
		v1.GET("/videos", api.ListVideos)                                   // 视频列表（带 Redis 缓存）
		v1.GET("/videos/mine", middleware.AuthRequired(), api.ListMyVideos) // 我的作品
		v1.GET("/videos/:id", api.GetVideo)
		v1.PUT("/videos/:id", middleware.AuthRequired(), api.UpdateVideoAuth)     // 更新视频信息
		v1.POST("/videos/upload", middleware.AuthRequired(), api.UploadVideoAuth) // 视频上传接口
		v1.DELETE("/videos/:id", middleware.AuthRequired(), api.DeleteVideo)

		// 视频互动：点赞与评论
		v1.POST("/videos/:id/like", middleware.AuthRequired(), api.LikeVideo)
		v1.DELETE("/videos/:id/like", middleware.AuthRequired(), api.UnlikeVideo)
		v1.GET("/videos/:id/comments", api.ListVideoComments)
		v1.POST("/videos/:id/comments", middleware.AuthRequired(), api.AddVideoComment)

		// 剧集详情与 AI 分析数据
		v1.GET("/episodes/:id", api.GetEpisode)
		v1.GET("/episodes/:id/analysis", api.GetEpisodeAnalysis)
		v1.GET("/episodes/:id/highlights", api.ListHighlights)      // 获取高光互动点
		v1.GET("/episodes/:id/branch-points", api.ListBranchPoints) // 获取剧情分支点
		v1.GET("/episodes/:id/recent-interactions", api.EpisodeRecent)
		v1.GET("/episodes/:id/danmakus", api.ListDanmakus)          // 分段拉取弹幕
		v1.POST("/episodes/:id/danmakus", api.AddDanmaku)           // 发送弹幕

		// 实时互动接口
		v1.GET("/highlights/:id/stats", api.HighlightStats)
		v1.POST("/interact", middleware.IPRateLimit(), api.Interact) // 点击互动按钮触发特效

		// AIGC 二创剧情相关
		v1.POST("/branches/generate", api.GenerateBranch) // 用户选择分支后实时生成视频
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

// corsMiddleware 处理跨域请求，支持自定义 Authorization 等 Header
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Token")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	}
}

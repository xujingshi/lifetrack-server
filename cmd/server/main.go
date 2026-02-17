package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/xujingshi/lifetrack-server/internal/config"
	"github.com/xujingshi/lifetrack-server/internal/handler"
	"github.com/xujingshi/lifetrack-server/internal/middleware"
	"github.com/xujingshi/lifetrack-server/internal/model"
	"github.com/xujingshi/lifetrack-server/internal/repository"
	"github.com/xujingshi/lifetrack-server/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 连接数据库
	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 自动迁移
	if err := autoMigrate(db); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	planRepo := repository.NewPlanRepository(db)
	checkinRepo := repository.NewCheckinRepository(db)
	diaryRepo := repository.NewDiaryRepository(db)
	quicknoteRepo := repository.NewQuickNoteRepository(db)

	// 初始化服务
	authService := service.NewAuthService(userRepo, cfg)
	planService := service.NewPlanService(planRepo)
	checkinService := service.NewCheckinService(checkinRepo)
	diaryService := service.NewDiaryService(diaryRepo, cfg)
	quicknoteService := service.NewQuickNoteService(quicknoteRepo)
	defer diaryService.Close()

	// 初始化处理器
	authHandler := handler.NewAuthHandler(authService)
	planHandler := handler.NewPlanHandler(planService)
	checkinHandler := handler.NewCheckinHandler(checkinService)
	diaryHandler := handler.NewDiaryHandler(diaryService)
	quicknoteHandler := handler.NewQuickNoteHandler(quicknoteService)

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())

	// 静态文件服务（图片）
	r.Static("/uploads", cfg.Upload.Path)

	// API 路由
	setupRoutes(r, cfg, authHandler, planHandler, checkinHandler, diaryHandler, quicknoteHandler)

	// 启动服务器
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("服务器启动在 http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// initDatabase 初始化数据库连接
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	// 使用 SQLite，数据库文件保存在当前目录
	db, err := gorm.Open(sqlite.Open("lifetrack.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

// autoMigrate 自动迁移数据库
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Plan{},
		&model.Task{},
		&model.CheckinItem{},
		&model.CheckinRecord{},
		&model.Diary{},
		&model.DiaryImage{},
		&model.QuickNote{},
	)
}

// setupRoutes 设置路由
func setupRoutes(
	r *gin.Engine,
	cfg *config.Config,
	authHandler *handler.AuthHandler,
	planHandler *handler.PlanHandler,
	checkinHandler *handler.CheckinHandler,
	diaryHandler *handler.DiaryHandler,
	quicknoteHandler *handler.QuickNoteHandler,
) {
	api := r.Group("/api/v1")

	// 认证路由（无需登录）
	auth := api.Group("/auth")
	{
		auth.POST("/login", authHandler.Login) // 手机号登录，无账号自动创建
	}

	// 需要认证的路由
	authenticated := api.Group("")
	authenticated.Use(middleware.JWTAuth(cfg.JWT.Secret))
	{
		// 刷新 token
		authenticated.POST("/auth/refresh", authHandler.Refresh)

		// 用户资料
		user := authenticated.Group("/user")
		{
			user.PUT("/profile", authHandler.UpdateProfile)
			user.POST("/avatar", authHandler.UploadAvatar)
		}

		// 规划
		plans := authenticated.Group("/plans")
		{
			plans.GET("", planHandler.ListPlans)
			plans.POST("", planHandler.CreatePlan)
			plans.GET("/:id", planHandler.GetPlan)
			plans.PUT("/:id", planHandler.UpdatePlan)
			plans.DELETE("/:id", planHandler.DeletePlan)
		}

		// 任务
		tasks := authenticated.Group("/tasks")
		{
			tasks.GET("", planHandler.ListTasks)
			tasks.POST("", planHandler.CreateTask)
			tasks.GET("/:id", planHandler.GetTask)
			tasks.PUT("/:id", planHandler.UpdateTask)
			tasks.PATCH("/:id/status", planHandler.UpdateTaskStatus)
			tasks.DELETE("/:id", planHandler.DeleteTask)
		}

		// 打卡
		checkin := authenticated.Group("/checkin")
		{
			// 打卡项
			checkin.GET("/items", checkinHandler.ListItems)
			checkin.POST("/items", checkinHandler.CreateItem)
			checkin.PUT("/items/:id", checkinHandler.UpdateItem)
			checkin.DELETE("/items/:id", checkinHandler.DeleteItem)
			checkin.GET("/items/:id/calendar", checkinHandler.GetCalendar)
			checkin.GET("/items/:id/statistics", checkinHandler.GetDetailedStatistics)

			// 打卡记录
			checkin.GET("/records", checkinHandler.ListRecords)
			checkin.POST("/records", checkinHandler.CreateRecord)
			checkin.DELETE("/records/:id", checkinHandler.DeleteRecord)

			// 图片上传
			checkin.POST("/upload", checkinHandler.UploadImage)

			// 统计
			checkin.GET("/statistics", checkinHandler.GetStatistics)
			checkin.GET("/statistics/overall", checkinHandler.GetOverallStatistics)
		}

		// 日记
		diaries := authenticated.Group("/diaries")
		{
			diaries.GET("", diaryHandler.List)
			diaries.POST("", diaryHandler.Create)
			diaries.GET("/search", diaryHandler.Search)
			diaries.GET("/:id", diaryHandler.GetByID)
			diaries.PUT("/:id", diaryHandler.Update)
			diaries.DELETE("/:id", diaryHandler.Delete)
			diaries.POST("/:id/images", diaryHandler.UploadImage)
			diaries.DELETE("/:id/images/:imageId", diaryHandler.DeleteImage)
		}

		// 快速笔记（咻）
		quicknotes := authenticated.Group("/quicknotes")
		{
			quicknotes.GET("", quicknoteHandler.List)
			quicknotes.POST("", quicknoteHandler.Create)
			quicknotes.PUT("/:id", quicknoteHandler.Update)
			quicknotes.DELETE("/:id", quicknoteHandler.Delete)
		}
	}
}

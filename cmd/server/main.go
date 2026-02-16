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

	// 初始化服务
	authService := service.NewAuthService(userRepo, cfg)
	planService := service.NewPlanService(planRepo)
	checkinService := service.NewCheckinService(checkinRepo)
	diaryService := service.NewDiaryService(diaryRepo, cfg)
	defer diaryService.Close()

	// 初始化处理器
	authHandler := handler.NewAuthHandler(authService)
	planHandler := handler.NewPlanHandler(planService)
	checkinHandler := handler.NewCheckinHandler(checkinService)
	diaryHandler := handler.NewDiaryHandler(diaryService)

	// 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())

	// 静态文件服务（图片）
	r.Static("/uploads", cfg.Upload.Path)

	// API 路由
	setupRoutes(r, cfg, authHandler, planHandler, checkinHandler, diaryHandler)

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
		&model.CheckinItem{},
		&model.CheckinRecord{},
		&model.Diary{},
		&model.DiaryImage{},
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
) {
	api := r.Group("/api/v1")

	// 认证路由（无需登录）
	auth := api.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// 需要认证的路由
	authenticated := api.Group("")
	authenticated.Use(middleware.JWTAuth(cfg.JWT.Secret))
	{
		// 刷新 token
		authenticated.POST("/auth/refresh", authHandler.Refresh)

		// 规划
		plans := authenticated.Group("/plans")
		{
			plans.GET("", planHandler.List)
			plans.POST("", planHandler.Create)
			plans.PUT("/:id", planHandler.Update)
			plans.DELETE("/:id", planHandler.Delete)
			plans.PATCH("/:id/status", planHandler.UpdateStatus)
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

			// 打卡记录
			checkin.GET("/records", checkinHandler.ListRecords)
			checkin.POST("/records", checkinHandler.CreateRecord)
			checkin.DELETE("/records/:id", checkinHandler.DeleteRecord)

			// 统计
			checkin.GET("/statistics", checkinHandler.GetStatistics)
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
	}
}

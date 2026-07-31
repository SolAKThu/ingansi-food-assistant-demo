package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"shanghai-food-agent/backend/internal/config"
	"shanghai-food-agent/backend/internal/handler"
	"shanghai-food-agent/backend/internal/middleware"
	"shanghai-food-agent/backend/internal/repository"
	"shanghai-food-agent/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := gorm.Open(mysql.Open(cfg.DatabaseDSN), &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
	if err != nil {
		log.Fatalf("数据库连接失败：%v", err)
	}
	repo := repository.New(db)
	if err := repo.Migrate(); err != nil {
		log.Fatalf("数据库迁移失败：%v", err)
	}
	auth := service.NewAuthService(repo, cfg.JWTSecret)
	if err := auth.EnsureAdmin(context.Background(), cfg.AdminUsername, cfg.AdminPassword); err != nil {
		log.Fatalf("初始化管理员失败：%v", err)
	}
	admin, err := repo.FindAdmin(context.Background(), cfg.AdminUsername)
	if err != nil {
		log.Fatalf("读取管理员失败：%v", err)
	}
	imports := service.NewImportService(repo)
	if cfg.SeedDemoData {
		if err := imports.SeedDemo(context.Background(), cfg.DemoDataDir, admin.ID); err != nil {
			log.Fatalf("初始化演示数据失败：%v", err)
		}
	}
	restaurants := service.NewRestaurantService(repo)
	chat := service.NewChatService(restaurants, cfg.DeepSeekKey, cfg.DeepSeekModel, cfg.DeepSeekBaseURL, cfg.DeepSeekThinkingMode, cfg.DeepSeekReasoningEffort, cfg.DeepSeekTimeout)
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger(), middleware.RequestID(), middleware.CORS(cfg.CORSOrigins))
	handler.New(chat, restaurants, auth, imports).Register(router, cfg.JWTSecret)
	server := &http.Server{Addr: ":" + cfg.Port, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		log.Printf("API 正在监听 %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP 服务失败：%v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("服务停止异常：%v", err)
	}
}

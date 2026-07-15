package main

import (
	"log"

	"queuesystem/backend/internal/config"
	"queuesystem/backend/internal/db"
	"queuesystem/backend/internal/handler"
	"queuesystem/backend/internal/job"
	"queuesystem/backend/internal/service"
	"queuesystem/backend/internal/wx"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	if err := db.EnsureUploadDir(cfg.UploadDir); err != nil {
		log.Fatal(err)
	}
	gdb, err := db.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if cfg.MigrateOnStart {
		if err := db.AutoMigrate(gdb); err != nil {
			log.Fatal(err)
		}
		if err := db.SeedDefaults(gdb); err != nil {
			log.Fatal(err)
		}
	}

	configSvc := service.NewConfigService(gdb)
	payment := wx.NewPaymentProvider(cfg)
	walletSvc := service.NewWalletService(gdb, payment, cfg.DevMode)
	authSvc := service.NewAuthService(gdb, cfg, configSvc)
	orderSvc := service.NewOrderService(gdb, configSvc, walletSvc)
	statsSvc := service.NewStatsService(gdb)
	uploadSvc := service.NewUploadService(cfg.UploadDir)
	storageSvc := service.NewStorageService(configSvc, cfg.UploadDir)
	hub := handler.NewHub()

	h := handler.NewHandlers(cfg, authSvc, walletSvc, orderSvc, configSvc, statsSvc, uploadSvc, storageSvc, hub)
	orderSvc.SetOnChange(func() { h.BroadcastQueue() })

	scheduler := job.NewScheduler(orderSvc, configSvc, storageSvc)
	scheduler.Start()

	if !cfg.DevMode {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Use(corsMiddleware())
	h.Register(r)

	addr := ":" + cfg.Port
	log.Printf("server listening on %s (dev_mode=%v)", addr, cfg.DevMode)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

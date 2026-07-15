package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	MySQLDSN     string
	JWTSecret    string
	UploadDir    string
	WxAppID      string
	WxAppSecret  string
	WxMchID      string
	WxPayKey     string
	WxNotifyURL  string
	DevMode      bool
	MigrateOnStart bool
}

func Load() *Config {
	dev := os.Getenv("DEV_MODE") == "true"
	migrate := os.Getenv("MIGRATE_ON_START") != "false"
	return &Config{
		Port:           getEnv("PORT", "8080"),
		MySQLDSN:       getEnv("MYSQL_DSN", "root:root@tcp(localhost:3306)/queuesystem?charset=utf8mb4&parseTime=True&loc=Local"),
		JWTSecret:      getEnv("JWT_SECRET", "queuesystem-dev-secret-change-me"),
		UploadDir:      getEnv("UPLOAD_DIR", "./uploads"),
		WxAppID:        os.Getenv("WX_APP_ID"),
		WxAppSecret:    os.Getenv("WX_APP_SECRET"),
		WxMchID:        os.Getenv("WX_MCH_ID"),
		WxPayKey:       os.Getenv("WX_PAY_KEY"),
		WxNotifyURL:    os.Getenv("WX_NOTIFY_URL"),
		DevMode:        dev,
		MigrateOnStart: migrate,
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (c *Config) PortInt() int {
	p, _ := strconv.Atoi(c.Port)
	if p == 0 {
		return 8080
	}
	return p
}

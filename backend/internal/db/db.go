package db

import (
	"log"
	"os"
	"time"

	"queuesystem/backend/internal/config"
	"queuesystem/backend/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{}
	if cfg.DevMode {
		gormCfg.Logger = logger.Default.LogMode(logger.Info)
	}
	db, err := gorm.Open(mysql.Open(cfg.MySQLDSN), gormCfg)
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Wallet{},
		&model.WalletLedger{},
		&model.Vehicle{},
		&model.Order{},
		&model.OrderWorker{},
		&model.SystemConfig{},
		&model.AdminUser{},
		&model.RechargeOrder{},
	)
}

func SeedDefaults(db *gorm.DB) error {
	defaults := map[string]string{
		model.ConfigBrickQtyMultiple:       "1000",
		model.ConfigBrickUnitPrice:         "50",
		model.ConfigDepositFactor:          "10",
		model.ConfigNoshowDeductPerMinute:  "5",
		model.ConfigNoshowCancelAfterX:     "3",
		model.ConfigWorkersPerOrder:        "2",
		model.ConfigDefaultTravelMinutes:   "15",
		model.ConfigRequireBrickPayment:    "false",
		model.ConfigScreenPasscode:         "888888",
		model.ConfigGraceMinutes:           "30",
		model.ConfigAvgLoadingMinutes:      "45",
		model.ConfigNoshowCheckIntervalSec: "60",
		model.ConfigRestPeriods:            "[]",
		model.ConfigSecsPer100Bricks:       "100",
	}
	for k, v := range defaults {
		var cnt int64
		db.Model(&model.SystemConfig{}).Where("`key` = ?", k).Count(&cnt)
		if cnt == 0 {
			if err := db.Create(&model.SystemConfig{Key: k, Value: v, Remark: "default"}).Error; err != nil {
				return err
			}
		}
	}
	var adminCnt int64
	db.Model(&model.AdminUser{}).Count(&adminCnt)
	if adminCnt == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err := db.Create(&model.AdminUser{
			Username:     "admin",
			PasswordHash: string(hash),
			Name:         "系统管理员",
			Role:         model.AdminRoleSuper,
		}).Error; err != nil {
			return err
		}
		log.Println("seed: default admin user admin / admin123")
	}
	// 保底：内置 admin 账号始终为超级管理员
	db.Model(&model.AdminUser{}).Where("username = ?", "admin").Update("role", model.AdminRoleSuper)
	return nil
}

func EnsureUploadDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}

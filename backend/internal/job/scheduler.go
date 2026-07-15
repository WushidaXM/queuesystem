package job

import (
	"log"
	"time"

	"queuesystem/backend/internal/model"
	"queuesystem/backend/internal/service"
)

type Scheduler struct {
	orderSvc   *service.OrderService
	configSvc  *service.ConfigService
	storageSvc *service.StorageService
	stop       chan struct{}
}

func NewScheduler(orderSvc *service.OrderService, configSvc *service.ConfigService, storageSvc *service.StorageService) *Scheduler {
	return &Scheduler{orderSvc: orderSvc, configSvc: configSvc, storageSvc: storageSvc, stop: make(chan struct{})}
}

func (s *Scheduler) Start() {
	go s.loop()
}

func (s *Scheduler) Stop() {
	close(s.stop)
}

func (s *Scheduler) loop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	// 启动时先按历史数据刷新一次 100 片砖装车耗时，之后每天更新一次
	s.orderSvc.UpdateSecsPer100FromHistory()
	// 启动时先做一次存储检查，之后每天早晨 6 点检查一次
	s.storageSvc.Check()
	lastStorageCheckDay := time.Now().Format("2006-01-02")
	daily := time.NewTicker(24 * time.Hour)
	defer daily.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-daily.C:
			s.orderSvc.UpdateSecsPer100FromHistory()
		case <-ticker.C:
			// 每天 06:00 后的第一次 tick 执行存储检查
			now := time.Now()
			today := now.Format("2006-01-02")
			if now.Hour() >= 6 && lastStorageCheckDay != today {
				s.storageSvc.Check()
				lastStorageCheckDay = today
			}
			interval := s.configSvc.GetInt(model.ConfigNoshowCheckIntervalSec, 60)
			if interval < 30 {
				interval = 30
			}
			if err := s.orderSvc.ProcessNoshow(); err != nil {
				log.Printf("noshow job error: %v", err)
			}
			if err := s.orderSvc.RefreshAllETA(); err != nil {
				log.Printf("eta job error: %v", err)
			}
		}
	}
}

package job

import (
	"log"
	"time"

	"queuesystem/backend/internal/model"
	"queuesystem/backend/internal/service"
)

type Scheduler struct {
	orderSvc  *service.OrderService
	configSvc *service.ConfigService
	stop      chan struct{}
}

func NewScheduler(orderSvc *service.OrderService, configSvc *service.ConfigService) *Scheduler {
	return &Scheduler{orderSvc: orderSvc, configSvc: configSvc, stop: make(chan struct{})}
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
	for {
		select {
		case <-s.stop:
			return
		case <-ticker.C:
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

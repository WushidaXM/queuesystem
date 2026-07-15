package service

import (
	"time"

	"queuesystem/backend/internal/model"

	"gorm.io/gorm"
)

type StatsService struct {
	db *gorm.DB
}

func NewStatsService(db *gorm.DB) *StatsService {
	return &StatsService{db: db}
}

type DashboardStats struct {
	TotalOrders     int64   `json:"total_orders"`
	QueuedCount     int64   `json:"queued_count"`
	LoadingCount    int64   `json:"loading_count"`
	CompletedToday  int64   `json:"completed_today"`
	NoshowCount     int64   `json:"noshow_count"`
	TotalRevenue    int64   `json:"total_revenue"`
	TotalNoshowDeduct int64 `json:"total_noshow_deduct"`
}

func (s *StatsService) Dashboard() (*DashboardStats, error) {
	st := &DashboardStats{}
	s.db.Model(&model.Order{}).Count(&st.TotalOrders)
	s.db.Model(&model.Order{}).Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).Count(&st.QueuedCount)
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderLoading).Count(&st.LoadingCount)
	today := time.Now().Format("2006-01-02")
	s.db.Model(&model.Order{}).Where("status = ? AND DATE(completed_at) = ?", model.OrderCompleted, today).Count(&st.CompletedToday)
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderNoshow).Count(&st.NoshowCount)
	s.db.Model(&model.WalletLedger{}).Where("type = ?", model.LedgerOrderPayment).Select("COALESCE(SUM(-amount),0)").Scan(&st.TotalRevenue)
	s.db.Model(&model.WalletLedger{}).Where("type = ?", model.LedgerNoshowDeduct).Select("COALESCE(SUM(-amount),0)").Scan(&st.TotalNoshowDeduct)
	return st, nil
}

type DailyStat struct {
	Date      string `json:"date"`
	Orders    int64  `json:"orders"`
	Completed int64  `json:"completed"`
	Noshow    int64  `json:"noshow"`
	Revenue   int64  `json:"revenue"`
}

func (s *StatsService) DailyStats(days int) ([]DailyStat, error) {
	if days <= 0 {
		days = 7
	}
	var result []DailyStat
	for i := days - 1; i >= 0; i-- {
		d := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		var orders, completed, noshow int64
		s.db.Model(&model.Order{}).Where("DATE(created_at) = ?", d).Count(&orders)
		s.db.Model(&model.Order{}).Where("status = ? AND DATE(completed_at) = ?", model.OrderCompleted, d).Count(&completed)
		s.db.Model(&model.Order{}).Where("status = ? AND DATE(updated_at) = ?", model.OrderNoshow, d).Count(&noshow)
		var revenue int64
		s.db.Model(&model.WalletLedger{}).Where("type = ? AND DATE(created_at) = ?", model.LedgerOrderPayment, d).
			Select("COALESCE(SUM(-amount),0)").Scan(&revenue)
		result = append(result, DailyStat{Date: d, Orders: orders, Completed: completed, Noshow: noshow, Revenue: revenue})
	}
	return result, nil
}

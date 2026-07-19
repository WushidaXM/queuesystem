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
	TotalOrders       int64 `json:"total_orders"`
	QueuedCount       int64 `json:"queued_count"`
	ArrivedCount      int64 `json:"arrived_count"`
	LoadingCount      int64 `json:"loading_count"`
	CompletedToday    int64 `json:"completed_today"`
	NoshowCount       int64 `json:"noshow_count"`
	TotalRevenue      int64 `json:"total_revenue"`
	TotalNoshowDeduct int64 `json:"total_noshow_deduct"`
}

func (s *StatsService) Dashboard() (*DashboardStats, error) {
	st := &DashboardStats{}
	s.db.Model(&model.Order{}).Count(&st.TotalOrders)
	s.db.Model(&model.Order{}).Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).Count(&st.QueuedCount)
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderArrived).Count(&st.ArrivedCount)
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderLoading).Count(&st.LoadingCount)
	today := time.Now().Format("2006-01-02")
	s.db.Model(&model.Order{}).Where("status = ? AND DATE(completed_at) = ?", model.OrderCompleted, today).Count(&st.CompletedToday)
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderNoshow).Count(&st.NoshowCount)
	// 营收只统计砖款（已完成订单的砖款金额），与保证金无关
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderCompleted).
		Select("COALESCE(SUM(brick_amount),0)").Scan(&st.TotalRevenue)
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

type RangeStats struct {
	List  []DailyStat `json:"list"`
	Total DailyStat   `json:"total"`
}

// StatsRange 统计 [start, end] 闭区间内每日数据并给出总计；营收=已完成订单的砖款
func (s *StatsService) StatsRange(start, end time.Time) (*RangeStats, error) {
	if end.Before(start) {
		start, end = end, start
	}
	// 上限保护：最多 400 天
	if end.Sub(start) > 400*24*time.Hour {
		end = start.Add(400 * 24 * time.Hour)
	}
	res := &RangeStats{Total: DailyStat{Date: "总计"}}
	var days []DailyStat
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		ds := d.Format("2006-01-02")
		var st DailyStat
		st.Date = ds
		s.db.Model(&model.Order{}).Where("DATE(created_at) = ?", ds).Count(&st.Orders)
		s.db.Model(&model.Order{}).Where("status = ? AND DATE(completed_at) = ?", model.OrderCompleted, ds).Count(&st.Completed)
		s.db.Model(&model.Order{}).Where("status = ? AND DATE(updated_at) = ?", model.OrderNoshow, ds).Count(&st.Noshow)
		s.db.Model(&model.Order{}).Where("status = ? AND DATE(completed_at) = ?", model.OrderCompleted, ds).
			Select("COALESCE(SUM(brick_amount),0)").Scan(&st.Revenue)
		days = append(days, st)
		res.Total.Orders += st.Orders
		res.Total.Completed += st.Completed
		res.Total.Noshow += st.Noshow
		res.Total.Revenue += st.Revenue
	}
	// 按时间由近到远返回
	for i := len(days) - 1; i >= 0; i-- {
		res.List = append(res.List, days[i])
	}
	return res, nil
}

func (s *StatsService) DailyStats(days int) (*RangeStats, error) {
	if days <= 0 {
		days = 7
	}
	end := time.Now()
	start := end.AddDate(0, 0, -(days - 1))
	return s.StatsRange(start, end)
}

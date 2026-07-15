package service

import (
	"fmt"
	"strconv"
	"time"

	"queuesystem/backend/internal/model"
)

// StorageService 服务器存储监控：每天 06:00 检查一次磁盘/内存占用，
// 按占用等级节流提醒：≥90% 每周一次，≥95% 每 3 天一次，≥98% 每天一次。
type StorageService struct {
	config   *ConfigService
	diskPath string
}

func NewStorageService(config *ConfigService, diskPath string) *StorageService {
	if diskPath == "" {
		diskPath = "/"
	}
	return &StorageService{config: config, diskPath: diskPath}
}

// Check 采集当前磁盘与内存占用并保存
func (s *StorageService) Check() {
	disk := diskUsagePercent(s.diskPath)
	mem := memUsagePercent()
	if disk >= 0 {
		_ = s.config.Set(model.ConfigStorageUsagePercent, fmt.Sprintf("%.1f", disk))
	}
	if mem >= 0 {
		_ = s.config.Set(model.ConfigMemoryUsagePercent, fmt.Sprintf("%.1f", mem))
	}
	_ = s.config.Set(model.ConfigStorageCheckedAt, time.Now().Format(time.RFC3339))
}

type StorageStatus struct {
	StorageUsagePercent float64   `json:"storage_usage_percent"`
	MemoryUsagePercent  float64   `json:"memory_usage_percent"`
	Healthy             bool      `json:"healthy"`
	CheckedAt           string    `json:"checked_at"`
	NeedAlert           bool      `json:"need_alert"`
	AlertLevel          string    `json:"alert_level"` // "", "90", "95", "98"
	LastAlertAt         time.Time `json:"last_alert_at"`
}

// alertInterval 按占用等级返回提醒间隔；不足 90% 返回 0 表示无需提醒
func alertInterval(usage float64) (time.Duration, string) {
	switch {
	case usage >= 98:
		return 24 * time.Hour, "98"
	case usage >= 95:
		return 72 * time.Hour, "95"
	case usage >= 90:
		return 7 * 24 * time.Hour, "90"
	default:
		return 0, ""
	}
}

// Status 返回当前监控状态与是否需要在 Web 页面提醒
func (s *StorageService) Status() StorageStatus {
	st := StorageStatus{}
	if v, err := s.config.Get(model.ConfigStorageUsagePercent); err == nil {
		st.StorageUsagePercent, _ = strconv.ParseFloat(v, 64)
	}
	if v, err := s.config.Get(model.ConfigMemoryUsagePercent); err == nil {
		st.MemoryUsagePercent, _ = strconv.ParseFloat(v, 64)
	}
	if v, err := s.config.Get(model.ConfigStorageCheckedAt); err == nil {
		st.CheckedAt = v
	}
	st.Healthy = st.StorageUsagePercent < 90
	interval, level := alertInterval(st.StorageUsagePercent)
	st.AlertLevel = level
	if interval > 0 {
		last := time.Time{}
		if v, err := s.config.Get(model.ConfigStorageLastAlertAt); err == nil && v != "" {
			last, _ = time.Parse(time.RFC3339, v)
		}
		st.LastAlertAt = last
		if last.IsZero() || time.Since(last) >= interval {
			st.NeedAlert = true
		}
	}
	return st
}

// AckAlert 记录本次已提醒时间（Web 弹窗后调用）
func (s *StorageService) AckAlert() {
	_ = s.config.Set(model.ConfigStorageLastAlertAt, time.Now().Format(time.RFC3339))
}

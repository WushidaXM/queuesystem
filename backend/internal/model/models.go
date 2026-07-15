package model

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleDriver UserRole = "driver"
	RoleWorker UserRole = "worker"
	RoleAdmin  UserRole = "admin"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	OpenID    string         `gorm:"column:open_id;size:64;uniqueIndex" json:"openid"`
	Phone     string         `gorm:"size:20;uniqueIndex" json:"phone"`
	Name      string         `gorm:"size:64" json:"name"`
	Role      UserRole       `gorm:"size:16;default:driver" json:"role"`
	Status    UserStatus     `gorm:"size:16;default:active" json:"status"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Wallet    *Wallet        `gorm:"foreignKey:UserID" json:"wallet,omitempty"`
	Vehicles  []Vehicle      `gorm:"foreignKey:UserID" json:"vehicles,omitempty"`
}

type Wallet struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex" json:"user_id"`
	Balance   int64     `gorm:"default:0" json:"balance"` // fen (分)
	UpdatedAt time.Time `json:"updated_at"`
}

type LedgerType string

const (
	LedgerRechargeAdmin LedgerType = "recharge_admin"
	LedgerRechargeWX    LedgerType = "recharge_wx"
	LedgerOrderPayment  LedgerType = "order_payment"
	LedgerNoshowDeduct  LedgerType = "noshow_deduct"
	LedgerDepositRefund LedgerType = "deposit_refund"
	LedgerBrickRefund   LedgerType = "brick_refund"
	LedgerAdminAdjust   LedgerType = "admin_adjust"
	LedgerWithdrawWX    LedgerType = "withdraw_wx"
)

type WalletLedger struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"index" json:"user_id"`
	Type      LedgerType `gorm:"size:32" json:"type"`
	Amount    int64      `json:"amount"` // positive=in, negative=out
	Balance   int64      `json:"balance_after"`
	OrderID   *uint      `gorm:"index" json:"order_id,omitempty"`
	Remark    string     `gorm:"size:255" json:"remark"`
	CreatedAt time.Time  `json:"created_at"`
}

type Vehicle struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	PlateNo    string    `gorm:"size:20" json:"plate_no"`
	FrontImage string    `gorm:"size:512" json:"front_image"`
	IsDefault  bool      `gorm:"default:false" json:"is_default"`
	CreatedAt  time.Time `json:"created_at"`
}

type OrderStatus string

const (
	OrderDraft     OrderStatus = "draft"
	OrderQueued    OrderStatus = "queued"
	OrderArrived   OrderStatus = "arrived"
	OrderLoading   OrderStatus = "loading"
	OrderCompleted OrderStatus = "completed"
	OrderNoshow    OrderStatus = "noshow"
	OrderCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID                 uint        `gorm:"primaryKey" json:"id"`
	OrderNo            string      `gorm:"size:32;uniqueIndex" json:"order_no"`
	UserID             uint        `gorm:"index" json:"user_id"`
	Phone              string      `gorm:"size:20" json:"phone"`
	DriverName         string      `gorm:"size:64" json:"driver_name"`
	PlateNo            string      `gorm:"size:20" json:"plate_no"`
	VehicleImage       string      `gorm:"size:512" json:"vehicle_image"`
	BrickCount         int         `json:"brick_count"`
	TravelMinutes      int         `gorm:"default:15" json:"travel_minutes"`
	Status             OrderStatus `gorm:"size:16;index" json:"status"`
	QueueSeq           int         `gorm:"index" json:"queue_seq"`
	DepositAmount      int64       `json:"deposit_amount"`
	BrickAmount        int64       `json:"brick_amount"`
	DepositRemaining   int64       `json:"deposit_remaining"`
	EstLoadingMinutes  int         `json:"est_loading_minutes"`
	EstWaitMinutes     int         `json:"est_wait_minutes"`
	SuggestDepartAt    *time.Time  `json:"suggest_depart_at"`
	EstTurnAt          *time.Time  `json:"est_turn_at"`
	EstLoadingAt       *time.Time  `json:"est_loading_at"`
	TurnAt             *time.Time  `json:"turn_at"`
	ArrivedAt          *time.Time  `json:"arrived_at"`
	LoadingStartedAt   *time.Time  `json:"loading_started_at"`
	CompletedAt        *time.Time  `json:"completed_at"`
	NoshowStartedAt    *time.Time  `json:"noshow_started_at"`
	LastNoshowDeductAt *time.Time  `json:"last_noshow_deduct_at"`
	NoshowMinutes      int         `gorm:"default:0" json:"noshow_minutes"`
	CompletedWhileNoshow int       `gorm:"default:0" json:"completed_while_noshow"`
	CancelReason       string      `gorm:"size:255" json:"cancel_reason"`
	CreatedAt          time.Time   `json:"created_at"`
	UpdatedAt          time.Time   `json:"updated_at"`
	Workers            []OrderWorker `gorm:"foreignKey:OrderID" json:"workers,omitempty"`
	User               *User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type OrderWorker struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	OrderID      uint      `gorm:"index" json:"order_id"`
	WorkerUserID uint      `gorm:"index" json:"worker_user_id"`
	AssignedAt   time.Time `json:"assigned_at"`
	Worker       *User     `gorm:"foreignKey:WorkerUserID" json:"worker,omitempty"`
}

type SystemConfig struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Key       string    `gorm:"size:64;uniqueIndex" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	Remark    string    `gorm:"size:255" json:"remark"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AdminRole：super=超级管理员（可改系统配置），admin=普通管理员
const (
	AdminRoleSuper = "super"
	AdminRoleAdmin = "admin"
)

type AdminUser struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:64;uniqueIndex" json:"username"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	Name         string    `gorm:"size:64" json:"name"`
	Role         string    `gorm:"size:16;default:admin" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

type RechargeStatus string

const (
	RechargePending  RechargeStatus = "pending"
	RechargePaid     RechargeStatus = "paid"
	RechargeFailed   RechargeStatus = "failed"
	RechargeCancelled RechargeStatus = "cancelled"
)

type RechargeOrder struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	OrderNo   string         `gorm:"size:32;uniqueIndex" json:"order_no"`
	UserID    uint           `gorm:"index" json:"user_id"`
	Amount    int64          `json:"amount"`
	Status    RechargeStatus `gorm:"size:16" json:"status"`
	PrepayID  string         `gorm:"size:64" json:"prepay_id"`
	WxTxnID   string         `gorm:"size:64" json:"wx_txn_id"`
	CreatedAt time.Time      `json:"created_at"`
	PaidAt    *time.Time     `json:"paid_at"`
}

// Default config keys
const (
	ConfigBrickQtyMultiple       = "brick_qty_multiple"
	ConfigBrickUnitPrice         = "brick_unit_price"
	ConfigDepositFactor          = "deposit_factor"
	ConfigNoshowDeductPerMinute  = "noshow_deduct_per_minute"
	ConfigNoshowCancelAfterX     = "noshow_cancel_after_x"
	ConfigWorkersPerOrder        = "workers_per_order"
	ConfigDefaultTravelMinutes   = "default_travel_minutes"
	ConfigRequireBrickPayment    = "require_brick_payment"
	ConfigScreenPasscode         = "screen_passcode"
	ConfigGraceMinutes           = "grace_minutes"
	ConfigAvgLoadingMinutes      = "avg_loading_minutes"
	ConfigNoshowCheckIntervalSec = "noshow_check_interval_sec"
	ConfigRestPeriods            = "rest_periods" // JSON: [{"start":"12:00","end":"13:30"}]，支持跨天如 22:00-06:00
	ConfigSecsPer100Bricks       = "secs_per_100_bricks" // 100片砖装车平均耗时（秒），每日按近7天数据自动更新

	// 服务器存储监控（每天 06:00 检查一次）
	ConfigStorageUsagePercent = "storage_usage_percent"
	ConfigMemoryUsagePercent  = "memory_usage_percent"
	ConfigStorageCheckedAt    = "storage_checked_at"
	ConfigStorageLastAlertAt  = "storage_last_alert_at"
)

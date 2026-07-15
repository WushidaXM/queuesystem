package service

import (
	"errors"
	"fmt"
	"math"
	"time"

	"queuesystem/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderService struct {
	db       *gorm.DB
	config   *ConfigService
	wallet   *WalletService
	onChange func()
}

func NewOrderService(db *gorm.DB, config *ConfigService, wallet *WalletService) *OrderService {
	return &OrderService{db: db, config: config, wallet: wallet}
}

func (s *OrderService) SetOnChange(fn func()) {
	s.onChange = fn
}

func (s *OrderService) notify() {
	if s.onChange != nil {
		s.onChange()
	}
}

func (s *OrderService) genOrderNo() string {
	return "O" + time.Now().Format("20060102150405") + uuid.NewString()[:6]
}

func (s *OrderService) nextQueueSeq(tx *gorm.DB) (int, error) {
	var maxSeq int
	tx.Model(&model.Order{}).Where("status IN ?", []model.OrderStatus{
		model.OrderQueued, model.OrderNoshow, model.OrderArrived, model.OrderLoading,
	}).Select("COALESCE(MAX(queue_seq),0)").Scan(&maxSeq)
	return maxSeq + 1, nil
}

type CreateOrderReq struct {
	BrickCount    int    `json:"brick_count"`
	TravelMinutes int    `json:"travel_minutes"`
	PlateNo       string `json:"plate_no"`
	VehicleImage  string `json:"vehicle_image"`
	DriverName    string `json:"driver_name"`
	Phone         string `json:"phone"`
}

func (s *OrderService) Create(userID uint, req CreateOrderReq) (*model.Order, error) {
	multiple := s.config.GetInt(model.ConfigBrickQtyMultiple, 1000)
	if req.BrickCount <= 0 || req.BrickCount%multiple != 0 {
		return nil, fmt.Errorf("砖块数量须为 %d 的倍数", multiple)
	}
	if req.PlateNo == "" {
		return nil, errors.New("车牌号不能为空")
	}
	if req.TravelMinutes <= 0 {
		req.TravelMinutes = s.config.GetInt(model.ConfigDefaultTravelMinutes, 15)
	}
	user, err := NewAuthService(s.db, nil, s.config).GetUser(userID)
	if err != nil {
		return nil, err
	}
	if user.Phone == "" && req.Phone == "" {
		return nil, errors.New("请先绑定手机号")
	}
	phone := user.Phone
	if req.Phone != "" {
		phone = req.Phone
	}
	name := user.Name
	if req.DriverName != "" {
		name = req.DriverName
	}

	unitPrice := s.config.GetInt64(model.ConfigBrickUnitPrice, 50)
	depositFactor := s.config.GetInt64(model.ConfigDepositFactor, 10)
	deposit := int64(req.BrickCount) * depositFactor
	brickAmt := int64(0)
	if s.config.GetBool(model.ConfigRequireBrickPayment, false) {
		brickAmt = int64(req.BrickCount) * unitPrice
	}
	total := deposit + brickAmt

	bal, err := s.wallet.GetBalance(userID)
	if err != nil {
		return nil, err
	}
	if bal < total {
		return nil, fmt.Errorf("余额不足，需要 %.2f 元", float64(total)/100)
	}

	var order model.Order
	err = s.db.Transaction(func(tx *gorm.DB) error {
		seq, err := s.nextQueueSeq(tx)
		if err != nil {
			return err
		}
		avgLoad := s.config.GetInt(model.ConfigAvgLoadingMinutes, 45)
		order = model.Order{
			OrderNo:           s.genOrderNo(),
			UserID:            userID,
			Phone:             phone,
			DriverName:        name,
			PlateNo:           req.PlateNo,
			VehicleImage:      req.VehicleImage,
			BrickCount:        req.BrickCount,
			TravelMinutes:     req.TravelMinutes,
			Status:            model.OrderQueued,
			QueueSeq:          seq,
			DepositAmount:     deposit,
			BrickAmount:       brickAmt,
			DepositRemaining:  deposit,
			EstLoadingMinutes: avgLoad,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		if total > 0 {
			if err := s.wallet.DeductTx(tx, userID, total, order.ID, model.LedgerOrderPayment, "下单扣款"); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	_ = s.RefreshETA(order.ID)
	_ = s.setTurnForNext()
	s.notify()
	return s.GetByID(order.ID)
}

func (s *OrderService) GetByID(id uint) (*model.Order, error) {
	var order model.Order
	if err := s.db.Preload("Workers.Worker").Preload("User").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) ListByUser(userID uint, status string) ([]model.Order, error) {
	q := s.db.Where("user_id = ?", userID)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var orders []model.Order
	err := q.Order("id desc").Find(&orders).Error
	return orders, err
}

func (s *OrderService) ListAll(status string, page, size int) ([]model.Order, int64, error) {
	q := s.db.Model(&model.Order{}).Preload("Workers.Worker")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	q.Count(&total)
	var orders []model.Order
	err := q.Order("queue_seq asc, id desc").Offset((page - 1) * size).Limit(size).Find(&orders).Error
	return orders, total, err
}

func (s *OrderService) QueueBoard() ([]model.Order, []model.Order, error) {
	var queued []model.Order
	var loading []model.Order
	err := s.db.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).
		Order("queue_seq asc").Find(&queued).Error
	if err != nil {
		return nil, nil, err
	}
	err = s.db.Where("status = ?", model.OrderLoading).Preload("Workers.Worker").
		Order("loading_started_at asc").Find(&loading).Error
	return queued, loading, err
}

func (s *OrderService) positionInQueue(orderID uint) (int, error) {
	var order model.Order
	if err := s.db.First(&order, orderID).Error; err != nil {
		return 0, err
	}
	var ahead int64
	s.db.Model(&model.Order{}).Where(
		"status IN ? AND queue_seq < ?",
		[]model.OrderStatus{model.OrderQueued, model.OrderNoshow},
		order.QueueSeq,
	).Count(&ahead)
	return int(ahead), nil
}

func (s *OrderService) RefreshETA(orderID uint) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}
	if order.Status != model.OrderQueued && order.Status != model.OrderNoshow {
		return nil
	}
	avgLoad := s.avgLoadingMinutes()
	pos, _ := s.positionInQueue(orderID)

	var loadingCount int64
	s.db.Model(&model.Order{}).Where("status = ?", model.OrderLoading).Count(&loadingCount)
	loadingRemain := 0
	if loadingCount > 0 {
		var loading model.Order
		if err := s.db.Where("status = ?", model.OrderLoading).Order("loading_started_at asc").First(&loading).Error; err == nil && loading.LoadingStartedAt != nil {
			elapsed := int(time.Since(*loading.LoadingStartedAt).Minutes())
			loadingRemain = avgLoad - elapsed
			if loadingRemain < 0 {
				loadingRemain = 0
			}
		}
	}

	estWait := pos*avgLoad + loadingRemain
	estTurn := time.Now().Add(time.Duration(estWait) * time.Minute)
	suggest := estTurn.Add(-time.Duration(order.TravelMinutes) * time.Minute)

	return s.db.Model(order).Updates(map[string]interface{}{
		"est_wait_minutes":  estWait,
		"est_loading_minutes": avgLoad,
		"est_turn_at":       estTurn,
		"suggest_depart_at": suggest,
	}).Error
}

func (s *OrderService) RefreshAllETA() error {
	var ids []uint
	s.db.Model(&model.Order{}).Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).
		Pluck("id", &ids)
	for _, id := range ids {
		_ = s.RefreshETA(id)
	}
	return nil
}

func (s *OrderService) avgLoadingMinutes() int {
	cfg := s.config.GetInt(model.ConfigAvgLoadingMinutes, 45)
	var avg float64
	s.db.Model(&model.Order{}).Where("status = ? AND loading_started_at IS NOT NULL AND completed_at IS NOT NULL", model.OrderCompleted).
		Select("AVG(TIMESTAMPDIFF(MINUTE, loading_started_at, completed_at))").Scan(&avg)
	if avg > 0 {
		return int(math.Round(avg))
	}
	return cfg
}

func (s *OrderService) MarkArrived(userID, orderID uint) (*model.Order, error) {
	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, err
	}
	if order.UserID != userID {
		return nil, errors.New("无权操作此订单")
	}
	if order.Status != model.OrderQueued && order.Status != model.OrderNoshow {
		return nil, errors.New("当前状态不可确认到达")
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":     model.OrderArrived,
		"arrived_at": now,
	}
	if order.Status == model.OrderNoshow {
		updates["completed_while_noshow"] = 0
	}
	if err := s.db.Model(order).Updates(updates).Error; err != nil {
		return nil, err
	}
	order, _ = s.GetByID(orderID)
	if err := s.autoAssignWorkers(order); err != nil {
		return nil, err
	}
	s.notify()
	return s.GetByID(orderID)
}

func (s *OrderService) autoAssignWorkers(order *model.Order) error {
	cnt := s.config.GetInt(model.ConfigWorkersPerOrder, 2)
	var workers []model.User
	s.db.Where("role = ? AND status = ?", model.RoleWorker, model.UserStatusActive).Limit(cnt).Find(&workers)
	if len(workers) == 0 {
		// no workers, still move to loading for manual assign
	} else {
		for _, w := range workers {
			_ = s.db.Create(&model.OrderWorker{OrderID: order.ID, WorkerUserID: w.ID, AssignedAt: time.Now()})
		}
	}
	now := time.Now()
	return s.db.Model(order).Updates(map[string]interface{}{
		"status":             model.OrderLoading,
		"loading_started_at": now,
	}).Error
}

func (s *OrderService) AssignWorkers(orderID uint, workerIDs []uint) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}
	s.db.Where("order_id = ?", orderID).Delete(&model.OrderWorker{})
	for _, wid := range workerIDs {
		var w model.User
		if err := s.db.First(&w, wid).Error; err != nil || w.Role != model.RoleWorker {
			return fmt.Errorf("工人 %d 无效", wid)
		}
		_ = s.db.Create(&model.OrderWorker{OrderID: orderID, WorkerUserID: wid, AssignedAt: time.Now()})
	}
	if order.Status == model.OrderArrived {
		now := time.Now()
		return s.db.Model(order).Updates(map[string]interface{}{
			"status":             model.OrderLoading,
			"loading_started_at": now,
		}).Error
	}
	s.notify()
	return nil
}

func (s *OrderService) CompleteLoading(userID uint, orderID uint, isWorker bool) (*model.Order, error) {
	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == model.OrderCompleted {
		return order, nil
	}
	if order.Status != model.OrderLoading {
		return nil, errors.New("订单未在装车中")
	}
	if isWorker {
		var cnt int64
		s.db.Model(&model.OrderWorker{}).Where("order_id = ? AND worker_user_id = ?", orderID, userID).Count(&cnt)
		if cnt == 0 {
			return nil, errors.New("您未被分配到此订单")
		}
	} else if order.UserID != userID {
		return nil, errors.New("无权操作此订单")
	}
	now := time.Now()
	if err := s.db.Model(order).Updates(map[string]interface{}{
		"status":       model.OrderCompleted,
		"completed_at": now,
	}).Error; err != nil {
		return nil, err
	}
	if order.DepositRemaining > 0 {
		_ = s.wallet.Refund(order.UserID, order.DepositRemaining, order.ID, model.LedgerDepositRefund, "装车完成退回保证金")
		_ = s.db.Model(order).Update("deposit_remaining", 0)
	}
	_ = s.setTurnForNext()
	_ = s.RefreshAllETA()
	s.notify()
	return s.GetByID(orderID)
}

func (s *OrderService) setTurnForNext() error {
	var next model.Order
	err := s.db.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).
		Order("queue_seq asc").First(&next).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if next.TurnAt == nil {
		now := time.Now()
		return s.db.Model(&next).Update("turn_at", now).Error
	}
	return nil
}

func (s *OrderService) Cancel(orderID uint, reason string, byAdmin bool) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}
	if order.Status == model.OrderCompleted || order.Status == model.OrderCancelled {
		return errors.New("订单已结束")
	}
	if !byAdmin && order.Status != model.OrderQueued {
		return errors.New("仅排队中订单可取消")
	}
	refund := order.DepositRemaining
	if err := s.db.Model(order).Updates(map[string]interface{}{
		"status":        model.OrderCancelled,
		"cancel_reason": reason,
	}).Error; err != nil {
		return err
	}
	if refund > 0 {
		_ = s.wallet.Refund(order.UserID, refund, order.ID, model.LedgerDepositRefund, "订单取消退回保证金")
	}
	s.notify()
	return nil
}

func (s *OrderService) AdminUpdate(orderID uint, updates map[string]interface{}) error {
	allowed := map[string]bool{
		"brick_count": true, "travel_minutes": true, "plate_no": true,
		"driver_name": true, "phone": true, "status": true,
	}
	safe := map[string]interface{}{}
	for k, v := range updates {
		if allowed[k] {
			safe[k] = v
		}
	}
	if len(safe) == 0 {
		return errors.New("无有效更新字段")
	}
	return s.db.Model(&model.Order{}).Where("id = ?", orderID).Updates(safe).Error
}

func (s *OrderService) WorkerTasks(workerID uint) ([]model.Order, error) {
	var orderIDs []uint
	s.db.Model(&model.OrderWorker{}).Where("worker_user_id = ?", workerID).Pluck("order_id", &orderIDs)
	if len(orderIDs) == 0 {
		return []model.Order{}, nil
	}
	var orders []model.Order
	err := s.db.Where("id IN ? AND status = ?", orderIDs, model.OrderLoading).
		Preload("Workers.Worker").Order("loading_started_at asc").Find(&orders).Error
	return orders, err
}

func (s *OrderService) ProcessNoshow() error {
	grace := s.config.GetInt(model.ConfigGraceMinutes, 30)
	deductPerMin := s.config.GetInt64(model.ConfigNoshowDeductPerMinute, 5)
	cancelAfterX := s.config.GetInt(model.ConfigNoshowCancelAfterX, 3)
	now := time.Now()

	// Set turn_at for front order if missing
	_ = s.setTurnForNext()

	var orders []model.Order
	s.db.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow}).
		Order("queue_seq asc").Find(&orders)
	if len(orders) == 0 {
		return nil
	}

	front := orders[0]
	if front.TurnAt == nil {
		return nil
	}
	if now.Sub(*front.TurnAt) < time.Duration(grace)*time.Minute {
		return nil
	}

	// Front order is overdue
	if front.Status == model.OrderQueued {
		nowCopy := now
		s.db.Model(&front).Updates(map[string]interface{}{
			"status":            model.OrderNoshow,
			"noshow_started_at": nowCopy,
		})
		front.Status = model.OrderNoshow
		front.NoshowStartedAt = &nowCopy
	}

	if front.DepositRemaining <= 0 {
		return nil
	}

	// Deduct per minute since last deduct or noshow start
	last := front.NoshowStartedAt
	if front.LastNoshowDeductAt != nil {
		last = front.LastNoshowDeductAt
	}
	elapsed := int(now.Sub(*last).Minutes())
	if elapsed < 1 {
		return nil
	}
	deduct := deductPerMin * int64(elapsed)
	if deduct > front.DepositRemaining {
		deduct = front.DepositRemaining
	}
	if deduct > 0 {
		_ = s.wallet.Deduct(front.UserID, deduct, front.ID, model.LedgerNoshowDeduct, "爽约扣款")
		remaining := front.DepositRemaining - deduct
		nowCopy := now
		s.db.Model(&front).Updates(map[string]interface{}{
			"deposit_remaining":     remaining,
			"last_noshow_deduct_at":   nowCopy,
		})
		front.DepositRemaining = remaining
	}

	// Count completed orders since noshow
	if front.CompletedWhileNoshow >= cancelAfterX {
		_ = s.Cancel(front.ID, "爽约期间工厂已完成指定单数仍未到达", false)
		return nil
	}

	s.notify()
	return nil
}

func (s *OrderService) OnOrderCompletedIncrementNoshow() {
	var noshow model.Order
	if err := s.db.Where("status = ?", model.OrderNoshow).Order("queue_seq asc").First(&noshow).Error; err != nil {
		return
	}
	s.db.Model(&noshow).Update("completed_while_noshow", gorm.Expr("completed_while_noshow + 1"))
	cancelAfterX := s.config.GetInt(model.ConfigNoshowCancelAfterX, 3)
	if noshow.CompletedWhileNoshow+1 >= cancelAfterX {
		_ = s.Cancel(noshow.ID, "爽约期间工厂已完成指定单数仍未到达", false)
	}
}

// Wrap complete to increment noshow counter
func (s *OrderService) CompleteLoadingWithNoshow(userID, orderID uint, isWorker bool) (*model.Order, error) {
	order, err := s.CompleteLoading(userID, orderID, isWorker)
	if err != nil {
		return nil, err
	}
	s.OnOrderCompletedIncrementNoshow()
	return order, nil
}

func (s *OrderService) ToCard(o *model.Order) map[string]interface{} {
	pos, _ := s.positionInQueue(o.ID)
	return map[string]interface{}{
		"id":                  o.ID,
		"order_no":            o.OrderNo,
		"phone":               o.Phone,
		"vehicle_image":       o.VehicleImage,
		"plate_no":            o.PlateNo,
		"driver_name":         o.DriverName,
		"brick_count":         o.BrickCount,
		"status":              o.Status,
		"queue_position":      pos + 1,
		"queue_seq":           o.QueueSeq,
		"est_wait_minutes":    o.EstWaitMinutes,
		"suggest_depart_at":   o.SuggestDepartAt,
		"est_turn_at":         o.EstTurnAt,
		"est_loading_minutes": o.EstLoadingMinutes,
		"deposit_amount":      o.DepositAmount,
		"brick_amount":        o.BrickAmount,
		"deposit_remaining":   o.DepositRemaining,
		"travel_minutes":      o.TravelMinutes,
		"arrived_at":          o.ArrivedAt,
		"loading_started_at":  o.LoadingStartedAt,
		"completed_at":        o.CompletedAt,
		"workers":             o.Workers,
		"created_at":          o.CreatedAt,
	}
}

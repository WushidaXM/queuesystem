package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"queuesystem/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// RestPeriod 每日固定休息时间段（休息期间无法装车）
type RestPeriod struct {
	Start string `json:"start"` // "HH:MM"
	End   string `json:"end"`   // "HH:MM"
}

func (s *OrderService) restPeriods() []RestPeriod {
	raw, err := s.config.Get(model.ConfigRestPeriods)
	if err != nil || raw == "" {
		return nil
	}
	var list []RestPeriod
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	valid := make([]RestPeriod, 0, len(list))
	for _, p := range list {
		// start > end 表示跨天（如 22:00 - 次日 06:00），仅要求两端合法且不相等
		if parseHM(p.Start) >= 0 && parseHM(p.End) >= 0 && parseHM(p.Start) != parseHM(p.End) {
			valid = append(valid, p)
		}
	}
	return valid
}

// parseHM "HH:MM" -> 当日分钟数，非法返回 -1
func parseHM(v string) int {
	var h, m int
	if _, err := fmt.Sscanf(v, "%d:%d", &h, &m); err != nil {
		return -1
	}
	if h < 0 || h > 23 || m < 0 || m > 59 {
		return -1
	}
	return h*60 + m
}

// addWorkingMinutes 从 from 起累加 minutes 个工作分钟，跳过每日休息时间段
func (s *OrderService) addWorkingMinutes(from time.Time, minutes int) time.Time {
	periods := s.restPeriods()
	t := from
	if len(periods) == 0 {
		return t.Add(time.Duration(minutes) * time.Minute)
	}
	// 若起点落在休息时间段内，先跳到该段结束；支持跨天段（start > end 表示到次日 end）
	skipRest := func(cur time.Time) time.Time {
		dayMin := cur.Hour()*60 + cur.Minute()
		for _, p := range periods {
			start, end := parseHM(p.Start), parseHM(p.End)
			if start < end {
				if dayMin >= start && dayMin < end {
					return time.Date(cur.Year(), cur.Month(), cur.Day(), end/60, end%60, 0, 0, cur.Location())
				}
			} else {
				// 跨天：当日 start 之后 → 次日 end；当日 end 之前 → 当日 end
				if dayMin >= start {
					next := cur.AddDate(0, 0, 1)
					return time.Date(next.Year(), next.Month(), next.Day(), end/60, end%60, 0, 0, cur.Location())
				}
				if dayMin < end {
					return time.Date(cur.Year(), cur.Month(), cur.Day(), end/60, end%60, 0, 0, cur.Location())
				}
			}
		}
		return cur
	}
	t = skipRest(t)
	remain := minutes
	// 按分钟推进（上限保护：最多推进 14 天）
	guard := 14 * 24 * 60
	for remain > 0 && guard > 0 {
		t = t.Add(time.Minute)
		guard--
		t2 := skipRest(t)
		if t2.Equal(t) {
			remain--
		} else {
			t = t2
		}
	}
	return t
}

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

// 车牌格式：省份汉字 + 发牌机关字母 + 空格 + 5~6位字母数字（如 "云A 98K66"）
var plateNoRe = regexp.MustCompile(`^[\p{Han}][A-Z] [A-Z0-9]{5,6}$`)

func normalizePlateNo(v string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	v = strings.Join(strings.Fields(v), " ")
	// 兼容未带空格的输入：在第二个字符后补空格
	runes := []rune(v)
	if len(runes) >= 3 && !strings.ContainsRune(v, ' ') {
		v = string(runes[:2]) + " " + string(runes[2:])
	}
	return v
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
	req.PlateNo = normalizePlateNo(req.PlateNo)
	if !plateNoRe.MatchString(req.PlateNo) {
		return nil, errors.New("车牌号格式不正确，例如：云A 98K66")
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
			EstLoadingMinutes: s.EstLoadingMinutesFor(req.BrickCount),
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

func (s *OrderService) ListAll(status, keyword string, page, size int) ([]model.Order, int64, error) {
	q := s.db.Model(&model.Order{}).Preload("Workers.Worker")
	switch status {
	case "", "all":
		// 全部
	case "unfinished":
		q = q.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived, model.OrderLoading})
	default:
		q = q.Where("status = ?", status)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("driver_name LIKE ? OR phone LIKE ? OR order_no LIKE ? OR plate_no LIKE ?", like, like, like, like)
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
	// 已到达在装车开始前仍算在排队中显示
	err := s.db.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived}).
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

// displayPosition 展示排名：装车开始前（排队/爽约/已到达）都按原排名接着排，装车后才为 0
func (s *OrderService) displayPosition(o *model.Order) int {
	if o.Status != model.OrderQueued && o.Status != model.OrderNoshow && o.Status != model.OrderArrived {
		return 0
	}
	var ahead int64
	s.db.Model(&model.Order{}).Where(
		"status IN ? AND queue_seq < ?",
		[]model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived},
		o.QueueSeq,
	).Count(&ahead)
	return int(ahead) + 1
}

// secsPer100Bricks 100片砖装车平均耗时（秒）
func (s *OrderService) secsPer100Bricks() int {
	v := s.config.GetInt(model.ConfigSecsPer100Bricks, 100)
	if v <= 0 {
		v = 100
	}
	return v
}

// EstLoadingMinutesFor 按砖数计算预计装车耗时（分钟）= 每100片耗时(秒) × 砖数 ÷ 100 ÷ 60
func (s *OrderService) EstLoadingMinutesFor(brickCount int) int {
	mins := int(math.Ceil(float64(s.secsPer100Bricks()) * float64(brickCount) / 100.0 / 60.0))
	if mins < 1 {
		mins = 1
	}
	return mins
}

// UpdateSecsPer100FromHistory 按最近7天完成订单计算每100片砖装车耗时（秒），有数据才更新
func (s *OrderService) UpdateSecsPer100FromHistory() {
	since := time.Now().AddDate(0, 0, -7)
	var avg float64
	s.db.Model(&model.Order{}).
		Where("status = ? AND loading_started_at IS NOT NULL AND completed_at IS NOT NULL AND brick_count > 0 AND completed_at >= ?",
			model.OrderCompleted, since).
		Select("AVG(TIMESTAMPDIFF(SECOND, loading_started_at, completed_at) / brick_count * 100)").Scan(&avg)
	if avg > 0 {
		_ = s.config.Set(model.ConfigSecsPer100Bricks, fmt.Sprintf("%d", int(math.Round(avg))))
	}
}

func (s *OrderService) RefreshETA(orderID uint) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}
	if order.Status != model.OrderQueued && order.Status != model.OrderNoshow {
		return nil
	}

	// 前方等待时间 = 装车中订单剩余耗时 + 已到达订单整单耗时 + 排在前面订单的整单耗时（逐单按砖数计算）
	workingWait := 0
	var loadingOrders []model.Order
	s.db.Where("status = ?", model.OrderLoading).Find(&loadingOrders)
	for _, lo := range loadingOrders {
		est := s.EstLoadingMinutesFor(lo.BrickCount)
		if lo.LoadingStartedAt != nil {
			est -= int(time.Since(*lo.LoadingStartedAt).Minutes())
		}
		if est > 0 {
			workingWait += est
		}
	}
	// 已到达/排队/爽约中排在自己前面的订单，逐单累加整单耗时
	var aheadOrders []model.Order
	s.db.Where("status IN ? AND queue_seq < ?",
		[]model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived}, order.QueueSeq).Find(&aheadOrders)
	for _, q := range aheadOrders {
		workingWait += s.EstLoadingMinutesFor(q.BrickCount)
	}

	now := time.Now()
	// 跳过休息时间段，得到真实的预计轮到（开始装车）时间
	estTurn := s.addWorkingMinutes(now, workingWait)
	estWait := int(math.Round(estTurn.Sub(now).Minutes()))
	suggest := estTurn.Add(-time.Duration(order.TravelMinutes) * time.Minute)
	// 建议出发时间不能早于当前时间
	if suggest.Before(now) {
		suggest = now
	}

	return s.db.Model(order).Updates(map[string]interface{}{
		"est_wait_minutes":    estWait,
		"est_loading_minutes": s.EstLoadingMinutesFor(order.BrickCount),
		"est_turn_at":         estTurn,
		"est_loading_at":      estTurn,
		"suggest_depart_at":   suggest,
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
		// 到达时冻结累计爽约时长
		last := order.NoshowStartedAt
		if order.LastNoshowDeductAt != nil {
			last = order.LastNoshowDeductAt
		}
		if last != nil {
			if elapsed := int(now.Sub(*last).Minutes()); elapsed >= 1 {
				updates["noshow_minutes"] = gorm.Expr("noshow_minutes + ?", elapsed)
			}
		}
		updates["last_noshow_deduct_at"] = now
	}
	if err := s.db.Model(order).Updates(updates).Error; err != nil {
		return nil, err
	}
	// 到达后自动派工并对所有已到达订单按排名顺延重排，状态保持"已到达"
	s.ReassignArrivedWorkers()
	s.notify()
	return s.GetByID(orderID)
}

// ReassignArrivedWorkers 对所有"已到达、未开始装车"的订单按排名重新派工：
// 工人按可用时间排序（空闲的最优先；都忙时按当前装车订单预计最早结束排序），
// 排名靠前的车优先拿到最早可用的工人，后面的车顺延分配。
func (s *OrderService) ReassignArrivedWorkers() {
	var arrived []model.Order
	s.db.Where("status = ?", model.OrderArrived).Order("queue_seq asc").Find(&arrived)
	if len(arrived) == 0 {
		return
	}
	var workers []model.User
	s.db.Where("role = ? AND status = ?", model.RoleWorker, model.UserStatusActive).Find(&workers)
	if len(workers) == 0 {
		return
	}

	// 计算每个工人的可用时间：空闲=零值时间；装车中=其订单预计结束时间（多单取最晚）
	type workerAvail struct {
		id    uint
		avail time.Time
	}
	avails := make([]workerAvail, 0, len(workers))
	for _, w := range workers {
		var busyIDs []uint
		s.db.Model(&model.OrderWorker{}).Where("worker_user_id = ?", w.ID).Pluck("order_id", &busyIDs)
		avail := time.Time{}
		if len(busyIDs) > 0 {
			var loadingOrders []model.Order
			s.db.Where("id IN ? AND status = ?", busyIDs, model.OrderLoading).Find(&loadingOrders)
			for _, lo := range loadingOrders {
				end := time.Now()
				if lo.LoadingStartedAt != nil {
					end = lo.LoadingStartedAt.Add(time.Duration(s.EstLoadingMinutesFor(lo.BrickCount)) * time.Minute)
				}
				if end.After(avail) {
					avail = end
				}
			}
		}
		avails = append(avails, workerAvail{id: w.ID, avail: avail})
	}
	sort.SliceStable(avails, func(i, j int) bool { return avails[i].avail.Before(avails[j].avail) })

	per := s.config.GetInt(model.ConfigWorkersPerOrder, 2)
	if per < 1 {
		per = 1
	}
	idx := 0
	for i := range arrived {
		ids := make([]uint, 0, per)
		for k := 0; k < per; k++ {
			ids = append(ids, avails[idx%len(avails)].id)
			idx++
		}
		s.db.Where("order_id = ?", arrived[i].ID).Delete(&model.OrderWorker{})
		for _, wid := range ids {
			_ = s.db.Create(&model.OrderWorker{OrderID: arrived[i].ID, WorkerUserID: wid, AssignedAt: time.Now()})
		}
	}
}

// StartLoading 开始装车：仅已到达状态可开始；被派工人（或订单驾驶员/管理员）可操作
func (s *OrderService) StartLoading(userID, orderID uint, isWorker, byAdmin bool) (*model.Order, error) {
	order, err := s.GetByID(orderID)
	if err != nil {
		return nil, err
	}
	if order.Status == model.OrderLoading {
		return order, nil
	}
	if order.Status != model.OrderArrived {
		return nil, errors.New("订单未处于已到达状态，无法开始装车")
	}
	if !byAdmin {
		if isWorker {
			var cnt int64
			s.db.Model(&model.OrderWorker{}).Where("order_id = ? AND worker_user_id = ?", orderID, userID).Count(&cnt)
			if cnt == 0 {
				return nil, errors.New("您未被分配到此订单")
			}
		} else if order.UserID != userID {
			return nil, errors.New("无权操作此订单")
		}
	}
	now := time.Now()
	if err := s.db.Model(order).Updates(map[string]interface{}{
		"status":             model.OrderLoading,
		"loading_started_at": now,
	}).Error; err != nil {
		return nil, err
	}
	// 该单工人转为忙碌，其余已到达订单按可用工人顺延重排
	s.ReassignArrivedWorkers()
	_ = s.RefreshAllETA()
	s.notify()
	return s.GetByID(orderID)
}

func (s *OrderService) AssignWorkers(orderID uint, workerIDs []uint) error {
	if _, err := s.GetByID(orderID); err != nil {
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
	// 派工不再改变订单状态，由工人点击"开始装车"进入装车中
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
	// 统一结算：退回保证金并扣除累计爽约款
	s.settleOrderFunds(order, "装车完成", false)
	// 工人空闲下来，对已到达订单重新按排名分配工人
	s.ReassignArrivedWorkers()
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
	// 装车中订单仅后台可取消（需管理员密码，前端已验证）
	if order.Status == model.OrderLoading && !byAdmin {
		return errors.New("装车中订单仅后台可取消")
	}
	prevStatus := order.Status
	// 若仍处于爽约状态，先把截止当前的爽约时长累计进去
	if order.Status == model.OrderNoshow {
		now := time.Now()
		last := order.NoshowStartedAt
		if order.LastNoshowDeductAt != nil {
			last = order.LastNoshowDeductAt
		}
		if last != nil {
			if elapsed := int(now.Sub(*last).Minutes()); elapsed >= 1 {
				s.db.Model(order).Updates(map[string]interface{}{
					"noshow_minutes":        gorm.Expr("noshow_minutes + ?", elapsed),
					"last_noshow_deduct_at": now,
				})
				order.NoshowMinutes += elapsed
			}
		}
	}
	if err := s.db.Model(order).Updates(map[string]interface{}{
		"status":        model.OrderCancelled,
		"cancel_reason": reason,
	}).Error; err != nil {
		return err
	}
	// 统一结算：退回保证金并结算累计爽约扣款；非装车中取消时同时退回砖款
	refundBrick := prevStatus != model.OrderLoading
	s.settleOrderFunds(order, "订单取消", refundBrick)
	// 取消后（装车中被取消则工人空闲、已到达被取消则队列变化）重新分配工人
	s.ReassignArrivedWorkers()
	s.notify()
	return nil
}

// settleOrderFunds 订单结束时统一结算：全额退回剩余保证金，再按累计爽约分钟数记一笔扣款；
// refundBrick 为 true 时同时退回已支付的砖款
func (s *OrderService) settleOrderFunds(order *model.Order, scene string, refundBrick bool) {
	deposit := order.DepositRemaining
	deduct := int64(0)
	if order.NoshowMinutes > 0 {
		perMin := s.config.GetInt64(model.ConfigNoshowDeductPerMinute, 5)
		deduct = perMin * int64(order.NoshowMinutes)
		if deduct > deposit {
			deduct = deposit
		}
	}
	if deposit > 0 {
		_ = s.wallet.Refund(order.UserID, deposit, order.ID, model.LedgerDepositRefund, scene+"退回保证金")
	}
	if refundBrick && order.BrickAmount > 0 {
		_ = s.wallet.Refund(order.UserID, order.BrickAmount, order.ID, model.LedgerBrickRefund, scene+"退回砖款")
	}
	if deduct > 0 {
		_ = s.wallet.Deduct(order.UserID, deduct, order.ID, model.LedgerNoshowDeduct,
			fmt.Sprintf("%s统一结算爽约扣款（累计%d分钟）", scene, order.NoshowMinutes))
	}
	_ = s.db.Model(order).Update("deposit_remaining", 0)
}

func (s *OrderService) AdminUpdate(orderID uint, updates map[string]interface{}) error {
	order, err := s.GetByID(orderID)
	if err != nil {
		return err
	}
	if order.Status == model.OrderCompleted || order.Status == model.OrderCancelled {
		return errors.New("已完成/已取消的订单不允许修改")
	}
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

	// 状态变更时补齐关键时间戳，并触发派工/ETA 刷新
	if raw, ok := safe["status"]; ok {
		newStatus, _ := raw.(string)
		if newStatus == "" {
			return errors.New("状态不能为空")
		}
		valid := map[string]bool{
			string(model.OrderQueued): true, string(model.OrderNoshow): true,
			string(model.OrderArrived): true, string(model.OrderLoading): true,
			string(model.OrderCompleted): true, string(model.OrderCancelled): true,
		}
		if !valid[newStatus] {
			return fmt.Errorf("无效状态: %s", newStatus)
		}
		now := time.Now()
		switch model.OrderStatus(newStatus) {
		case model.OrderArrived:
			if order.ArrivedAt == nil {
				safe["arrived_at"] = now
			}
		case model.OrderLoading:
			if order.LoadingStartedAt == nil {
				safe["loading_started_at"] = now
			}
			if order.ArrivedAt == nil {
				safe["arrived_at"] = now
			}
		case model.OrderCompleted:
			safe["completed_at"] = now
			if order.LoadingStartedAt == nil {
				safe["loading_started_at"] = now
			}
		case model.OrderCancelled:
			if reason, ok := updates["cancel_reason"].(string); ok && reason != "" {
				safe["cancel_reason"] = reason
			} else if order.CancelReason == "" {
				safe["cancel_reason"] = "管理员修改状态取消"
			}
		}
	}

	if err := s.db.Model(&model.Order{}).Where("id = ?", orderID).Updates(safe).Error; err != nil {
		return err
	}

	if _, ok := safe["status"]; ok {
		newStatus := safe["status"].(string)
		updated, _ := s.GetByID(orderID)
		switch model.OrderStatus(newStatus) {
		case model.OrderCompleted:
			if updated != nil && order.Status != model.OrderCompleted {
				s.settleOrderFunds(updated, "管理员改状态完成", false)
			}
		case model.OrderCancelled:
			if updated != nil && order.Status != model.OrderCancelled {
				refundBrick := order.Status != model.OrderLoading
				s.settleOrderFunds(updated, "管理员改状态取消", refundBrick)
			}
		}
		s.ReassignArrivedWorkers()
		_ = s.RefreshAllETA()
		s.notify()
	}
	return nil
}

// WorkerTasks 工人被派到的订单。scope=all 返回全部（含历史）；否则仅活动单（排队/爽约/已到达/装车中）
func (s *OrderService) WorkerTasks(workerID uint, scope string) ([]model.Order, error) {
	var orderIDs []uint
	s.db.Model(&model.OrderWorker{}).Where("worker_user_id = ?", workerID).Pluck("order_id", &orderIDs)
	if len(orderIDs) == 0 {
		return []model.Order{}, nil
	}
	q := s.db.Where("id IN ?", orderIDs)
	if scope != "all" {
		q = q.Where("status IN ?", []model.OrderStatus{model.OrderQueued, model.OrderNoshow, model.OrderArrived, model.OrderLoading})
	}
	var orders []model.Order
	err := q.Preload("Workers.Worker").Order("id desc").Find(&orders).Error
	return orders, err
}

func (s *OrderService) ProcessNoshow() error {
	grace := s.config.GetInt(model.ConfigGraceMinutes, 30)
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

	// 累计爽约时长（不立即扣款，订单完成或取消时统一结算）
	last := front.NoshowStartedAt
	if front.LastNoshowDeductAt != nil {
		last = front.LastNoshowDeductAt
	}
	elapsed := int(now.Sub(*last).Minutes())
	if elapsed >= 1 {
		nowCopy := now
		s.db.Model(&front).Updates(map[string]interface{}{
			"noshow_minutes":        gorm.Expr("noshow_minutes + ?", elapsed),
			"last_noshow_deduct_at": nowCopy,
		})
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
	// 排位规则：装车开始前（排队/爽约/已到达）保留原排名，开始装车后为 0
	pos := s.displayPosition(o)
	return map[string]interface{}{
		"id":                  o.ID,
		"order_no":            o.OrderNo,
		"phone":               o.Phone,
		"vehicle_image":       o.VehicleImage,
		"plate_no":            o.PlateNo,
		"driver_name":         o.DriverName,
		"brick_count":         o.BrickCount,
		"status":              o.Status,
		"queue_position":      pos,
		"queue_seq":           o.QueueSeq,
		"est_wait_minutes":    o.EstWaitMinutes,
		"suggest_depart_at":   o.SuggestDepartAt,
		"est_turn_at":         o.EstTurnAt,
		"est_loading_at":      o.EstLoadingAt,
		"est_loading_minutes": o.EstLoadingMinutes,
		"deposit_amount":      o.DepositAmount,
		"brick_amount":        o.BrickAmount,
		"deposit_remaining":   o.DepositRemaining,
		"travel_minutes":      o.TravelMinutes,
		"arrived_at":          o.ArrivedAt,
		"loading_started_at":  o.LoadingStartedAt,
		"completed_at":        o.CompletedAt,
		"workers":             o.Workers,
		"noshow_minutes":      o.NoshowMinutes,
		"user_id":             o.UserID,
		"created_at":          o.CreatedAt,
	}
}

// SanitizedQueueCard 队列公开卡片：仅暴露排名、砖数、预计时间，保护用户隐私
func (s *OrderService) SanitizedQueueCard(o *model.Order, mineUserID uint) map[string]interface{} {
	card := s.ToCard(o)
	return map[string]interface{}{
		"id":                 card["id"],
		"queue_position":     card["queue_position"],
		"brick_count":        card["brick_count"],
		"est_wait_minutes":   card["est_wait_minutes"],
		"est_turn_at":        card["est_turn_at"],
		"est_loading_at":     card["est_loading_at"],
		"loading_started_at": card["loading_started_at"],
		"status":             card["status"],
		"is_mine":            o.UserID == mineUserID,
	}
}

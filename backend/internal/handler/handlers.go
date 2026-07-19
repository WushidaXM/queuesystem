package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"queuesystem/backend/internal/config"
	"queuesystem/backend/internal/middleware"
	"queuesystem/backend/internal/model"
	"queuesystem/backend/internal/pkg/response"
	"queuesystem/backend/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]bool
}

func NewHub() *Hub {
	return &Hub{clients: make(map[*websocket.Conn]bool)}
}

func (h *Hub) Broadcast(data interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		_ = c.WriteJSON(data)
	}
}

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

type Handlers struct {
	cfg       *config.Config
	auth      *service.AuthService
	wallet    *service.WalletService
	order     *service.OrderService
	configSvc *service.ConfigService
	stats     *service.StatsService
	upload    *service.UploadService
	storage   *service.StorageService
	hub       *Hub
}

func NewHandlers(
	cfg *config.Config,
	auth *service.AuthService,
	wallet *service.WalletService,
	order *service.OrderService,
	configSvc *service.ConfigService,
	stats *service.StatsService,
	upload *service.UploadService,
	storage *service.StorageService,
	hub *Hub,
) *Handlers {
	return &Handlers{cfg: cfg, auth: auth, wallet: wallet, order: order, configSvc: configSvc, stats: stats, upload: upload, storage: storage, hub: hub}
}

func (h *Handlers) Register(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { response.OK(c, gin.H{"status": "ok"}) })
	r.Static("/uploads", h.cfg.UploadDir)

	api := r.Group("/api")
	{
		api.POST("/mp/login", h.MpLogin)
		api.POST("/admin/login", h.AdminLogin)
		api.POST("/screen/login", h.ScreenLogin)

		mp := api.Group("/mp", middleware.Auth(h.cfg, "mp"))
		{
			mp.GET("/me", h.MpMe)
			mp.GET("/queue", h.MpQueue)
			mp.GET("/config/public", h.PublicConfig)
			mp.POST("/bind-phone", h.BindPhone)
			mp.GET("/wallet", h.GetWallet)
			mp.GET("/wallet/ledgers", h.MyLedgers)
			mp.POST("/wallet/recharge", h.CreateRecharge)
			mp.POST("/wallet/recharge/confirm", h.ConfirmRecharge)
			mp.POST("/wallet/withdraw", h.Withdraw)
			mp.POST("/upload", h.Upload)
			mp.POST("/orders", h.CreateOrder)
			mp.GET("/orders", h.MyOrders)
			mp.GET("/orders/:id", h.GetOrder)
			mp.POST("/orders/:id/arrive", h.Arrive)
			mp.POST("/orders/:id/start-loading", h.StartLoading)
			mp.POST("/orders/:id/complete", h.CompleteOrder)
			mp.POST("/orders/:id/cancel", h.CancelOrder)
			mp.GET("/worker/tasks", h.WorkerTasks)
		}

		admin := api.Group("/admin", middleware.Auth(h.cfg, "admin"))
		{
			admin.POST("/verify-password", h.VerifyAdminPassword)
			admin.GET("/stats/dashboard", h.Dashboard)
			admin.GET("/stats/daily", h.DailyStats)
			admin.GET("/stats/range", h.StatsRange)
			admin.GET("/users", h.ListUsers)
			admin.POST("/users", h.AdminCreateUser)
			admin.POST("/users/worker", h.CreateWorker)
			admin.PUT("/users/:id", h.AdminUpdateUser)
			admin.DELETE("/users/:id", h.AdminDeleteUser)
			admin.PUT("/users/:id/role", h.SetUserRole)
			admin.PUT("/users/:id/status", h.SetUserStatus)
			admin.POST("/users/:id/recharge", h.AdminRecharge)
			admin.GET("/wallet/ledgers", h.AdminLedgers)
			admin.GET("/orders", h.AdminOrders)
			admin.GET("/orders/:id/fund-flow", h.OrderFundFlow)
			admin.GET("/orders/:id", h.GetOrder)
			admin.PUT("/orders/:id", h.AdminUpdateOrder)
			admin.POST("/orders/:id/assign", h.AssignWorkers)
			admin.POST("/orders/:id/cancel", h.AdminCancelOrder)
			admin.GET("/admins", h.ListAdmins)
			admin.POST("/admins", h.CreateAdmin)
			admin.DELETE("/admins/:id", h.DeleteAdmin)
			admin.PUT("/admins/:id/password", h.ResetAdminPassword)
			admin.GET("/config", h.GetConfig)
			admin.PUT("/config", h.UpdateConfig)
			admin.GET("/storage", h.StorageStatus)
			admin.POST("/storage/ack", h.StorageAck)
		}

		screen := api.Group("/screen", middleware.Auth(h.cfg, "screen"))
		{
			screen.GET("/queue", h.ScreenQueue)
		}
		api.GET("/screen/ws", middleware.Auth(h.cfg, "screen"), h.ScreenWS)
	}
}

func (h *Handlers) MpLogin(c *gin.Context) {
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	token, user, err := h.auth.WxLogin(req.Code)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"token": token, "user": user})
}

func (h *Handlers) AdminLogin(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	token, admin, err := h.auth.AdminLogin(req.Username, req.Password)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"token": token, "admin": admin})
}

func (h *Handlers) ScreenLogin(c *gin.Context) {
	var req struct {
		Passcode string `json:"passcode" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	token, err := h.auth.ScreenLogin(req.Passcode)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"token": token})
}

func (h *Handlers) MpQueue(c *gin.Context) {
	claims := middleware.GetClaims(c)
	queued, loading, err := h.order.QueueBoard()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	// 排队/装车队列脱敏：仅返回排名、砖数、预计时间
	qCards := make([]map[string]interface{}, 0, len(queued))
	for i := range queued {
		qCards = append(qCards, h.order.SanitizedQueueCard(&queued[i], claims.UserID))
	}
	lCards := make([]map[string]interface{}, 0, len(loading))
	mine := make([]map[string]interface{}, 0)
	for i := range loading {
		lCards = append(lCards, h.order.SanitizedQueueCard(&loading[i], claims.UserID))
		// 自己的装车订单返回完整信息
		if loading[i].UserID == claims.UserID {
			o, _ := h.order.GetByID(loading[i].ID)
			mine = append(mine, h.order.ToCard(o))
		}
	}
	response.OK(c, gin.H{"queued": qCards, "loading": lCards, "mine_loading": mine})
}

func (h *Handlers) Withdraw(c *gin.Context) {
	var req struct {
		Amount int64 `json:"amount" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	claims := middleware.GetClaims(c)
	if err := h.wallet.Withdraw(claims.UserID, req.Amount); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) VerifyAdminPassword(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	claims := middleware.GetClaims(c)
	if err := h.auth.VerifyAdminPassword(claims.UserID, req.Password); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) PublicConfig(c *gin.Context) {
	multiple, _ := h.configSvc.Get(model.ConfigBrickQtyMultiple)
	unitPrice, _ := h.configSvc.Get(model.ConfigBrickUnitPrice)
	depositFactor, _ := h.configSvc.Get(model.ConfigDepositFactor)
	defTravel, _ := h.configSvc.Get(model.ConfigDefaultTravelMinutes)
	requirePay, _ := h.configSvc.Get(model.ConfigRequireBrickPayment)
	response.OK(c, gin.H{
		"brick_qty_multiple":     multiple,
		"brick_unit_price":       unitPrice,
		"deposit_factor":         depositFactor,
		"default_travel_minutes": defTravel,
		"require_brick_payment":  requirePay == "true",
	})
}

func (h *Handlers) MpMe(c *gin.Context) {
	claims := middleware.GetClaims(c)
	user, err := h.auth.GetUser(claims.UserID)
	if err != nil {
		response.Fail(c, 404, "用户不存在")
		return
	}
	response.OK(c, user)
}

func (h *Handlers) BindPhone(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Name  string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	claims := middleware.GetClaims(c)
	user, err := h.auth.BindPhone(claims.UserID, req.Phone, req.Name)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, user)
}

func (h *Handlers) GetWallet(c *gin.Context) {
	claims := middleware.GetClaims(c)
	bal, err := h.wallet.GetBalance(claims.UserID)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"balance": bal, "balance_yuan": float64(bal) / 100})
}

func (h *Handlers) MyLedgers(c *gin.Context) {
	claims := middleware.GetClaims(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.wallet.ListLedgers(claims.UserID, page, size)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *Handlers) CreateRecharge(c *gin.Context) {
	var req struct {
		Amount int64 `json:"amount" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	claims := middleware.GetClaims(c)
	ro, params, err := h.wallet.CreateRecharge(claims.UserID, req.Amount)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"recharge_order": ro, "pay_params": params})
}

func (h *Handlers) ConfirmRecharge(c *gin.Context) {
	var req struct {
		OrderNo string `json:"order_no" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.wallet.ConfirmRechargeMock(req.OrderNo); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "请选择文件")
		return
	}
	path, err := h.upload.Save(file)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"path": path, "url": "/uploads/" + path})
}

func (h *Handlers) CreateOrder(c *gin.Context) {
	var req service.CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	claims := middleware.GetClaims(c)
	order, err := h.order.Create(claims.UserID, req)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, h.order.ToCard(order))
}

func (h *Handlers) MyOrders(c *gin.Context) {
	claims := middleware.GetClaims(c)
	orders, err := h.order.ListByUser(claims.UserID, c.Query("status"))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	cards := make([]map[string]interface{}, 0, len(orders))
	for i := range orders {
		o, _ := h.order.GetByID(orders[i].ID)
		cards = append(cards, h.order.ToCard(o))
	}
	response.OK(c, cards)
}

func (h *Handlers) GetOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	order, err := h.order.GetByID(uint(id))
	if err != nil {
		response.Fail(c, 404, "订单不存在")
		return
	}
	response.OK(c, h.order.ToCard(order))
}

func (h *Handlers) Arrive(c *gin.Context) {
	claims := middleware.GetClaims(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	order, err := h.order.MarkArrived(claims.UserID, uint(id))
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, h.order.ToCard(order))
}

func (h *Handlers) CompleteOrder(c *gin.Context) {
	claims := middleware.GetClaims(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	isWorker := claims.Role == "worker"
	order, err := h.order.CompleteLoadingWithNoshow(claims.UserID, uint(id), isWorker)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, h.order.ToCard(order))
}

func (h *Handlers) CancelOrder(c *gin.Context) {
	claims := middleware.GetClaims(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	order, err := h.order.GetByID(uint(id))
	if err != nil || order.UserID != claims.UserID {
		response.Forbidden(c, "无权操作")
		return
	}
	if err := h.order.Cancel(uint(id), "用户取消", false); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, gin.H{"ok": true})
}

// StartLoading 开始装车（工人或驾驶员触发 arrived -> loading）
func (h *Handlers) StartLoading(c *gin.Context) {
	claims := middleware.GetClaims(c)
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	isWorker := claims.Role == "worker"
	order, err := h.order.StartLoading(claims.UserID, uint(id), isWorker, false)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, h.order.ToCard(order))
}

func (h *Handlers) WorkerTasks(c *gin.Context) {
	claims := middleware.GetClaims(c)
	orders, err := h.order.WorkerTasks(claims.UserID, c.Query("scope"))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	cards := make([]map[string]interface{}, 0, len(orders))
	for i := range orders {
		cards = append(cards, h.order.ToCard(&orders[i]))
	}
	response.OK(c, cards)
}

func (h *Handlers) Dashboard(c *gin.Context) {
	st, err := h.stats.Dashboard()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, st)
}

func (h *Handlers) DailyStats(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	st, err := h.stats.DailyStats(days)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, st)
}

// StatsRange 按日期区间统计（start/end 格式 2006-01-02）
func (h *Handlers) StatsRange(c *gin.Context) {
	start, err1 := time.ParseInLocation("2006-01-02", c.Query("start"), time.Local)
	end, err2 := time.ParseInLocation("2006-01-02", c.Query("end"), time.Local)
	if err1 != nil || err2 != nil {
		response.BadRequest(c, "日期格式错误，应为 YYYY-MM-DD")
		return
	}
	st, err := h.stats.StatsRange(start, end)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, st)
}

func (h *Handlers) AdminCreateUser(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Name  string `json:"name"`
		Role  string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	user, err := h.auth.AdminCreateUser(req.Phone, req.Name, model.UserRole(req.Role))
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, user)
}

func (h *Handlers) AdminUpdateUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Phone  string `json:"phone"`
		Name   string `json:"name"`
		Role   string `json:"role"`
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.auth.AdminUpdateUser(uint(id), req.Phone, req.Name, req.Role, req.Status); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) AdminDeleteUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.auth.AdminDeleteUser(uint(id)); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	users, total, err := h.auth.ListUsers(c.Query("role"), page, size)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": users, "total": total})
}

func (h *Handlers) CreateWorker(c *gin.Context) {
	var req struct {
		Phone string `json:"phone" binding:"required"`
		Name  string `json:"name" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	user, err := h.auth.CreateWorker(req.Phone, req.Name)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, user)
}

func (h *Handlers) SetUserRole(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.auth.SetUserRole(uint(id), model.UserRole(req.Role)); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) SetUserStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.auth.SetUserStatus(uint(id), model.UserStatus(req.Status)); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) AdminRecharge(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Amount int64  `json:"amount" binding:"required"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.wallet.AdminRecharge(uint(id), req.Amount, req.Remark); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) AdminLedgers(c *gin.Context) {
	uid, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	list, total, err := h.wallet.AdminListLedgers(uint(uid), page, size)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": list, "total": total})
}

func (h *Handlers) AdminOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	orders, total, err := h.order.ListAll(c.Query("status"), c.Query("keyword"), page, size)
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	cards := make([]map[string]interface{}, 0, len(orders))
	for i := range orders {
		cards = append(cards, h.order.ToCard(&orders[i]))
	}
	response.OK(c, gin.H{"list": cards, "total": total})
}

func (h *Handlers) AdminUpdateOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.order.AdminUpdate(uint(id), req); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) AssignWorkers(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		WorkerIDs []uint `json:"worker_ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := h.order.AssignWorkers(uint(id), req.WorkerIDs); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) AdminCancelOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if err := h.order.Cancel(uint(id), req.Reason, true); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	h.BroadcastQueue()
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) GetConfig(c *gin.Context) {
	m, err := h.configSvc.Map()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, m)
}

func (h *Handlers) UpdateConfig(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims.Role != model.AdminRoleSuper {
		response.Forbidden(c, "仅超级管理员可修改系统配置")
		return
	}
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	for k, v := range req {
		if err := h.configSvc.Set(k, v); err != nil {
			response.Fail(c, 400, err.Error())
			return
		}
	}
	response.OK(c, gin.H{"ok": true})
}

// StorageStatus 服务器存储/内存占用与告警状态
func (h *Handlers) StorageStatus(c *gin.Context) {
	response.OK(c, h.storage.Status())
}

// StorageAck 前端弹出告警后回执，记录提醒时间用于节流
func (h *Handlers) StorageAck(c *gin.Context) {
	h.storage.AckAlert()
	response.OK(c, gin.H{"ok": true})
}

func (h *Handlers) ListAdmins(c *gin.Context) {
	admins, err := h.auth.ListAdmins()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	response.OK(c, gin.H{"list": admins})
}

func (h *Handlers) CreateAdmin(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims.Role != model.AdminRoleSuper {
		response.Forbidden(c, "仅超级管理员可创建管理员账号")
		return
	}
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Name     string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	admin, err := h.auth.CreateAdmin(req.Username, req.Password, req.Name)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, admin)
}

func (h *Handlers) DeleteAdmin(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims.Role != model.AdminRoleSuper {
		response.Forbidden(c, "仅超级管理员可删除管理员账号")
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if err := h.auth.DeleteAdmin(uint(id)); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ResetAdminPassword 超级管理员重置任意管理员（含自己）的密码
func (h *Handlers) ResetAdminPassword(c *gin.Context) {
	claims := middleware.GetClaims(c)
	if claims.Role != model.AdminRoleSuper {
		response.Forbidden(c, "仅超级管理员可修改管理员密码")
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if len(req.Password) < 6 {
		response.BadRequest(c, "密码至少 6 位")
		return
	}
	if err := h.auth.ResetAdminPassword(uint(id), req.Password); err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// OrderFundFlow 某订单的详细信息 + 全部相关资金流水
func (h *Handlers) OrderFundFlow(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	order, err := h.order.GetByID(uint(id))
	if err != nil {
		response.Fail(c, 404, "订单不存在")
		return
	}
	ledgers, err := h.wallet.ListLedgersByOrder(uint(id))
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	userName := ""
	userPhone := ""
	if order.User != nil {
		userName = order.User.Name
		userPhone = order.User.Phone
	}
	type flowItem struct {
		ID            uint      `json:"id"`
		Type          string    `json:"type"`
		Amount        int64     `json:"amount"`
		BalanceAfter  int64     `json:"balance_after"`
		Remark        string    `json:"remark"`
		CreatedAt     time.Time `json:"created_at"`
		FromAccount   string    `json:"from_account"`
		ToAccount     string    `json:"to_account"`
		DirectionText string    `json:"direction_text"`
	}
	account := fmt.Sprintf("用户钱包(ID:%d %s %s)", order.UserID, userName, userPhone)
	flows := make([]flowItem, 0, len(ledgers))
	for _, l := range ledgers {
		item := flowItem{
			ID: l.ID, Type: string(l.Type), Amount: l.Amount,
			BalanceAfter: l.Balance, Remark: l.Remark, CreatedAt: l.CreatedAt,
		}
		if l.Amount >= 0 {
			item.FromAccount = "系统账户"
			item.ToAccount = account
			item.DirectionText = "系统账户 → " + account
		} else {
			item.FromAccount = account
			item.ToAccount = "系统账户"
			item.DirectionText = account + " → 系统账户"
		}
		flows = append(flows, item)
	}
	response.OK(c, gin.H{
		"order":   h.order.ToCard(order),
		"user":    gin.H{"id": order.UserID, "name": userName, "phone": userPhone},
		"ledgers": flows,
	})
}

func (h *Handlers) ScreenQueue(c *gin.Context) {
	queued, loading, err := h.order.QueueBoard()
	if err != nil {
		response.ServerError(c, err.Error())
		return
	}
	qCards := make([]map[string]interface{}, 0, len(queued))
	for i := range queued {
		o, _ := h.order.GetByID(queued[i].ID)
		qCards = append(qCards, h.order.ToCard(o))
	}
	lCards := make([]map[string]interface{}, 0, len(loading))
	for i := range loading {
		lCards = append(lCards, h.order.ToCard(&loading[i]))
	}
	response.OK(c, gin.H{"queued": qCards, "loading": lCards})
}

func (h *Handlers) ScreenWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	h.hub.mu.Lock()
	h.hub.clients[conn] = true
	h.hub.mu.Unlock()
	defer func() {
		h.hub.mu.Lock()
		delete(h.hub.clients, conn)
		h.hub.mu.Unlock()
		conn.Close()
	}()
	h.sendQueue(conn)
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (h *Handlers) sendQueue(conn *websocket.Conn) {
	queued, loading, _ := h.order.QueueBoard()
	qCards := make([]map[string]interface{}, 0, len(queued))
	for i := range queued {
		o, _ := h.order.GetByID(queued[i].ID)
		qCards = append(qCards, h.order.ToCard(o))
	}
	lCards := make([]map[string]interface{}, 0, len(loading))
	for i := range loading {
		lCards = append(lCards, h.order.ToCard(&loading[i]))
	}
	_ = conn.WriteJSON(gin.H{"type": "queue_update", "queued": qCards, "loading": lCards})
}

func (h *Handlers) BroadcastQueue() {
	queued, loading, _ := h.order.QueueBoard()
	qCards := make([]map[string]interface{}, 0, len(queued))
	for i := range queued {
		o, _ := h.order.GetByID(queued[i].ID)
		qCards = append(qCards, h.order.ToCard(o))
	}
	lCards := make([]map[string]interface{}, 0, len(loading))
	for i := range loading {
		lCards = append(lCards, h.order.ToCard(&loading[i]))
	}
	h.hub.Broadcast(gin.H{"type": "queue_update", "queued": qCards, "loading": lCards})
}

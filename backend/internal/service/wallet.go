package service

import (
	"errors"
	"fmt"
	"time"

	"queuesystem/backend/internal/model"
	"queuesystem/backend/internal/wx"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WalletService struct {
	db       *gorm.DB
	payment  wx.PaymentProvider
	devMode  bool
}

func NewWalletService(db *gorm.DB, payment wx.PaymentProvider, devMode bool) *WalletService {
	return &WalletService{db: db, payment: payment, devMode: devMode}
}

func (s *WalletService) GetBalance(userID uint) (int64, error) {
	var w model.Wallet
	if err := s.db.Where("user_id = ?", userID).First(&w).Error; err != nil {
		return 0, err
	}
	return w.Balance, nil
}

func (s *WalletService) ensureWallet(tx *gorm.DB, userID uint) (*model.Wallet, error) {
	var w model.Wallet
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID).First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		w = model.Wallet{UserID: userID}
		if err := tx.Create(&w).Error; err != nil {
			return nil, err
		}
		return &w, nil
	}
	return &w, err
}

func (s *WalletService) addLedger(tx *gorm.DB, userID uint, typ model.LedgerType, amount int64, orderID *uint, remark string) error {
	w, err := s.ensureWallet(tx, userID)
	if err != nil {
		return err
	}
	w.Balance += amount
	if w.Balance < 0 {
		return errors.New("余额不足")
	}
	if err := tx.Save(w).Error; err != nil {
		return err
	}
	return tx.Create(&model.WalletLedger{
		UserID:  userID,
		Type:    typ,
		Amount:  amount,
		Balance: w.Balance,
		OrderID: orderID,
		Remark:  remark,
	}).Error
}

func (s *WalletService) AdminRecharge(userID uint, amount int64, remark string) error {
	if amount <= 0 {
		return errors.New("充值金额须大于0")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.addLedger(tx, userID, model.LedgerRechargeAdmin, amount, nil, remark)
	})
}

func (s *WalletService) CreateRecharge(userID uint, amount int64) (*model.RechargeOrder, map[string]string, error) {
	if amount <= 0 {
		return nil, nil, errors.New("充值金额须大于0")
	}
	orderNo := "R" + time.Now().Format("20060102150405") + uuid.NewString()[:6]
	prepayID, params, err := s.payment.CreateRecharge(userID, amount, orderNo)
	if err != nil {
		return nil, nil, err
	}
	ro := &model.RechargeOrder{
		OrderNo:  orderNo,
		UserID:   userID,
		Amount:   amount,
		Status:   model.RechargePending,
		PrepayID: prepayID,
	}
	if err := s.db.Create(ro).Error; err != nil {
		return nil, nil, err
	}
	return ro, params, nil
}

func (s *WalletService) ConfirmRechargeMock(orderNo string) error {
	if !s.devMode {
		return errors.New("仅开发模式可用")
	}
	return s.completeRecharge(orderNo, "mock_txn_"+uuid.NewString()[:8])
}

func (s *WalletService) completeRecharge(orderNo, txnID string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var ro model.RechargeOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_no = ?", orderNo).First(&ro).Error; err != nil {
			return err
		}
		if ro.Status == model.RechargePaid {
			return nil
		}
		if ro.Status != model.RechargePending {
			return errors.New("充值单状态异常")
		}
		now := time.Now()
		ro.Status = model.RechargePaid
		ro.WxTxnID = txnID
		ro.PaidAt = &now
		if err := tx.Save(&ro).Error; err != nil {
			return err
		}
		return s.addLedger(tx, ro.UserID, model.LedgerRechargeWX, ro.Amount, nil, fmt.Sprintf("微信充值 %s", orderNo))
	})
}

// Withdraw 提现到微信零钱（当前为开发模式模拟，直接减余额并记流水）
func (s *WalletService) Withdraw(userID uint, amount int64) error {
	if amount <= 0 {
		return errors.New("提现金额须大于0")
	}
	remark := "提现到微信零钱"
	if s.devMode {
		remark += "（开发模式模拟）"
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.addLedger(tx, userID, model.LedgerWithdrawWX, -amount, nil, remark)
	})
}

func (s *WalletService) Deduct(userID uint, amount int64, orderID uint, typ model.LedgerType, remark string) error {
	if amount <= 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.DeductTx(tx, userID, amount, orderID, typ, remark)
	})
}

func (s *WalletService) DeductTx(tx *gorm.DB, userID uint, amount int64, orderID uint, typ model.LedgerType, remark string) error {
	if amount <= 0 {
		return nil
	}
	return s.addLedger(tx, userID, typ, -amount, &orderID, remark)
}

func (s *WalletService) Refund(userID uint, amount int64, orderID uint, typ model.LedgerType, remark string) error {
	if amount <= 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return s.addLedger(tx, userID, typ, amount, &orderID, remark)
	})
}

func (s *WalletService) ListLedgers(userID uint, page, size int) ([]model.WalletLedger, int64, error) {
	q := s.db.Model(&model.WalletLedger{}).Where("user_id = ?", userID)
	var total int64
	q.Count(&total)
	var list []model.WalletLedger
	err := q.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, total, err
}

func (s *WalletService) AdminListLedgers(userID uint, page, size int) ([]model.WalletLedger, int64, error) {
	q := s.db.Model(&model.WalletLedger{})
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	var total int64
	q.Count(&total)
	var list []model.WalletLedger
	err := q.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&list).Error
	return list, total, err
}

// ListLedgersByOrder 某订单相关的全部资金流水（按时间正序）
func (s *WalletService) ListLedgersByOrder(orderID uint) ([]model.WalletLedger, error) {
	var list []model.WalletLedger
	err := s.db.Where("order_id = ?", orderID).Order("id asc").Find(&list).Error
	return list, err
}

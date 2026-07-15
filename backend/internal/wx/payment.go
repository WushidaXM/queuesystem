package wx

import (
	"errors"
	"fmt"
	"time"

	"queuesystem/backend/internal/config"

	"github.com/google/uuid"
)

// PaymentProvider abstracts WeChat pay for recharge.
type PaymentProvider interface {
	CreateRecharge(userID uint, amount int64, orderNo string) (prepayID string, payParams map[string]string, err error)
	VerifyNotify(body []byte) (orderNo string, txnID string, err error)
}

type MockPayment struct{}

func NewPaymentProvider(cfg *config.Config) PaymentProvider {
	if cfg.DevMode || cfg.WxMchID == "" {
		return &MockPayment{}
	}
	return &MockPayment{} // real impl placeholder
}

func (m *MockPayment) CreateRecharge(userID uint, amount int64, orderNo string) (string, map[string]string, error) {
	prepayID := "mock_" + uuid.NewString()
	return prepayID, map[string]string{
		"timeStamp": fmt.Sprintf("%d", time.Now().Unix()),
		"nonceStr":  uuid.NewString()[:16],
		"package":   "prepay_id=" + prepayID,
		"signType":  "RSA",
		"paySign":   "mock_sign",
		"mock":      "true",
	}, nil
}

func (m *MockPayment) VerifyNotify(body []byte) (string, string, error) {
	return "", "", errors.New("mock payment: use confirm endpoint in dev mode")
}

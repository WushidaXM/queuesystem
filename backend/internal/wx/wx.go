package wx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"queuesystem/backend/internal/config"
)

type SessionResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func Code2Session(cfg *config.Config, code string) (*SessionResp, error) {
	if cfg.DevMode && (code == "dev_test" || code == "dev_worker") {
		openid := "dev_driver_openid"
		if code == "dev_worker" {
			openid = "dev_worker_openid"
		}
		return &SessionResp{OpenID: openid, SessionKey: "dev"}, nil
	}
	if cfg.WxAppID == "" || cfg.WxAppSecret == "" {
		return nil, errors.New("微信配置未设置")
	}
	u := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		url.QueryEscape(cfg.WxAppID),
		url.QueryEscape(cfg.WxAppSecret),
		url.QueryEscape(code),
	)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out SessionResp
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	if out.ErrCode != 0 {
		return nil, fmt.Errorf("wx error: %s", out.ErrMsg)
	}
	return &out, nil
}

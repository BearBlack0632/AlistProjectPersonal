package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WeChatClient handles communication with the WeChat Mini Program API.
type WeChatClient struct {
	AppID     string
	AppSecret string
	HTTP      *http.Client
}

// NewWeChatClient creates a new WeChat API client.
func NewWeChatClient(appID, appSecret string) *WeChatClient {
	return &WeChatClient{
		AppID:     appID,
		AppSecret: appSecret,
		HTTP:      &http.Client{Timeout: 10 * time.Second},
	}
}

// Code2SessionResult is the response from WeChat's jscode2session API.
type Code2SessionResult struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// Code2Session exchanges a wx.login() code for an openid and session_key.
// API doc: https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html
func (c *WeChatClient) Code2Session(code string) (*Code2SessionResult, error) {
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		c.AppID, c.AppSecret, code,
	)

	resp, err := c.HTTP.Get(url)
	if err != nil {
		return nil, fmt.Errorf("wechat code2session request failed: %w", err)
	}
	defer resp.Body.Close()

	var result Code2SessionResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("wechat code2session decode failed: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("wechat code2session error: %d %s", result.ErrCode, result.ErrMsg)
	}

	if result.OpenID == "" {
		return nil, fmt.Errorf("wechat code2session returned empty openid")
	}

	return &result, nil
}

// IsConfigured returns true if the WeChat client has valid credentials.
func (c *WeChatClient) IsConfigured() bool {
	return c.AppID != "" && c.AppSecret != ""
}

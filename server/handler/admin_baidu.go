package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"alist-gateway/config"
	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

const (
	baiduTokenURL = "https://openapi.baidu.com/oauth/2.0/token"
	baiduAuthURL  = "https://openapi.baidu.com/oauth/2.0/authorize"
)

type AdminBaiduHandler struct {
	alistClient *service.AlistClient
	cfg         *config.Config
}

func NewAdminBaiduHandler(alistClient *service.AlistClient, cfg *config.Config) *AdminBaiduHandler {
	return &AdminBaiduHandler{alistClient: alistClient, cfg: cfg}
}

// callbackURL returns the fixed OAuth callback URL for this application.
// The redirect_uri must match exactly what is configured in the Baidu developer console.
func (h *AdminBaiduHandler) callbackURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/api/admin/baidu/callback", scheme, c.Request.Host)
}

// Auth returns the Baidu OAuth authorization URL for the frontend to open
func (h *AdminBaiduHandler) Auth(c *gin.Context) {
	callbackURL := h.callbackURL(c)

	authURL := fmt.Sprintf(
		"%s?response_type=code&client_id=%s&redirect_uri=%s&scope=basic+netdisk",
		baiduAuthURL,
		h.cfg.BaiduClientID,
		url.QueryEscape(callbackURL),
	)

	middleware.RespondSuccess(c, gin.H{"url": authURL})
}

// Callback handles the Baidu OAuth callback:
// - GET: serves an HTML page that extracts the code and posts it to the parent window
// - POST: exchanges the authorization code for a refresh_token and configures Alist storage
func (h *AdminBaiduHandler) Callback(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		code := c.Query("code")
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(fmt.Sprintf(baiduCallbackHTML, code)))
		return
	}

	// POST: exchange code for refresh_token
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, "missing authorization code")
		return
	}

	callbackURL := h.callbackURL(c)
	refreshToken, err := h.exchangeBaiduCode(req.Code, callbackURL)
	if err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to exchange authorization code")
		return
	}

	// Auto-create or update Alist BaiduNetdisk storage
	if err := h.ensureBaiduStorage(refreshToken); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to configure storage")
		return
	}

	middleware.RespondSuccess(c, gin.H{
		"message": "百度网盘授权成功，存储已自动配置",
	})
}

// exchangeBaiduCode exchanges an authorization code for a refresh_token
func (h *AdminBaiduHandler) exchangeBaiduCode(code string, redirectURI string) (string, error) {
	resp, err := http.PostForm(baiduTokenURL, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {h.cfg.BaiduClientID},
		"client_secret": {h.cfg.BaiduClientSecret},
		"redirect_uri":  {redirectURI},
	})
	if err != nil {
		return "", fmt.Errorf("failed to call Baidu token API: %v", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		RefreshToken     string `json:"refresh_token"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to parse Baidu response: %v", err)
	}
	if result.Error != "" {
		return "", fmt.Errorf("Baidu OAuth error: %s - %s", result.Error, result.ErrorDescription)
	}
	if result.RefreshToken == "" {
		return "", fmt.Errorf("Baidu did not return a refresh_token")
	}
	return result.RefreshToken, nil
}

// ensureBaiduStorage creates or updates the BaiduNetdisk storage in Alist
func (h *AdminBaiduHandler) ensureBaiduStorage(refreshToken string) error {
	addition := map[string]interface{}{
		"refresh_token":          refreshToken,
		"root_folder_path":       "/",
		"order_by":               "name",
		"order_direction":        "asc",
		"download_api":           "official",
		"client_id":              h.cfg.BaiduClientID,
		"client_secret":          h.cfg.BaiduClientSecret,
		"custom_crack_ua":        "netdisk",
		"AccessToken":            "",
		"upload_thread":          "3",
		"upload_api":             "",
		"use_dynamic_upload_api": true,
		"custom_upload_part_size":  0,
		"low_bandwith_upload_mode": false,
		"only_list_video_file":     false,
	}
	additionJSON, _ := json.Marshal(addition)

	storage := map[string]interface{}{
		"mount_path":      "/baidu",
		"driver":          "BaiduNetdisk",
		"addition":        string(additionJSON),
		"order_by":        "name",
		"order_direction": "asc",
		"web_proxy":       false,
		"webdav_policy":   "302_redirect",
	}
	body, _ := json.Marshal(storage)

	// Try to create first
	resp, err := h.alistClient.ProxyRequest("POST", "/api/admin/storage/create", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create storage: %v", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var respObj struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	json.Unmarshal(data, &respObj)

	if respObj.Code == 200 {
		return nil
	}

	// If already created but init failed, try update
	var existingID float64
	if respObj.Data != nil {
		var d struct {
			ID float64 `json:"id"`
		}
		if json.Unmarshal(respObj.Data, &d) == nil {
			existingID = d.ID
		}
	}
	if existingID > 0 {
		storage["id"] = int(existingID)
		body, _ = json.Marshal(storage)
		resp2, err := h.alistClient.ProxyRequest("POST", "/api/admin/storage/update", bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("failed to update storage: %v", err)
		}
		defer resp2.Body.Close()
		data2, _ := io.ReadAll(resp2.Body)
		if strings.Contains(string(data2), `"code":200`) {
			return nil
		}
		return fmt.Errorf("failed to update storage: %s", string(data2))
	}

	return fmt.Errorf("failed to create storage: %s", respObj.Message)
}

const baiduCallbackHTML = `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>百度网盘授权</title></head>
<body>
<script>
(function(){
	var code = '%s';
	if (!code) {
		var params = new URLSearchParams(window.location.search);
		code = params.get('code');
	}
	if (code && window.opener) {
		window.opener.postMessage({type:'baidu_oauth_callback', code:code}, '*');
		document.body.innerHTML = '<h2 style="text-align:center;margin-top:40px;color:#333">授权成功！请关闭此窗口</h2>';
		setTimeout(function(){ window.close(); }, 2000);
	} else if (code) {
		document.body.innerHTML = '<h2 style="text-align:center;margin-top:40px;color:#333">授权码: ' + code + '</h2><p style="text-align:center;color:#666">请复制此授权码并关闭窗口</p>';
	} else {
		document.body.innerHTML = '<h2 style="text-align:center;margin-top:40px;color:red">授权失败，请重试</h2>';
	}
})();
</script>
</body>
</html>`

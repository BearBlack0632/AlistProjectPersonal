package handler

import (
	"fmt"
	"net/http"
	"time"

	"alist-gateway/config"
	"alist-gateway/database"
	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

type AdminMonitorHandler struct {
	cfg           *config.Config
	alistClient   *service.AlistClient
	tunnelManager *service.TunnelManager
}

func NewAdminMonitorHandler(cfg *config.Config, alistClient *service.AlistClient, tunnelManager *service.TunnelManager) *AdminMonitorHandler {
	return &AdminMonitorHandler{cfg: cfg, alistClient: alistClient, tunnelManager: tunnelManager}
}

// ServiceStatus returns the health status of all backend services.
func (h *AdminMonitorHandler) ServiceStatus(c *gin.Context) {
	// 1. Gateway self status
	gatewayStatus := "online"
	gatewayLatency := int64(0)

	// 2. Alist connectivity check
	alistStatus := "offline"
	alistLatency := int64(0)
	alistMsg := ""
	start := time.Now()
	_, err := h.alistClient.ProxyRequest("GET", "/api/public/settings", nil)
	alistLatency = time.Since(start).Milliseconds()
	if err != nil {
		alistMsg = err.Error()
	} else {
		alistStatus = "online"
	}

	// 3. Database status
	dbStatus := "online"
	dbMsg := ""
	if database.Store == nil {
		dbStatus = "offline"
		dbMsg = "database store not initialized"
	}

	// 4. Uptime (approximate from process start)
	uptime := formatUptime(time.Since(startTime))

	middleware.RespondSuccess(c, gin.H{
		"gateway": gin.H{
			"status":  gatewayStatus,
			"latency": gatewayLatency,
			"port":    h.cfg.ServerPort,
		},
		"alist": gin.H{
			"status":  alistStatus,
			"latency": alistLatency,
			"url":     h.cfg.AlistURL,
			"message": alistMsg,
		},
		"database": gin.H{
			"status":  dbStatus,
			"message": dbMsg,
		},
		"uptime": uptime,
	})
}

// TunnelInfo returns the current tunnel/domain configuration.
func (h *AdminMonitorHandler) TunnelInfo(c *gin.Context) {
	settings := database.Store.Settings.ListSettings()
	tunnelSettings := map[string]string{
		"tunnel_url":      "",
		"tunnel_provider":  "",
		"tunnel_subdomain": "",
		"tunnel_status":    "unknown",
	}
	for _, s := range settings {
		if _, ok := tunnelSettings[s.Key]; ok {
			tunnelSettings[s.Key] = s.Value
		}
	}
	middleware.RespondSuccess(c, tunnelSettings)
}

// UpdateTunnel updates tunnel/domain configuration.
func (h *AdminMonitorHandler) UpdateTunnel(c *gin.Context) {
	var req struct {
		TunnelURL      string `json:"tunnel_url"`
		TunnelProvider  string `json:"tunnel_provider"`
		TunnelSubdomain string `json:"tunnel_subdomain"`
		TunnelStatus    string `json:"tunnel_status"`
	}
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	updates := map[string]string{
		"tunnel_url":       req.TunnelURL,
		"tunnel_provider":   req.TunnelProvider,
		"tunnel_subdomain": req.TunnelSubdomain,
		"tunnel_status":    req.TunnelStatus,
	}
	for key, val := range updates {
		if err := database.Store.Settings.SetByKey(key, val); err != nil {
			middleware.RespondError(c, http.StatusInternalServerError, fmt.Sprintf("failed to update %s", key))
			return
		}
	}

	middleware.RespondSuccess(c, gin.H{"message": "tunnel settings updated"})
}

// TunnelStatus returns the current cloudflared tunnel status.
func (h *AdminMonitorHandler) TunnelStatus(c *gin.Context) {
	running, url := h.tunnelManager.Status()
	status := "stopped"
	if running {
		status = "running"
	}

	// Read auto-start preference
	autoStart := false
	if s, err := database.Store.Settings.GetByKey("tunnel_auto_start"); err == nil && s.Value == "true" {
		autoStart = true
	}

	middleware.RespondSuccess(c, gin.H{
		"running":       running,
		"status":        status,
		"tunnel_url":    url,
		"auto_start":    autoStart,
	})
}

// StartTunnel starts the cloudflared tunnel targeting the frontend dev server.
func (h *AdminMonitorHandler) StartTunnel(c *gin.Context) {
	port := h.cfg.TunnelTargetPort
	if err := h.tunnelManager.Start(port); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	middleware.RespondSuccess(c, gin.H{"message": "tunnel starting"})
}

// StopTunnel stops the cloudflared tunnel.
func (h *AdminMonitorHandler) StopTunnel(c *gin.Context) {
	if err := h.tunnelManager.Stop(); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}
	middleware.RespondSuccess(c, gin.H{"message": "tunnel stopped"})
}

// SetTunnelAutoStart sets whether the tunnel should auto-start on server boot.
func (h *AdminMonitorHandler) SetTunnelAutoStart(c *gin.Context) {
	var req struct {
		AutoStart bool `json:"auto_start"`
	}
	if err := middleware.BindJSON(c, &req); err != nil {
		middleware.RespondError(c, http.StatusBadRequest, err.Error())
		return
	}

	val := "false"
	if req.AutoStart {
		val = "true"
	}
	if err := database.Store.Settings.SetByKey("tunnel_auto_start", val); err != nil {
		middleware.RespondError(c, http.StatusInternalServerError, "failed to update auto_start setting")
		return
	}

	middleware.RespondSuccess(c, gin.H{"auto_start": req.AutoStart})
}

// RecentAccess returns recent access records for monitoring.
func (h *AdminMonitorHandler) RecentAccess(c *gin.Context) {
	logs := database.Store.AccessLogs.List()
	total := len(logs)

	// Count today's accesses
	todayStr := time.Now().Format("2006-01-02")
	todayCount := 0
	uniqueIPs := make(map[string]bool)
	for _, l := range logs {
		if len(l["created_at"]) >= 10 && l["created_at"][:10] == todayStr {
			todayCount++
		}
		if l["ip_address"] != "" {
			uniqueIPs[l["ip_address"]] = true
		}
	}

	middleware.RespondSuccess(c, gin.H{
		"total_accesses": total,
		"today_accesses": todayCount,
		"unique_ips":     len(uniqueIPs),
	})
}

var startTime = time.Now()

func formatUptime(d time.Duration) string {
	days := int(d.Hours()) / 24
	hours := int(d.Hours()) % 24
	mins := int(d.Minutes()) % 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, mins)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

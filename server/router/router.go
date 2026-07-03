package router

import (
	"net/http"

	"alist-gateway/config"
	"alist-gateway/handler"
	"alist-gateway/middleware"
	"alist-gateway/service"

	"github.com/gin-gonic/gin"
)

// Setup creates and configures the Gin engine with all routes and middleware
func Setup(cfg *config.Config, authService *service.AuthService, alistClient *service.AlistClient,
	accountLockout *middleware.AccountLockout, ipBlockList *middleware.IPBlockList, tunnelManager *service.TunnelManager) *gin.Engine {

	r := gin.Default()

	// Global middleware chain (order matters)
	// NOTE: gzip is intentionally omitted — it would buffer streaming file
	// proxy responses and break video Range requests. Compression is handled
	// by the reverse proxy (nginx / Cloudflare) in production.
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.RequestID())
	r.Use(middleware.RequestBodyLimit(cfg.MaxBodySize))
	r.Use(middleware.CORS(cfg.AllowedOrigins))
	r.Use(middleware.RateLimit())
	r.Use(ipBlockList.IPBlockMiddleware())
	r.Use(middleware.AuditLog())

	// Health check
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService, accountLockout, ipBlockList)
	adminUserHandler := handler.NewAdminUserHandler()
	adminFolderHandler := handler.NewAdminFolderHandler(alistClient)
	adminCodeHandler := handler.NewAdminCodeHandler()
	accessHandler := handler.NewAccessHandler()
	adminPermissionHandler := handler.NewAdminPermissionHandler(accessHandler)
	adminStatsHandler := handler.NewAdminStatsHandler()
	adminStorageHandler := handler.NewAdminStorageHandler(alistClient)
	adminBaiduHandler := handler.NewAdminBaiduHandler(alistClient, cfg)
	adminFileHandler := handler.NewAdminFileHandler(alistClient)
	adminSettingHandler := handler.NewAdminSettingHandler()
	adminMonitorHandler := handler.NewAdminMonitorHandler(cfg, alistClient, tunnelManager)
	filesHandler := handler.NewFilesHandler(alistClient, accessHandler)
	userHandler := handler.NewUserHandler()

	// Auth routes (public + rate limited)
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", middleware.AuthRateLimit(), authHandler.Login)
		auth.POST("/register", middleware.RegisterRateLimit(), authHandler.Register)
	}

	// Auth routes (authenticated)
	authAuth := r.Group("/api/auth")
	authAuth.Use(middleware.AuthMiddleware(authService))
	{
		authAuth.POST("/logout", authHandler.Logout)
		authAuth.GET("/me", authHandler.Me)
		authAuth.POST("/refresh", authHandler.Refresh)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(authService), middleware.AdminRequired())
	{
		// User management
		admin.GET("/users", adminUserHandler.List)
		admin.POST("/users", adminUserHandler.Create)
		admin.PUT("/users/:id", adminUserHandler.Update)
		admin.DELETE("/users/:id", adminUserHandler.Delete)
		admin.GET("/users/:id/permissions", adminUserHandler.Permissions)
		admin.GET("/users/:id/logs", adminUserHandler.Logs)
		admin.GET("/users/:id/folder-access", adminUserHandler.FolderAccess)

		// Folder management
		admin.GET("/folders", adminFolderHandler.List)
		admin.POST("/folders", adminFolderHandler.Create)
		admin.PUT("/folders/:id", adminFolderHandler.Update)
		admin.DELETE("/folders/:id", adminFolderHandler.Delete)
		admin.GET("/folders/:id/visibility", adminFolderHandler.GetVisibility)
		admin.PUT("/folders/:id/visibility", adminFolderHandler.SetVisibility)
		admin.GET("/folders/:id/files", adminFolderHandler.Files)

		// Access code management
		admin.GET("/codes", adminCodeHandler.List)
		admin.POST("/codes", adminCodeHandler.Create)
		admin.PUT("/codes/:id", adminCodeHandler.Update)
		admin.DELETE("/codes/:id", adminCodeHandler.Delete)
		admin.GET("/codes/:id/stats", adminCodeHandler.Stats)

		// Permission management
		admin.POST("/permissions", adminPermissionHandler.Create)
		admin.PUT("/permissions/:id", adminPermissionHandler.Update)
		admin.DELETE("/permissions/:id", adminPermissionHandler.Delete)

		// Stats & logs
		admin.GET("/stats/overview", adminStatsHandler.Overview)
		admin.GET("/stats/users/:id", adminStatsHandler.UserStats)
		admin.GET("/stats/folders/:id", adminStatsHandler.FolderStats)
		admin.GET("/logs", adminStatsHandler.Logs)

		// Storage management (proxy to Alist)
		admin.GET("/storages", adminStorageHandler.List)
		admin.POST("/storages", adminStorageHandler.Create)
		admin.PUT("/storages/:id", adminStorageHandler.Update)
		admin.DELETE("/storages/:id", adminStorageHandler.Delete)

		// Baidu Netdisk OAuth
		admin.GET("/baidu/auth", adminBaiduHandler.Auth)
		admin.Any("/baidu/callback", adminBaiduHandler.Callback)

		// File management (proxy to Alist)
		admin.POST("/files/upload", adminFileHandler.Upload)
		admin.DELETE("/files", adminFileHandler.Delete)

		// Settings
		admin.GET("/settings", adminSettingHandler.List)
		admin.PUT("/settings", adminSettingHandler.Update)

		// Monitor
		admin.GET("/monitor/services", adminMonitorHandler.ServiceStatus)
		admin.GET("/monitor/tunnel", adminMonitorHandler.TunnelInfo)
		admin.PUT("/monitor/tunnel", adminMonitorHandler.UpdateTunnel)
		admin.GET("/monitor/access", adminMonitorHandler.RecentAccess)
		admin.POST("/monitor/tunnel/start", adminMonitorHandler.StartTunnel)
		admin.POST("/monitor/tunnel/stop", adminMonitorHandler.StopTunnel)
		admin.GET("/monitor/tunnel/status", adminMonitorHandler.TunnelStatus)
	}

	// Access routes (public + authenticated)
	access := r.Group("/api/access")
	access.Use(middleware.OptionalAuth(authService))
	{
		access.POST("/unlock", accessHandler.Unlock)
	}

	// Public appearance settings (authenticated, any role)
	appearance := r.Group("/api/appearance")
	appearance.Use(middleware.AuthMiddleware(authService))
	{
		appearance.GET("", adminSettingHandler.PublicAppearance)
	}

	// File routes (authenticated)
	files := r.Group("/api/files")
	files.Use(middleware.AuthMiddleware(authService))
	{
		files.GET("/list", filesHandler.List)
		files.GET("/info", filesHandler.Info)
		files.GET("/download", filesHandler.Download)
		files.GET("/preview", filesHandler.Preview)
		files.GET("/proxy", filesHandler.Proxy)
	}

	// User routes (authenticated + sensitive rate limit)
	user := r.Group("/api/user")
	user.Use(middleware.AuthMiddleware(authService), middleware.SensitiveRateLimit())
	{
		user.PUT("/profile", userHandler.UpdateProfile)
		user.PUT("/password", userHandler.ChangePassword)
		user.GET("/logs", userHandler.MyLogs)
		user.GET("/access-codes", userHandler.MyAccessCodes)
	}

	return r
}

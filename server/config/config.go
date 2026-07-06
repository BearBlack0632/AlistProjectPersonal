package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServerPort     string
	AlistURL       string
	AlistToken     string
	AlistAdminPass string
	JWTSecret      string
	JWTExpiryHours int
	DBDsn          string
	AdminUsername   string
	AdminPassword  string

	// Baidu OAuth
	BaiduClientID     string
	BaiduClientSecret string

	// WeChat Mini Program
	WxAppID     string
	WxAppSecret string

	// Tunnel target (frontend dev server port)
	TunnelTargetPort string

	// Static frontend files directory (empty = disabled)
	StaticDir string

	// Password encryption key (AES-256, 64 hex chars)
	PasswordEncryptKey string

	// Security settings
	AllowedOrigins   []string
	MaxBodySize      int64
	LockoutThreshold int
	LockoutDuration  time.Duration
	IPBlockThreshold int
	IPBlockWindow    time.Duration
	IPBlockDuration  time.Duration
}

func Load() *Config {
	expiry := 48
	if v := os.Getenv("JWT_EXPIRY_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			expiry = n
		}
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "./data/gateway.db"
	}

	adminUser := os.Getenv("ADMIN_USERNAME")
	if adminUser == "" {
		adminUser = "admin"
	}

	// Parse allowed origins
	var origins []string
	if v := os.Getenv("ALLOWED_ORIGINS"); v != "" {
		for _, o := range strings.Split(v, ",") {
			o = strings.TrimSpace(o)
			if o != "" {
				origins = append(origins, o)
			}
		}
	}

	// Max body size (default 10MB)
	maxBody := int64(10 << 20)
	if v := os.Getenv("MAX_BODY_SIZE_MB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxBody = int64(n) << 20
		}
	}

	// Lockout threshold (default 5 attempts)
	lockoutThreshold := 5
	if v := os.Getenv("LOCKOUT_THRESHOLD"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			lockoutThreshold = n
		}
	}

	// Lockout duration (default 15 minutes)
	lockoutDuration := 15 * time.Minute
	if v := os.Getenv("LOCKOUT_DURATION_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			lockoutDuration = time.Duration(n) * time.Minute
		}
	}

	// IP block threshold (default 20 failures)
	ipBlockThreshold := 20
	if v := os.Getenv("IP_BLOCK_THRESHOLD"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ipBlockThreshold = n
		}
	}

	// IP block window (default 10 minutes)
	ipBlockWindow := 10 * time.Minute
	if v := os.Getenv("IP_BLOCK_WINDOW_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ipBlockWindow = time.Duration(n) * time.Minute
		}
	}

	// IP block duration (default 30 minutes)
	ipBlockDuration := 30 * time.Minute
	if v := os.Getenv("IP_BLOCK_DURATION_MIN"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ipBlockDuration = time.Duration(n) * time.Minute
		}
	}

	return &Config{
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		TunnelTargetPort:  getEnv("TUNNEL_TARGET_PORT", "8080"),
		AlistURL:          getEnv("ALIST_URL", "http://localhost:5244"),
		AlistToken:        os.Getenv("ALIST_TOKEN"),
		AlistAdminPass:    os.Getenv("ALIST_ADMIN_PASS"),
		JWTSecret:         getEnv("JWT_SECRET", "change-me-in-production"),
		JWTExpiryHours:    expiry,
		DBDsn:             dsn,
		AdminUsername:      adminUser,
		AdminPassword:     os.Getenv("ADMIN_PASSWORD"),
		BaiduClientID:     os.Getenv("BAIDU_CLIENT_ID"),
		BaiduClientSecret: os.Getenv("BAIDU_CLIENT_SECRET"),
		WxAppID:           os.Getenv("WX_APP_ID"),
		WxAppSecret:       os.Getenv("WX_APP_SECRET"),
		StaticDir:         getEnv("STATIC_DIR", "../web/dist"),
		PasswordEncryptKey: os.Getenv("PASSWORD_ENCRYPT_KEY"),
		AllowedOrigins:    origins,
		MaxBodySize:       maxBody,
		LockoutThreshold:  lockoutThreshold,
		LockoutDuration:   lockoutDuration,
		IPBlockThreshold:  ipBlockThreshold,
		IPBlockWindow:     ipBlockWindow,
		IPBlockDuration:   ipBlockDuration,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

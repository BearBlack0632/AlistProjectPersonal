package database

import (
	"fmt"
	"log"
	"path/filepath"

	"alist-gateway/config"
	"alist-gateway/model"
	"alist-gateway/pwenc"
	"alist-gateway/store"
)

// Store is the global data store, initialized by Init().
var Store *store.DataStore

// Init initializes the CSV-based data store and seeds the admin user.
func Init(cfg *config.Config) error {
	dataDir := filepath.Dir(cfg.DBDsn)
	if dataDir == "" || dataDir == "." {
		dataDir = "./data"
	}

	var err error
	Store, err = store.InitDataStore(dataDir)
	if err != nil {
		return fmt.Errorf("init data store: %w", err)
	}

	if err := seedAdmin(cfg); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	log.Printf("Data store initialized at %s", dataDir)
	return nil
}

func seedAdmin(cfg *config.Config) error {
	password := cfg.AdminPassword
	if password == "" {
		password = "admin123"
	}

	// Check if admin already exists
	count := Store.Users.CountWhere("role", string(model.RoleAdmin))
	if count > 0 {
		return nil
	}

	encrypted, err := pwenc.Encrypt(password, cfg.PasswordEncryptKey)
	if err != nil {
		return err
	}

	admin := &model.User{
		Username:     cfg.AdminUsername,
		PasswordHash: encrypted,
		Role:         model.RoleAdmin,
		Status:       model.StatusActive,
	}

	if err := Store.Users.CreateUser(admin); err != nil {
		return err
	}

	log.Printf("Seeded admin user: %s", cfg.AdminUsername)
	return nil
}

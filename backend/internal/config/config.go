package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName           string
	AppVersion        string
	AppEnv            string
	AdminUsername     string
	AdminPassword     string
	PasswordMinLength int
	Host              string
	Port              string

	DonateYooMoneyURL string
	DonateCloudTipURL string

	DatabasePath string

	BackupDir             string
	BackupEnabled         bool
	BackupInterval        time.Duration
	BackupKeep            int
	BackupSafetyOnRestore bool

	JWTSecret string
	JWTExpire time.Duration

	CFAPI     string
	CFTimeout time.Duration

	LogLevel string

	EnableSwagger bool

	OTPUserEnabled  bool
	OTPAdminEnabled bool
}

func Load() (*Config, error) {
	// Если .env отсутствует — ничего страшного.
	_ = godotenv.Load()

	timeout, err := strconv.Atoi(getEnv("CF_TIMEOUT", "30"))
	if err != nil {
		timeout = 30
	}

	jwtExpire, err := time.ParseDuration(getEnv("JWT_EXPIRE", "2h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRE: %w", err)
	}

	backupInterval, err := time.ParseDuration(getEnv("BACKUP_INTERVAL", "24h"))
	if err != nil || backupInterval <= 0 {
		return nil, fmt.Errorf("invalid BACKUP_INTERVAL")
	}

	backupKeep, err := strconv.Atoi(getEnv("BACKUP_KEEP", "7"))
	if err != nil || backupKeep < 0 {
		backupKeep = 7
	}

	passwordMinLength, err := strconv.Atoi(getEnv("PASSWORD_MIN_LENGTH", "10"))
	if err != nil || passwordMinLength < 1 || passwordMinLength > 72 {
		return nil, fmt.Errorf("PASSWORD_MIN_LENGTH must be between 1 and 72")
	}

	cfg := &Config{
		AppName:           getEnv("APP_NAME", "Confiq"),
		AppVersion:        getEnv("APP_VERSION", "0.1.3"),
		AppEnv:            getEnv("APP_ENV", "development"),
		AdminUsername:     getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:     getEnv("ADMIN_PASSWORD", "change-me-please"),
		PasswordMinLength: passwordMinLength,
		Host:              getEnv("HOST", "0.0.0.0"),
		Port:              getEnv("PORT", "8080"),

		DonateYooMoneyURL: getEnv("DONATE_YOOMONEY_URL", ""),
		DonateCloudTipURL: getEnv("DONATE_CLOUDTIP_URL", ""),

		DatabasePath: getEnv("DATABASE_PATH", "data/confiq.db"),

		BackupDir:             getEnv("BACKUP_DIR", "data/backups"),
		BackupEnabled:         getEnv("BACKUP_ENABLED", "true") == "true",
		BackupInterval:        backupInterval,
		BackupKeep:            backupKeep,
		BackupSafetyOnRestore: getEnv("BACKUP_SAFETY_ON_RESTORE", "true") == "true",

		JWTSecret: getEnv("JWT_SECRET", ""),
		JWTExpire: jwtExpire,

		CFAPI:     getEnv("CF_API", "https://api.cloudflareclient.com/v0i1909051800"),
		CFTimeout: time.Duration(timeout) * time.Second,

		LogLevel: getEnv("LOG_LEVEL", "info"),

		EnableSwagger:   getEnv("ENABLE_SWAGGER", "false") == "true",
		OTPUserEnabled:  getEnv("OTP_USER", "false") == "true",
		OTPAdminEnabled: getEnv("OTP_ADMIN", "true") == "true",
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

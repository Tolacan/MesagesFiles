package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort string
	ServerEnv  string

	DatabaseURL      string
	DatabaseMaxConns int
	DatabaseMinConns int

	RedisURL string

	JWTSecret     string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration

	EncryptionKey string

	TwilioAccountSID        string
	TwilioAuthToken         string
	TwilioWhatsAppFrom      string
	TwilioResultTemplateSID string
	TwilioCodeTemplateSID   string
	TwilioOptInTemplateSID  string
	TwilioWebhookURL        string

	SupabaseURL        string
	SupabaseServiceKey string
	SupabaseBucket     string

	LabName             string
	DownloadBaseURL     string
	DownloadLinkTTL     time.Duration
	VerificationCodeTTL time.Duration
	ResultGracePeriod   time.Duration
	CORSAllowedOrigins  string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort:       getEnvOrDefault("SERVER_PORT", "8080"),
		ServerEnv:        getEnvOrDefault("SERVER_ENV", "development"),
		DatabaseURL:      getEnvOrDefault("DATABASE_URL", "postgresql://labuser:labpass@localhost:5432/labdb?sslmode=disable"),
		DatabaseMaxConns: getEnvAsIntOrDefault("DATABASE_MAX_CONNS", 25),
		DatabaseMinConns: getEnvAsIntOrDefault("DATABASE_MIN_CONNS", 5),
		RedisURL:         getEnvOrDefault("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:        getEnvOrDefault("JWT_SECRET", "dev-secret-change-in-production-at-least-64-chars-long-random-string"),
		JWTAccessTTL:     getEnvAsDurationOrDefault("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:    getEnvAsDurationOrDefault("JWT_REFRESH_TTL", 168*time.Hour),
		EncryptionKey:    getEnvOrDefault("ENCRYPTION_KEY", "dev-encryption-key-32-bytes-long!"),

		TwilioAccountSID:        os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:         os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioWhatsAppFrom:      os.Getenv("TWILIO_WHATSAPP_FROM"),
		TwilioResultTemplateSID: os.Getenv("TWILIO_RESULT_TEMPLATE_SID"),
		TwilioCodeTemplateSID:   os.Getenv("TWILIO_CODE_TEMPLATE_SID"),
		TwilioOptInTemplateSID:  os.Getenv("TWILIO_OPTIN_TEMPLATE_SID"),
		TwilioWebhookURL:        os.Getenv("TWILIO_WEBHOOK_URL"),

		SupabaseURL:        os.Getenv("SUPABASE_URL"),
		SupabaseServiceKey: os.Getenv("SUPABASE_SERVICE_KEY"),
		SupabaseBucket:     getEnvOrDefault("SUPABASE_BUCKET", "results-pdf"),

		LabName:             getEnvOrDefault("LAB_NAME", "Laboratorio XYZ"),
		DownloadBaseURL:     getEnvOrDefault("DOWNLOAD_BASE_URL", "http://localhost:8080/api/v1/download"),
		DownloadLinkTTL:     getEnvAsDurationOrDefault("DOWNLOAD_LINK_TTL", 48*time.Hour),
		VerificationCodeTTL: getEnvAsDurationOrDefault("VERIFICATION_CODE_TTL", 10*time.Minute),
		ResultGracePeriod:   getEnvAsDurationOrDefault("RESULT_GRACE_PERIOD", 30*time.Minute),
		CORSAllowedOrigins:  getEnvOrDefault("CORS_ALLOWED_ORIGINS", "*"),
	}

	return cfg
}

func (c *Config) IsDevelopment() bool {
	return c.ServerEnv == "development"
}

func (c *Config) IsTwilioEnabled() bool {
	requiredValues := []string{
		c.TwilioAccountSID,
		c.TwilioAuthToken,
		c.TwilioWhatsAppFrom,
		c.TwilioResultTemplateSID,
		c.TwilioCodeTemplateSID,
		c.TwilioOptInTemplateSID,
		c.TwilioWebhookURL,
	}

	for _, value := range requiredValues {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}

	return true
}

func (c *Config) hasAnyTwilioConfig() bool {
	values := []string{
		c.TwilioAccountSID,
		c.TwilioAuthToken,
		c.TwilioWhatsAppFrom,
		c.TwilioResultTemplateSID,
		c.TwilioCodeTemplateSID,
		c.TwilioOptInTemplateSID,
		c.TwilioWebhookURL,
	}

	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}

	return false
}

func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.RedisURL == "" {
		return fmt.Errorf("REDIS_URL is required")
	}
	if c.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if c.hasAnyTwilioConfig() && !c.IsTwilioEnabled() {
		missing := make([]string, 0, 7)
		if strings.TrimSpace(c.TwilioAccountSID) == "" {
			missing = append(missing, "TWILIO_ACCOUNT_SID")
		}
		if strings.TrimSpace(c.TwilioAuthToken) == "" {
			missing = append(missing, "TWILIO_AUTH_TOKEN")
		}
		if strings.TrimSpace(c.TwilioWhatsAppFrom) == "" {
			missing = append(missing, "TWILIO_WHATSAPP_FROM")
		}
		if strings.TrimSpace(c.TwilioResultTemplateSID) == "" {
			missing = append(missing, "TWILIO_RESULT_TEMPLATE_SID")
		}
		if strings.TrimSpace(c.TwilioCodeTemplateSID) == "" {
			missing = append(missing, "TWILIO_CODE_TEMPLATE_SID")
		}
		if strings.TrimSpace(c.TwilioOptInTemplateSID) == "" {
			missing = append(missing, "TWILIO_OPTIN_TEMPLATE_SID")
		}
		if strings.TrimSpace(c.TwilioWebhookURL) == "" {
			missing = append(missing, "TWILIO_WEBHOOK_URL")
		}

		return fmt.Errorf("twilio configuration is incomplete; missing: %s", strings.Join(missing, ", "))
	}
	if strings.TrimSpace(c.TwilioWebhookURL) != "" {
		parsed, err := url.Parse(strings.TrimSpace(c.TwilioWebhookURL))
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("TWILIO_WEBHOOK_URL must be an absolute URL")
		}
	}
	return nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvAsIntOrDefault(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvAsDurationOrDefault(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return defaultVal
}

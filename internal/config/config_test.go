package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoad_Defaults(t *testing.T) {
	os.Clearenv()
	cfg := Load()

	assert.Equal(t, "8080", cfg.ServerPort)
	assert.Equal(t, "development", cfg.ServerEnv)
	assert.True(t, cfg.IsDevelopment())
	assert.Equal(t, 25, cfg.DatabaseMaxConns)
	assert.Equal(t, 5, cfg.DatabaseMinConns)
}

func TestLoad_EnvOverrides(t *testing.T) {
	os.Clearenv()
	t.Setenv("SERVER_PORT", "3000")
	t.Setenv("SERVER_ENV", "production")

	cfg := Load()

	assert.Equal(t, "3000", cfg.ServerPort)
	assert.Equal(t, "production", cfg.ServerEnv)
	assert.False(t, cfg.IsDevelopment())
}

func TestValidate(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		cfg := &Config{
			DatabaseURL: "postgresql://localhost:5432/testdb",
			RedisURL:    "redis://localhost:6379",
			JWTSecret:   "test-secret",
		}
		assert.NoError(t, cfg.Validate())
	})

	t.Run("missing database URL", func(t *testing.T) {
		cfg := &Config{
			RedisURL:  "redis://localhost:6379",
			JWTSecret: "test-secret",
		}
		assert.Error(t, cfg.Validate())
	})
}

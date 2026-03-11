package middleware

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	domainerrors "github.com/lab-api/lab-api/internal/domain/errors"
)

type RateLimiterConfig struct {
	Prefix       string
	Max          int64
	Window       time.Duration
	KeyGenerator func(*fiber.Ctx) string
}

func NewRedisRateLimiter(redisClient *redis.Client, cfg RateLimiterConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if redisClient == nil || cfg.Max <= 0 || cfg.Window <= 0 || cfg.KeyGenerator == nil {
			return c.Next()
		}

		keyPart := strings.TrimSpace(cfg.KeyGenerator(c))
		if keyPart == "" {
			keyPart = c.IP()
		}

		cacheKey := fmt.Sprintf("rate_limit:%s:%s", strings.TrimSpace(cfg.Prefix), keyPart)
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		current, err := redisClient.Incr(ctx, cacheKey).Result()
		if err != nil {
			log.Warn().Err(err).Str("rate_limit_key", cacheKey).Msg("rate limiter redis increment failed; allowing request")
			return c.Next()
		}

		if current == 1 {
			if expireErr := redisClient.Expire(ctx, cacheKey, cfg.Window).Err(); expireErr != nil {
				log.Warn().Err(expireErr).Str("rate_limit_key", cacheKey).Msg("rate limiter redis expire failed")
			}
		}

		ttl, ttlErr := redisClient.TTL(ctx, cacheKey).Result()
		if ttlErr != nil || ttl < 0 {
			ttl = cfg.Window
		}

		remaining := cfg.Max - current
		if remaining < 0 {
			remaining = 0
		}
		c.Set("X-RateLimit-Limit", strconv.FormatInt(cfg.Max, 10))
		c.Set("X-RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().UTC().Add(ttl).Unix(), 10))

		if current > cfg.Max {
			c.Set("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))
			return domainerrors.NewDomainError("RATE_LIMIT_EXCEEDED", "rate limit exceeded", fiber.StatusTooManyRequests)
		}

		return c.Next()
	}
}

func RateLimitKeyByIP(c *fiber.Ctx) string {
	return strings.TrimSpace(c.IP())
}

func RateLimitKeyByUserID(c *fiber.Ctx) string {
	if userID, ok := c.Locals("user_id").(string); ok && strings.TrimSpace(userID) != "" {
		return strings.TrimSpace(userID)
	}

	return strings.TrimSpace(c.IP())
}

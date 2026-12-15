package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/SidorinAnton/life-book/shared/httpx"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// slidingWindowLua выполняет проверку и обновление скользящего окна в Sorted Set атомарно.
// В реальности для высоконагруженных систем вместо хранения каждого запроса в ZSET часто используют
// Token Bucket / Leaky Bucket или Sliding Window Counter — они экономят память при больших RPS.
const slidingWindowLua = `
local key = KEYS[1]
local now_ms = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
local ttl_ms = tonumber(ARGV[5])

local window_start = now_ms - window_ms

-- Удаляем записи, которые уже вышли за пределы скользящего окна.
redis.call("ZREMRANGEBYSCORE", key, "-inf", "(" .. tostring(window_start))

local current_count = redis.call("ZCARD", key)
if current_count >= limit then
	-- Берём самую старую запись в окне, чтобы оценить, через сколько мс освободится слот.
	local oldest = redis.call("ZRANGE", key, 0, 0, "WITHSCORES")
	local retry_after_ms = window_ms
	if oldest[2] ~= nil then
		local oldest_ts = tonumber(oldest[2])
		local elapsed = now_ms - oldest_ts
		if elapsed < window_ms then
			retry_after_ms = window_ms - elapsed
		else
			retry_after_ms = 1
		end
	end
	return {0, retry_after_ms}
end

redis.call("ZADD", key, now_ms, member)
redis.call("PEXPIRE", key, ttl_ms)
return {1, 0}
`

type RateLimitConfig struct {
	Limit  int
	Window time.Duration
	Prefix string
}

// IPRateLimit ограничивает частоту запросов с одного IP-адреса с помощью скользящего окна в Redis.
func IPRateLimit(client *goredis.Client, log *slog.Logger, cfg RateLimitConfig) func(http.Handler) http.Handler {
	limit := cfg.Limit
	if limit <= 0 {
		limit = 20
	}

	window := cfg.Window
	if window <= 0 {
		window = time.Second
	}

	prefix := cfg.Prefix
	if prefix == "" {
		prefix = "rl:ip"
	}

	script := goredis.NewScript(slidingWindowLua)
	windowMs := window.Milliseconds()
	if windowMs <= 0 {
		windowMs = 1000
	}
	ttlMs := windowMs * 2

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := extractClientIP(r)
			key := fmt.Sprintf("%s:%s", prefix, ip)
			nowMs := time.Now().UTC().UnixMilli()
			member := uuid.NewString()

			// Ограничиваем время ожидания ответа от Redis, чтобы медленный стор не подвесил HTTP-запросы.
			// В реальности для таймаутов и ретраев часто используют обёртки/клиентские политики resilience.
			opCtx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
			defer cancel()

			res, err := script.Run(opCtx, client, []string{key}, nowMs, windowMs, limit, member, ttlMs).Result()
			if err != nil {
				// Fail-open: если Redis недоступен или сработал таймаут, не роняем весь шлюз,
				// а пропускаем трафик с предупреждением в логах.
				if !errors.Is(err, context.Canceled) {
					log.WarnContext(r.Context(), "rate limit check failed, failing open",
						"ip", ip,
						"err", err,
					)
				}
				next.ServeHTTP(w, r)
				return
			}

			allowed, retryAfterMs, parseErr := parseLuaResult(res)
			if parseErr != nil {
				log.WarnContext(r.Context(), "unexpected rate limit script result, failing open",
					"ip", ip,
					"err", parseErr,
				)
				next.ServeHTTP(w, r)
				return
			}

			if !allowed {
				retryAfterSec := max(1, (retryAfterMs+999)/1000)
				w.Header().Set("Retry-After", strconv.FormatInt(retryAfterSec, 10))
				httpx.WriteError(w, r, http.StatusTooManyRequests, "rate_limit_exceeded", "too many requests")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func extractClientIP(r *http.Request) string {
	// В реальности за reverse-proxy/балансировщиком (Nginx, Envoy, Cloudflare) нужно аккуратно
	// работать с X-Forwarded-For / X-Real-IP только от доверенных прокси, чтобы избежать спуфинга IP.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}

func parseLuaResult(res any) (allowed bool, retryAfterMs int64, err error) {
	items, ok := res.([]any)
	if !ok || len(items) < 2 {
		return false, 0, fmt.Errorf("expected 2-element slice from lua script, got %T", res)
	}

	allowVal, ok := items[0].(int64)
	if !ok {
		return false, 0, fmt.Errorf("expected int64 allowed flag, got %T", items[0])
	}

	retryVal, ok := items[1].(int64)
	if !ok {
		return false, 0, fmt.Errorf("expected int64 retry_after_ms, got %T", items[1])
	}

	return allowVal == 1, retryVal, nil
}

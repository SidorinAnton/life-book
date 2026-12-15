package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/logger"
	"github.com/SidorinAnton/life-book/shared/testkit"
)

func setupTestRedis(t *testing.T) *testkit.RedisInstance {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	// В реальности для ускорения тестов контейнер Redis можно поднимать один раз в TestMain
	// и очищать ключи / делать FlushDB между тестами, вместо старта нового контейнера на каждый тест.
	inst, err := testkit.StartRedis(ctx)
	if err != nil {
		t.Fatalf("failed to start test redis: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanupCancel()

		if err := inst.Close(cleanupCtx); err != nil {
			t.Errorf("failed to close test redis: %v", err)
		}
	})

	return inst
}

func TestIPRateLimit_SlidingWindow(t *testing.T) {
	redisInst := setupTestRedis(t)
	log := logger.New("test", "error")

	mw := IPRateLimit(redisInst.Client, log, RateLimitConfig{
		Limit:  3,
		Window: 400 * time.Millisecond,
		Prefix: "rl:ip:test",
	})

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// 1. Первые 3 запроса в пределах окна должны пройти.
	for i := 1; i <= 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
		req.RemoteAddr = "192.0.2.10:12345"
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request #%d: expected 200, got %d", i, rec.Code)
		}
	}

	// 2. 4-й запрос в том же окне должен получить 429 и заголовок Retry-After.
	req4 := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	req4.RemoteAddr = "192.0.2.10:12345"
	rec4 := httptest.NewRecorder()
	handler.ServeHTTP(rec4, req4)

	if rec4.Code != http.StatusTooManyRequests {
		t.Fatalf("request #4: expected 429, got %d", rec4.Code)
	}
	if rec4.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}

	// 3. После сдвига скользящего окна старые метки времени выходят из интервала, и запрос снова проходит.
	time.Sleep(450 * time.Millisecond)

	reqAfter := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	reqAfter.RemoteAddr = "192.0.2.10:12345"
	recAfter := httptest.NewRecorder()
	handler.ServeHTTP(recAfter, reqAfter)

	if recAfter.Code != http.StatusOK {
		t.Fatalf("request after window: expected 200, got %d", recAfter.Code)
	}
}

func TestIPRateLimit_ConcurrentRequests(t *testing.T) {
	redisInst := setupTestRedis(t)
	log := logger.New("test", "error")

	const limit = 5
	const totalRequests = 15

	mw := IPRateLimit(redisInst.Client, log, RateLimitConfig{
		Limit:  limit,
		Window: 2 * time.Second,
		Prefix: "rl:ip:concurrent",
	})

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Используем atomic-счётчики, потому что несколько горутин обновляют их параллельно без мьютекса.
	var allowedCount atomic.Int32
	var rejectedCount atomic.Int32
	var wg sync.WaitGroup

	for range totalRequests {
		wg.Go(func() {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/login", nil)
			req.RemoteAddr = "198.51.100.5:54321"
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			switch rec.Code {
			case http.StatusOK:
				allowedCount.Add(1)
			case http.StatusTooManyRequests:
				rejectedCount.Add(1)
			default:
				t.Errorf("unexpected status code: %d", rec.Code)
			}
		})
	}

	wg.Wait()

	if allowedCount.Load() != limit {
		t.Fatalf("expected %d allowed requests, got %d", limit, allowedCount.Load())
	}
	if rejectedCount.Load() != totalRequests-limit {
		t.Fatalf("expected %d rejected requests, got %d", totalRequests-limit, rejectedCount.Load())
	}
}

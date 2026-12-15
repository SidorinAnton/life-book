package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SidorinAnton/life-book/shared/testkit"
	"github.com/jackc/pgx/v5/pgxpool"
)

type e2eEnv struct {
	pool       *pgxpool.Pool
	httpClient *http.Client
	baseURL    string
}

func (e *e2eEnv) postJSON(t *testing.T, path string, payload any) *http.Response {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, e.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		t.Fatalf("do request %s: %v", path, err)
	}
	return resp
}

type authResp struct {
	User struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Status        string `json:"status"`
		Role          string `json:"role"`
	} `json:"user"`
	Tokens tokenPairResp `json:"tokens"`
}

type tokenPairResp struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// pickFreePort возвращает свободный TCP-порт на 127.0.0.1.
func pickFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick free port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// repoRoot ищет корень репозитория (где лежит go.work) вверх от текущей директории.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("go.work not found above %s", dir)
		}
		dir = parent
	}
}

// waitHTTPReady ждёт, пока /healthz вернёт 200.
func waitHTTPReady(t *testing.T, baseURL string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(baseURL + "/healthz")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("service at %s not ready within %s", baseURL, timeout)
}

// waitTCPReady ждёт, пока TCP-порт начнёт принимать соединения.
func waitTCPReady(t *testing.T, addr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("tcp %s not ready within %s", addr, timeout)
}

// startProcess запускает бинарник с заданным env и в Cleanup корректно останавливает.
func startProcess(t *testing.T, bin string, env []string) {
	t.Helper()
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start %s: %v", bin, err)
	}
	t.Cleanup(func() {
		if cmd.Process == nil {
			return
		}
		_ = cmd.Process.Signal(os.Interrupt)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			<-done
		}
	})
}

func setupAuthE2E(t *testing.T) *e2eEnv {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	t.Cleanup(cancel)

	// 1. Postgres + миграции user-service.
	pg, err := testkit.StartPostgres(ctx, "../../services/user-service/migrations")
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() {
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cleanCancel()
		if closeErr := pg.Close(cleanCtx); closeErr != nil {
			t.Errorf("close postgres: %v", closeErr)
		}
	})

	root := repoRoot(t)
	binDir := filepath.Join(root, "bin")

	// 2. Свободные порты.
	userGRPCPort := pickFreePort(t)
	userHTTPPort := pickFreePort(t)
	gatewayPort := pickFreePort(t)

	// 3. user-service.
	startProcess(t, filepath.Join(binDir, "user-service"), []string{
		"APP_ENV=local",
		"LOG_LEVEL=debug",
		"USER_SERVICE_GRPC_PORT=" + strconv.Itoa(userGRPCPort),
		"USER_SERVICE_HTTP_PORT=" + strconv.Itoa(userHTTPPort),
		// config.PostgresDSN читает *_DB_DATABASE_URL первым — DSN от testcontainers подходит напрямую.
		"USER_SERVICE_DB_DATABASE_URL=" + pg.DSN,
		"JWT_ACCESS_SECRET=e2e-access-secret-key-very-long-32-bytes",
		"JWT_REFRESH_SECRET=e2e-refresh-secret-key-very-long-32-bytes",
		"JWT_ACCESS_TTL=15m",
		"JWT_REFRESH_TTL=168h",
		"BCRYPT_COST=4", // TODO требует config.Int("BCRYPT_COST", 0) в main.go
	})
	userGRPCAddr := "127.0.0.1:" + strconv.Itoa(userGRPCPort)
	waitTCPReady(t, userGRPCAddr, 30*time.Second)

	// 4. gateway.
	startProcess(t, filepath.Join(binDir, "gateway"), []string{
		"APP_ENV=local",
		"LOG_LEVEL=debug",
		"GATEWAY_HTTP_ADDR=127.0.0.1:" + strconv.Itoa(gatewayPort),
		"USER_SERVICE_GRPC_ADDR=" + userGRPCAddr,
		"JWT_ACCESS_SECRET=e2e-access-secret-key-very-long-32-bytes",
	})
	baseURL := "http://127.0.0.1:" + strconv.Itoa(gatewayPort)
	waitHTTPReady(t, baseURL, 30*time.Second)

	return &e2eEnv{
		pool:       pg.Pool,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    baseURL,
	}
}

func TestAuthFlow_RegisterLoginRefreshLogout(t *testing.T) {
	env := setupAuthE2E(t)
	ctx := context.Background()

	const email = "e2e-user@example.com"
	const password = "strong-password-123"

	// 1. Регистрация через gateway -> user-service -> Postgres.
	regResp := env.postJSON(t, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
		"timezone": "America/New_York",
		"locale":   "en-EN",
	})
	defer regResp.Body.Close()

	if regResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(regResp.Body)
		t.Fatalf("register status: got %d, want %d, body=%s", regResp.StatusCode, http.StatusCreated, string(body))
	}

	var registered authResp
	if err := json.NewDecoder(regResp.Body).Decode(&registered); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if registered.User.ID == "" || registered.User.Email != email {
		t.Fatalf("unexpected registered user: %+v", registered.User)
	}
	if registered.Tokens.AccessToken == "" || registered.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens after registration")
	}

	// Проверяем, что в БД появились пользователь и хотя бы один refresh-токен.
	var dbEmail, dbStatus string
	if err := env.pool.QueryRow(ctx, `SELECT email, status FROM users WHERE id = $1`, registered.User.ID).Scan(&dbEmail, &dbStatus); err != nil {
		t.Fatalf("query user from postgres: %v", err)
	}
	if dbEmail != email || dbStatus != "active" {
		t.Fatalf("unexpected user row in db: email=%q status=%q", dbEmail, dbStatus)
	}

	var tokenCount int
	if err := env.pool.QueryRow(ctx, `SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL`, registered.User.ID).Scan(&tokenCount); err != nil {
		t.Fatalf("count refresh tokens: %v", err)
	}
	if tokenCount != 1 {
		t.Fatalf("active refresh tokens after register: got %d, want 1", tokenCount)
	}

	// Проверяем, что создался профиль
	var tz, locale string
	if err := env.pool.QueryRow(ctx, `SELECT timezone, locale FROM profiles WHERE user_id = $1`, registered.User.ID).Scan(&tz, &locale); err != nil {
		t.Fatalf("query profiles from postgres: %v", err)
	}
	if tz != "America/New_York" || locale != "en" {
		t.Fatalf("incorrect profile tz=%q or locale=%q", tz, locale)
	}
	// Проверяем, что создались настройки
	var units, privacy string
	if err := env.pool.QueryRow(ctx, `SELECT units, privacy FROM settings WHERE user_id = $1`, registered.User.ID).Scan(&units, &privacy); err != nil {
		t.Fatalf("query settings from postgres: %v", err)
	}
	if units != "metric" || privacy != "private" {
		t.Fatalf("incorrect settings metric=%q or privacy=%q", units, privacy)
	}

	// Повторная регистрация того же email должна вернуть 409 Conflict.
	dupResp := env.postJSON(t, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
	})
	dupResp.Body.Close()
	if dupResp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate register status: got %d, want %d", dupResp.StatusCode, http.StatusConflict)
	}

	// 2. Логин: неверный пароль -> 401, верный -> 200 и новая пара токенов.
	badLoginResp := env.postJSON(t, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "wrong-password",
	})
	badLoginResp.Body.Close()
	if badLoginResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password login status: got %d, want %d", badLoginResp.StatusCode, http.StatusUnauthorized)
	}

	loginResp := env.postJSON(t, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	})
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("login status: got %d, want %d, body=%s", loginResp.StatusCode, http.StatusOK, string(body))
	}

	var loggedIn authResp
	if err := json.NewDecoder(loginResp.Body).Decode(&loggedIn); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loggedIn.Tokens.RefreshToken == "" || loggedIn.Tokens.RefreshToken == registered.Tokens.RefreshToken {
		t.Fatal("expected a new refresh token on login")
	}

	// 3. Refresh: ротируем токен, полученный при логине.
	refreshResp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loggedIn.Tokens.RefreshToken,
	})
	defer refreshResp.Body.Close()
	if refreshResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(refreshResp.Body)
		t.Fatalf("refresh status: got %d, want %d, body=%s", refreshResp.StatusCode, http.StatusOK, string(body))
	}

	var refreshed tokenPairResp
	if err := json.NewDecoder(refreshResp.Body).Decode(&refreshed); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}
	if refreshed.RefreshToken == "" || refreshed.RefreshToken == loggedIn.Tokens.RefreshToken {
		t.Fatal("expected rotated refresh token")
	}

	// 4. Logout: отзываем свежий refresh-токен (пока он ещё валиден) -> 204.
	logoutResp := env.postJSON(t, "/api/v1/auth/logout", map[string]string{
		"refresh_token": refreshed.RefreshToken,
	})
	logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(logoutResp.Body)
		t.Fatalf("logout status: got %d, want %d, body=%s", logoutResp.StatusCode, http.StatusNoContent, string(body))
	}

	// После logout этим токеном уже нельзя обновить сессию -> 401.
	afterLogoutRefreshResp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": refreshed.RefreshToken,
	})
	afterLogoutRefreshResp.Body.Close()
	if afterLogoutRefreshResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("refresh after logout status: got %d, want %d", afterLogoutRefreshResp.StatusCode, http.StatusUnauthorized)
	}

	// 5. Reuse detection: повторное использование уже ротированного R2 -> 401.
	//    Побочный эффект (отзыв всех токенов пользователя) проверяется отдельным тестом,
	//    здесь достаточно убедиться, что сервис отклоняет запрос.
	reuseResp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loggedIn.Tokens.RefreshToken,
	})
	reuseResp.Body.Close()
	if reuseResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reused refresh token status: got %d, want %d", reuseResp.StatusCode, http.StatusUnauthorized)
	}

	// Небольшая проверка, что формат access-токена похож на JWT (три части через точку).
	if len(strings.Split(refreshed.AccessToken, ".")) != 3 {
		t.Errorf("expected JWT access token with 3 segments, got %q", refreshed.AccessToken)
	}
}

// TestAuthFlow_ReuseDetectionRevokesAllSessions проверяет, что при попытке
// повторно использовать уже ротированный refresh-токен сервис не просто
// отклоняет запрос, но и отзывает ВСЕ активные refresh-токены пользователя
// (reuse detection → принудительный logout со всех устройств).
func TestAuthFlow_ReuseDetectionRevokesAllSessions(t *testing.T) {
	env := setupAuthE2E(t)
	ctx := context.Background()

	const email = "e2e-reuse@example.com"
	const password = "strong-password-123"

	// 1. Регистрация: получаем R1.
	regResp := env.postJSON(t, "/api/v1/auth/register", map[string]string{
		"email":    email,
		"password": password,
	})
	defer regResp.Body.Close()
	if regResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(regResp.Body)
		t.Fatalf("register status: got %d, want %d, body=%s", regResp.StatusCode, http.StatusCreated, string(body))
	}
	var registered authResp
	if err := json.NewDecoder(regResp.Body).Decode(&registered); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	userID := registered.User.ID
	if userID == "" {
		t.Fatal("expected non-empty user id after registration")
	}

	// 2. Логин: получаем R2 (активная сессия №1, помимо регистрационной).
	loginResp := env.postJSON(t, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	})
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("login status: got %d, want %d, body=%s", loginResp.StatusCode, http.StatusOK, string(body))
	}
	var loggedIn authResp
	if err := json.NewDecoder(loginResp.Body).Decode(&loggedIn); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	r2 := loggedIn.Tokens.RefreshToken
	if r2 == "" {
		t.Fatal("expected non-empty refresh token after login")
	}

	// 3. Refresh с R2: получаем R3. Теперь у пользователя активен только R3,
	//    а R2 — ротирован (revoked_at != nil, но запись ещё хранится).
	refreshResp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": r2,
	})
	defer refreshResp.Body.Close()
	if refreshResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(refreshResp.Body)
		t.Fatalf("refresh status: got %d, want %d, body=%s", refreshResp.StatusCode, http.StatusOK, string(body))
	}
	var refreshed tokenPairResp
	if err := json.NewDecoder(refreshResp.Body).Decode(&refreshed); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}
	r3 := refreshed.RefreshToken
	if r3 == "" || r3 == r2 {
		t.Fatal("expected rotated refresh token")
	}

	// 4. Logout с R1 (токен от регистрации), чтобы оставить ровно одну активную сессию (R3).
	//    Это делает сценарий детерминированным: не важно, выдаёт ли Register свой refresh-токен.
	logoutR1 := env.postJSON(t, "/api/v1/auth/logout", map[string]string{
		"refresh_token": registered.Tokens.RefreshToken,
	})
	logoutR1.Body.Close()
	if logoutR1.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(logoutR1.Body)
		t.Fatalf("logout R1 status: got %d, want %d, body=%s", logoutR1.StatusCode, http.StatusNoContent, string(body))
	}

	// В БД сейчас ровно один активный токен (R3).
	var activeBefore int
	if err := env.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	).Scan(&activeBefore); err != nil {
		t.Fatalf("count active tokens before reuse: %v", err)
	}
	if activeBefore != 1 {
		t.Fatalf("active refresh tokens before reuse: got %d, want 1", activeBefore)
	}

	// 5. Reuse detection: повторно используем R2 -> 401.
	//    Сервис должен отозвать ВСЕ активные токены пользователя.
	reuseResp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": r2,
	})
	reuseResp.Body.Close()
	if reuseResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("reused token status: got %d, want %d", reuseResp.StatusCode, http.StatusUnauthorized)
	}

	// 6. Проверяем в БД: активных токенов не осталось (R3 тоже отозван).
	var activeAfter int
	if err := env.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM refresh_tokens WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	).Scan(&activeAfter); err != nil {
		t.Fatalf("count active tokens after reuse: %v", err)
	}
	if activeAfter != 0 {
		t.Fatalf("active refresh tokens after reuse detection: got %d, want 0 (all sessions must be revoked)", activeAfter)
	}

	// 7. R3, который был валиден до reuse-атаки, теперь тоже отклоняется.
	//    Это и есть цена reuse detection: пользователь разлогинен везде.
	r3Resp := env.postJSON(t, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": r3,
	})
	r3Resp.Body.Close()
	if r3Resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("refresh with previously valid R3 after reuse: got %d, want %d", r3Resp.StatusCode, http.StatusUnauthorized)
	}

	// 8. Пользователь может залогиниться заново — аккаунт не заблокирован.
	reloginResp := env.postJSON(t, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": password,
	})
	defer reloginResp.Body.Close()
	if reloginResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(reloginResp.Body)
		t.Fatalf("re-login after reuse detection: got %d, want %d, body=%s", reloginResp.StatusCode, http.StatusOK, string(body))
	}
	var relogged authResp
	if err := json.NewDecoder(reloginResp.Body).Decode(&relogged); err != nil {
		t.Fatalf("decode re-login response: %v", err)
	}
	if relogged.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty refresh token after re-login")
	}
}

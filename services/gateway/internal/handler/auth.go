package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// AuthClient — минимальный интерфейс gRPC-клиента, нужный хендлеру.
// Объявляем локально (а не тащим pb.AuthServiceClient), чтобы:
//   - хендлер не зависел от сгенерированного кода напрямую (легче мокать);
//   - было видно, какие методы реально использует gateway.
type AuthClient interface {
	Register(ctx context.Context, in *pb.RegisterRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error)
	Login(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error)
	Refresh(ctx context.Context, in *pb.RefreshRequest, opts ...grpc.CallOption) (*pb.TokenPair, error)
	Logout(ctx context.Context, in *pb.LogoutRequest, opts ...grpc.CallOption) (*pb.LogoutResponse, error)
}

type AuthHandler struct {
	auth AuthClient
	log  *slog.Logger
}

func NewAuthHandler(auth AuthClient, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: auth, log: log}
}

// ======= HTTP-DTO (контракт с фронтом, НЕ совпадает с pb.*) =======

type credentialsBody struct {
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Timezone *string `json:"timezone,omitempty"`
	Locale   *string `json:"locale,omitempty"`
}

type refreshBody struct {
	RefreshToken string `json:"refresh_token"`
}

type httpUser struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Status        string `json:"status"`
	Role          string `json:"role"`
}

type tokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"` // FIXME Убрать в HttpOnly; Secure; SameSite=Strict cookie
}

type authResponse struct {
	User   httpUser  `json:"user"`
	Tokens tokenPair `json:"tokens"` // FIXME
}

func toHTTPUser(u *pb.User) httpUser {
	if u == nil {
		return httpUser{}
	}
	return httpUser{
		ID:            u.GetId(),
		Email:         u.GetEmail(),
		EmailVerified: u.GetEmailVerified(),
		Status:        u.GetStatus(),
		Role:          u.GetRole(),
	}
}

func toHTTPTokenPair(t *pb.TokenPair) tokenPair {
	if t == nil {
		return tokenPair{}
	}
	return tokenPair{
		AccessToken:  t.GetAccessToken(),
		RefreshToken: t.GetRefreshToken(), // FIXME
	}
}

// ======= Хендлеры =======

// Register godoc
// @Summary      Регистрация пользователя
// @Description  Создаёт аккаунт и возвращает данные пользователя и пару токенов.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      credentialsBody   true  "Данные для регистрации"
// @Success      201      {object}  authResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      409      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var body credentialsBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	resp, err := h.auth.Register(r.Context(), &pb.RegisterRequest{
		Email:    body.Email,
		Password: body.Password,
		Timezone: body.Timezone,
		Locale:   body.Locale,
	})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, authResponse{
		User:   toHTTPUser(resp.GetUser()),
		Tokens: toHTTPTokenPair(resp.GetTokens()),
	})
}

// Login godoc
// @Summary      Вход в систему
// @Description  Аутентифицирует пользователя по email и паролю и возвращает пару токенов.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      credentialsBody   true  "Учётные данные"
// @Success      200      {object}  authResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      403      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var body credentialsBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	resp, err := h.auth.Login(r.Context(), &pb.LoginRequest{
		Email:    body.Email,
		Password: body.Password,
	})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, authResponse{
		User:   toHTTPUser(resp.GetUser()),
		Tokens: toHTTPTokenPair(resp.GetTokens()),
	})
}

// Refresh godoc
// @Summary      Обновление токенов
// @Description  Ротирует refresh-токен и возвращает новую пару access/refresh токенов.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      refreshBody       true  "Refresh-токен"
// @Success      200      {object}  tokenPair
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      403      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var body refreshBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	resp, err := h.auth.Refresh(r.Context(), &pb.RefreshRequest{
		RefreshToken: body.RefreshToken,
	})
	if err != nil {
		h.writeGRPCError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toHTTPTokenPair(resp))
}

// Logout godoc
// @Summary      Выход из системы
// @Description  Отзывает переданный refresh-токен.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      refreshBody       true  "Refresh-токен для отзыва"
// @Success      204      "No Content"
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var body refreshBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}

	if _, err := h.auth.Logout(r.Context(), &pb.LogoutRequest{
		RefreshToken: body.RefreshToken,
	}); err != nil {
		h.writeGRPCError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// writeGRPCError — единая точка маппинга gRPC → HTTP для всех хендлеров этого файла.
// Не доменная ошибка (домен остался в user-service), а именно транспортная:
// codes.* → HTTP-статус + ErrorBody. Логика — в shared/httpx.FromGRPCError.
func (h *AuthHandler) writeGRPCError(w http.ResponseWriter, r *http.Request, err error) {
	// Отменённый запрос — отвечать некому, не логируем как ошибку.
	if errors.Is(err, context.Canceled) {
		return
	}

	httpStatus, machineCode, msg := httpx.FromGRPCError(err)

	// Internal/Unavailable/Deadline — логируем с контекстом (это не бизнес-ошибка),
	// остальные (4xx) — это ожидаемый флоу, шуметь не надо.
	if httpStatus >= 500 {
		h.log.ErrorContext(r.Context(), "upstream grpc error",
			"err", err,
			"grpc_code", status.Code(err).String(),
		)
	}

	httpx.WriteError(w, r, httpStatus, machineCode, msg)
}

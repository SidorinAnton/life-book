package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// В реальности для gRPC-клиентов в тестах используют либо сгенерированные моки (mockgen/mockery),
// либо in-memory gRPC-сервер поверх bufconn для проверки реальной сериализации protobuf и metadata.
// Для unit-тестов самого HTTP-хендлера достаточно функционального мока AuthClient.
type mockAuthClient struct {
	registerFn func(ctx context.Context, in *pb.RegisterRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error)
	loginFn    func(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error)
	refreshFn  func(ctx context.Context, in *pb.RefreshRequest, opts ...grpc.CallOption) (*pb.TokenPair, error)
	logoutFn   func(ctx context.Context, in *pb.LogoutRequest, opts ...grpc.CallOption) (*pb.LogoutResponse, error)
}

func (m *mockAuthClient) Register(ctx context.Context, in *pb.RegisterRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
	return m.registerFn(ctx, in, opts...)
}

func (m *mockAuthClient) Login(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
	return m.loginFn(ctx, in, opts...)
}

func (m *mockAuthClient) Refresh(ctx context.Context, in *pb.RefreshRequest, opts ...grpc.CallOption) (*pb.TokenPair, error) {
	return m.refreshFn(ctx, in, opts...)
}

func (m *mockAuthClient) Logout(ctx context.Context, in *pb.LogoutRequest, opts ...grpc.CallOption) (*pb.LogoutResponse, error) {
	return m.logoutFn(ctx, in, opts...)
}

func newTestAuthHandler(client AuthClient) *AuthHandler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewAuthHandler(client, log)
}

func TestAuthHandler_Register_Success(t *testing.T) {
	client := &mockAuthClient{
		registerFn: func(ctx context.Context, in *pb.RegisterRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
			if in.GetEmail() != "alice@example.com" || in.GetPassword() != "secret123" {
				t.Errorf("unexpected grpc request: email=%q password=%q", in.GetEmail(), in.GetPassword())
			}
			return &pb.AuthResponse{
				User: &pb.User{
					Id:            "11111111-1111-1111-1111-111111111111",
					Email:         in.GetEmail(),
					EmailVerified: false,
					Status:        "active",
					Role:          "user",
				},
				Tokens: &pb.TokenPair{
					AccessToken:  "access-token-1",
					RefreshToken: "refresh-token-1",
				},
			}, nil
		},
	}

	h := newTestAuthHandler(client)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"email":"alice@example.com","password":"secret123"}`))
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var got authResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.User.ID != "11111111-1111-1111-1111-111111111111" || got.User.Email != "alice@example.com" {
		t.Errorf("unexpected user in response: %+v", got.User)
	}
	if got.Tokens.AccessToken != "access-token-1" || got.Tokens.RefreshToken != "refresh-token-1" {
		t.Errorf("unexpected tokens in response: %+v", got.Tokens)
	}
}

func TestAuthHandler_LoginRefreshLogout_Success(t *testing.T) {
	client := &mockAuthClient{
		loginFn: func(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
			return &pb.AuthResponse{
				User: &pb.User{
					Id:     "22222222-2222-2222-2222-222222222222",
					Email:  in.GetEmail(),
					Status: "active",
					Role:   "user",
				},
				Tokens: &pb.TokenPair{
					AccessToken:  "login-access",
					RefreshToken: "login-refresh",
				},
			}, nil
		},
		refreshFn: func(ctx context.Context, in *pb.RefreshRequest, opts ...grpc.CallOption) (*pb.TokenPair, error) {
			if in.GetRefreshToken() != "login-refresh" {
				t.Errorf("unexpected refresh token: %q", in.GetRefreshToken())
			}
			return &pb.TokenPair{
				AccessToken:  "new-access",
				RefreshToken: "new-refresh",
			}, nil
		},
		logoutFn: func(ctx context.Context, in *pb.LogoutRequest, opts ...grpc.CallOption) (*pb.LogoutResponse, error) {
			if in.GetRefreshToken() != "new-refresh" {
				t.Errorf("unexpected logout token: %q", in.GetRefreshToken())
			}
			return &pb.LogoutResponse{}, nil
		},
	}

	h := newTestAuthHandler(client)

	// Login -> 200 OK
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"bob@example.com","password":"password123"}`))
	loginRec := httptest.NewRecorder()
	h.Login(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status: got %d, want %d", loginRec.Code, http.StatusOK)
	}

	// Refresh -> 200 OK
	refreshReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", strings.NewReader(`{"refresh_token":"login-refresh"}`))
	refreshRec := httptest.NewRecorder()
	h.Refresh(refreshRec, refreshReq)
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh status: got %d, want %d", refreshRec.Code, http.StatusOK)
	}

	var pair tokenPair
	if err := json.NewDecoder(refreshRec.Body).Decode(&pair); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}
	if pair.AccessToken != "new-access" || pair.RefreshToken != "new-refresh" {
		t.Fatalf("unexpected refreshed pair: %+v", pair)
	}

	// Logout -> 204 No Content
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", strings.NewReader(`{"refresh_token":"new-refresh"}`))
	logoutRec := httptest.NewRecorder()
	h.Logout(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status: got %d, want %d", logoutRec.Code, http.StatusNoContent)
	}
}

func TestAuthHandler_InvalidJSON(t *testing.T) {
	called := false
	client := &mockAuthClient{
		registerFn: func(ctx context.Context, in *pb.RegisterRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
			called = true
			return nil, nil
		},
		loginFn: func(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
			called = true
			return nil, nil
		},
		refreshFn: func(ctx context.Context, in *pb.RefreshRequest, opts ...grpc.CallOption) (*pb.TokenPair, error) {
			called = true
			return nil, nil
		},
		logoutFn: func(ctx context.Context, in *pb.LogoutRequest, opts ...grpc.CallOption) (*pb.LogoutResponse, error) {
			called = true
			return nil, nil
		},
	}

	h := newTestAuthHandler(client)

	cases := []struct {
		name string
		call func(w http.ResponseWriter, r *http.Request)
		body string
	}{
		{name: "register invalid json", call: h.Register, body: `{broken`},
		// DisallowUnknownFields в httpx.DecodeJSON должен отклонять лишние поля.
		{name: "register unknown field", call: h.Register, body: `{"email":"a@b.c","password":"123","extra":true}`},
		{name: "login invalid json", call: h.Login, body: `{broken`},
		{name: "refresh invalid json", call: h.Refresh, body: `[]`},
		{name: "logout invalid json", call: h.Logout, body: `not-json`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()

			tc.call(rec, req)

			if called {
				t.Fatal("grpc client must not be called on invalid JSON")
			}
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status: got %d, want %d", rec.Code, http.StatusBadRequest)
			}

			var errBody httpx.ErrorBody
			if err := json.NewDecoder(rec.Body).Decode(&errBody); err != nil {
				t.Fatalf("decode error body: %v", err)
			}
			if errBody.Code != "invalid_json" {
				t.Errorf("error code: got %q, want %q", errBody.Code, "invalid_json")
			}
		})
	}
}

func TestAuthHandler_GRPCErrorMapping(t *testing.T) {
	const internalSecret = "secret-db-connection-string-leaked"

	tests := []struct {
		name         string
		grpcErr      error
		wantHTTPCode int
		wantCode     string
		forbidSubstr string
	}{
		{
			name:         "InvalidArgument -> 400",
			grpcErr:      status.Error(codes.InvalidArgument, "bad email"),
			wantHTTPCode: http.StatusBadRequest,
			wantCode:     "invalid_argument",
		},
		{
			name:         "AlreadyExists -> 409",
			grpcErr:      status.Error(codes.AlreadyExists, "user already exists"),
			wantHTTPCode: http.StatusConflict,
			wantCode:     "already_exists",
		},
		{
			name:         "Unauthenticated -> 401",
			grpcErr:      status.Error(codes.Unauthenticated, "invalid email or password"),
			wantHTTPCode: http.StatusUnauthorized,
			wantCode:     "unauthenticated",
		},
		{
			name:         "PermissionDenied -> 403",
			grpcErr:      status.Error(codes.PermissionDenied, "user is blocked"),
			wantHTTPCode: http.StatusForbidden,
			wantCode:     "permission_denied",
		},
		{
			name:         "Unavailable -> 503",
			grpcErr:      status.Error(codes.Unavailable, internalSecret),
			wantHTTPCode: http.StatusServiceUnavailable,
			wantCode:     "unavailable",
			forbidSubstr: internalSecret,
		},
		{
			name:         "Internal -> 500 without leaking message",
			grpcErr:      errors.New(internalSecret),
			wantHTTPCode: http.StatusInternalServerError,
			wantCode:     "internal",
			forbidSubstr: internalSecret,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &mockAuthClient{
				loginFn: func(ctx context.Context, in *pb.LoginRequest, opts ...grpc.CallOption) (*pb.AuthResponse, error) {
					return nil, tt.grpcErr
				},
			}
			h := newTestAuthHandler(client)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@b.c","password":"123"}`))
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != tt.wantHTTPCode {
				t.Fatalf("status: got %d, want %d", rec.Code, tt.wantHTTPCode)
			}

			var errBody httpx.ErrorBody
			if err := json.NewDecoder(rec.Body).Decode(&errBody); err != nil {
				t.Fatalf("decode error body: %v", err)
			}
			if errBody.Code != tt.wantCode {
				t.Errorf("error code: got %q, want %q", errBody.Code, tt.wantCode)
			}
			if tt.forbidSubstr != "" && strings.Contains(errBody.Message, tt.forbidSubstr) {
				t.Errorf("leaked internal detail in message: %q", errBody.Message)
			}
		})
	}
}

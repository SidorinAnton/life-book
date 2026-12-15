package grpchandler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"github.com/SidorinAnton/life-book/services/user-service/internal/model"
	"github.com/SidorinAnton/life-book/services/user-service/internal/repository"
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// В реальности моки для интерфейсов вроде AuthService генерируют через mockgen или mockery
type mockAuthService struct {
	registerFn func(ctx context.Context, email, password string, timezone, locale *string) (*model.User, *model.TokenPair, error)
	loginFn    func(ctx context.Context, email, password string) (*model.User, *model.TokenPair, error)
	refreshFn  func(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error)
	logoutFn   func(ctx context.Context, rawRefreshToken string) error
}

func (m *mockAuthService) Register(ctx context.Context, email, password string, timezone, locale *string) (*model.User, *model.TokenPair, error) {
	return m.registerFn(ctx, email, password, timezone, locale)
}

func (m *mockAuthService) Login(ctx context.Context, email, password string) (*model.User, *model.TokenPair, error) {
	return m.loginFn(ctx, email, password)
}

func (m *mockAuthService) Refresh(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error) {
	return m.refreshFn(ctx, rawRefreshToken)
}

func (m *mockAuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	return m.logoutFn(ctx, rawRefreshToken)
}

func newTestAuthServer(svc AuthService) *AuthServer {
	// Отбрасываем логи в unit-тестах через io.Discard, чтобы не засорять вывод `go test`
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewAuthServer(svc, log)
}

func TestAuthServer_Register_Success(t *testing.T) {
	userID := uuid.New()
	now := time.Now().UTC()

	svc := &mockAuthService{
		registerFn: func(ctx context.Context, email, password string, timezone, locale *string) (*model.User, *model.TokenPair, error) {
			if email != "user@example.com" || password != "secret123" {
				t.Errorf("unexpected credentials passed to service: email=%q password=%q", email, password)
			}
			return &model.User{
					ID:            userID,
					Email:         email,
					EmailVerified: false,
					Status:        model.StatusActive,
					Role:          model.RoleUser,
					CreatedAt:     now,
					UpdatedAt:     now,
				}, &model.TokenPair{
					AccessToken:  "access-jwt",
					RefreshToken: "refresh-raw",
				}, nil
		},
	}

	srv := newTestAuthServer(svc)
	resp, err := srv.Register(context.Background(), &pb.RegisterRequest{
		Email:    "user@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.GetUser().GetId() != userID.String() {
		t.Errorf("user id: got %q, want %q", resp.GetUser().GetId(), userID.String())
	}
	if resp.GetUser().GetEmail() != "user@example.com" {
		t.Errorf("email: got %q, want %q", resp.GetUser().GetEmail(), "user@example.com")
	}
	if resp.GetUser().GetStatus() != string(model.StatusActive) {
		t.Errorf("status: got %q, want %q", resp.GetUser().GetStatus(), model.StatusActive)
	}
	if resp.GetTokens().GetAccessToken() != "access-jwt" || resp.GetTokens().GetRefreshToken() != "refresh-raw" {
		t.Errorf("unexpected tokens: %+v", resp.GetTokens())
	}
}

func TestAuthServer_LoginAndRefreshAndLogout_Success(t *testing.T) {
	userID := uuid.New()

	svc := &mockAuthService{
		loginFn: func(ctx context.Context, email, password string) (*model.User, *model.TokenPair, error) {
			return &model.User{
					ID:     userID,
					Email:  email,
					Status: model.StatusActive,
					Role:   model.RoleUser,
				}, &model.TokenPair{
					AccessToken:  "login-access",
					RefreshToken: "login-refresh",
				}, nil
		},
		refreshFn: func(ctx context.Context, rawRefreshToken string) (*model.TokenPair, error) {
			if rawRefreshToken != "login-refresh" {
				t.Errorf("unexpected refresh token: %q", rawRefreshToken)
			}
			return &model.TokenPair{
				AccessToken:  "refreshed-access",
				RefreshToken: "refreshed-refresh",
			}, nil
		},
		logoutFn: func(ctx context.Context, rawRefreshToken string) error {
			if rawRefreshToken != "refreshed-refresh" {
				t.Errorf("unexpected logout token: %q", rawRefreshToken)
			}
			return nil
		},
	}

	srv := newTestAuthServer(svc)

	loginResp, err := srv.Login(context.Background(), &pb.LoginRequest{
		Email:    "user@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if loginResp.GetTokens().GetRefreshToken() != "login-refresh" {
		t.Fatalf("unexpected login refresh token: %q", loginResp.GetTokens().GetRefreshToken())
	}

	refreshResp, err := srv.Refresh(context.Background(), &pb.RefreshRequest{
		RefreshToken: loginResp.GetTokens().GetRefreshToken(),
	})
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}
	if refreshResp.GetAccessToken() != "refreshed-access" || refreshResp.GetRefreshToken() != "refreshed-refresh" {
		t.Fatalf("unexpected refreshed tokens: %+v", refreshResp)
	}

	if _, err := srv.Logout(context.Background(), &pb.LogoutRequest{
		RefreshToken: refreshResp.GetRefreshToken(),
	}); err != nil {
		t.Fatalf("logout failed: %v", err)
	}
}

func TestAuthServer_ErrorMapping(t *testing.T) {
	const secretDBError = "pq: password authentication failed for user lifebook on host postgres-prod.internal"

	tests := []struct {
		name         string
		svcErr       error
		wantCode     codes.Code
		forbidSubstr string
	}{
		{
			name:     "invalid input -> InvalidArgument",
			svcErr:   shaerrors.ErrInvalidInput,
			wantCode: codes.InvalidArgument,
		},
		{
			name:     "user already exists -> AlreadyExists",
			svcErr:   repository.ErrUserAlreadyExists,
			wantCode: codes.AlreadyExists,
		},
		{
			name:     "invalid credentials -> Unauthenticated",
			svcErr:   service.ErrInvalidCredentials,
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "invalid token -> Unauthenticated",
			svcErr:   service.ErrInvalidToken,
			wantCode: codes.Unauthenticated,
		},
		{
			name:     "user blocked -> PermissionDenied",
			svcErr:   shaerrors.ErrUserBlocked,
			wantCode: codes.PermissionDenied,
		},
		{
			name:         "unknown error -> Internal without leaking details",
			svcErr:       errors.New(secretDBError),
			wantCode:     codes.Internal,
			forbidSubstr: "postgres-prod.internal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockAuthService{
				registerFn: func(ctx context.Context, email, password string, timezone, locale *string) (*model.User, *model.TokenPair, error) {
					return nil, nil, tt.svcErr
				},
			}
			srv := newTestAuthServer(svc)

			_, err := srv.Register(context.Background(), &pb.RegisterRequest{
				Email:    "user@example.com",
				Password: "secret123",
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected gRPC status error, got %T: %v", err, err)
			}
			if st.Code() != tt.wantCode {
				t.Errorf("grpc code: got %v, want %v (message=%q)", st.Code(), tt.wantCode, st.Message())
			}
			if tt.forbidSubstr != "" && strings.Contains(st.Message(), tt.forbidSubstr) {
				t.Errorf("internal detail leaked in grpc status message: %q", st.Message())
			}
		})
	}
}

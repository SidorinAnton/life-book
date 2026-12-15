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
	"github.com/SidorinAnton/life-book/services/user-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockProfileService struct {
	getProfileFn    func(ctx context.Context) (*model.Profile, error)
	updateProfileFn func(ctx context.Context, params service.UpdateProfileParams) (*model.Profile, error)
}

func (m *mockProfileService) GetProfile(ctx context.Context) (*model.Profile, error) {
	return m.getProfileFn(ctx)
}

func (m *mockProfileService) UpdateProfile(ctx context.Context, params service.UpdateProfileParams) (*model.Profile, error) {
	return m.updateProfileFn(ctx, params)
}

func newTestProfileServer(svc ProfileService) *ProfileServer {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewProfileServer(svc, log)
}

func TestProfileServer_GetProfile_Success(t *testing.T) {
	profileID := uuid.New()
	userID := uuid.New()
	bd := time.Date(1995, 4, 12, 0, 0, 0, 0, time.UTC)

	srv := newTestProfileServer(&mockProfileService{
		getProfileFn: func(ctx context.Context) (*model.Profile, error) {
			return &model.Profile{
				ID:          profileID,
				UserID:      userID,
				DisplayName: "Alice",
				BirthDate:   &bd,
				Timezone:    "Europe/Moscow",
				Locale:      "ru",
			}, nil
		},
	})

	resp, err := srv.GetProfile(context.Background(), &pb.GetProfileRequest{})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.GetProfile().GetId() != profileID.String() || resp.GetProfile().GetUserId() != userID.String() {
		t.Errorf("unexpected IDs in response: %+v", resp.GetProfile())
	}
	if resp.GetProfile().GetBirthDate() != "1995-04-12" {
		t.Errorf("birth_date: got %q, want %q", resp.GetProfile().GetBirthDate(), "1995-04-12")
	}
}

func TestProfileServer_UpdateProfile_Success(t *testing.T) {
	profileID := uuid.New()
	userID := uuid.New()
	newName := "Alice"
	newTZ := "Europe/Moscow"
	kcal := int32(2200)

	srv := newTestProfileServer(&mockProfileService{
		updateProfileFn: func(ctx context.Context, params service.UpdateProfileParams) (*model.Profile, error) {
			if params.DisplayName == nil || *params.DisplayName != newName {
				t.Errorf("DisplayName: got %+v, want %q", params.DisplayName, newName)
			}
			if params.DailyKcalTarget == nil || *params.DailyKcalTarget != 2200 {
				t.Errorf("DailyKcalTarget: got %+v, want 2200", params.DailyKcalTarget)
			}
			return &model.Profile{
				ID:              profileID,
				UserID:          userID,
				DisplayName:     newName,
				Timezone:        newTZ,
				Locale:          "ru",
				DailyKcalTarget: params.DailyKcalTarget,
			}, nil
		},
	})

	resp, err := srv.UpdateProfile(context.Background(), &pb.UpdateProfileRequest{
		DisplayName:     &newName,
		Timezone:        &newTZ,
		DailyKcalTarget: &kcal,
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resp.GetProfile().GetDisplayName() != newName || resp.GetProfile().GetDailyKcalTarget() != 2200 {
		t.Errorf("unexpected response profile: %+v", resp.GetProfile())
	}
}

func TestProfileServer_UpdateProfile_InvalidBirthDate(t *testing.T) {
	badDate := "12-04-1995"
	srv := newTestProfileServer(&mockProfileService{
		updateProfileFn: func(ctx context.Context, params service.UpdateProfileParams) (*model.Profile, error) {
			t.Fatal("service UpdateProfile must not be called on invalid birth_date format")
			return nil, nil
		},
	})

	_, err := srv.UpdateProfile(context.Background(), &pb.UpdateProfileRequest{
		BirthDate: &badDate,
	})
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T: %v", err, err)
	}
	if st.Code() != codes.InvalidArgument {
		t.Errorf("grpc code: got %v, want %v", st.Code(), codes.InvalidArgument)
	}
}

func TestProfileServer_ErrorMapping(t *testing.T) {
	const secretDBError = "pq: password authentication failed for user lifebook on host postgres-prod.internal"

	tests := []struct {
		name         string
		svcErr       error
		wantCode     codes.Code
		forbidSubstr string
	}{
		{
			name:     "profile not found -> NotFound",
			svcErr:   service.ErrProfileNotFound,
			wantCode: codes.NotFound,
		},
		{
			name:     "invalid input -> InvalidArgument",
			svcErr:   shaerrors.ErrInvalidInput,
			wantCode: codes.InvalidArgument,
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
			srv := newTestProfileServer(&mockProfileService{
				getProfileFn: func(ctx context.Context) (*model.Profile, error) {
					return nil, tt.svcErr
				},
			})

			_, err := srv.GetProfile(context.Background(), &pb.GetProfileRequest{})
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

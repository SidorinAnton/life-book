package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb "github.com/SidorinAnton/life-book/proto/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockProfileClient struct {
	getProfileFn    func(ctx context.Context, in *pb.GetProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error)
	updateProfileFn func(ctx context.Context, in *pb.UpdateProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error)
}

func (m *mockProfileClient) GetProfile(ctx context.Context, in *pb.GetProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
	return m.getProfileFn(ctx, in, opts...)
}

func (m *mockProfileClient) UpdateProfile(ctx context.Context, in *pb.UpdateProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
	return m.updateProfileFn(ctx, in, opts...)
}

func newTestProfileHandler(client ProfileClient) *ProfileHandler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewProfileHandler(client, log)
}

func TestProfileHandler_Get_Success(t *testing.T) {
	avatar := "https://example.com/avatar.png"
	birthDate := "1995-04-12"
	sex := "female"
	height := 168.5
	kcal := int32(2000)
	idealWeight := 60.0
	activity := "moderate"

	client := &mockProfileClient{
		getProfileFn: func(ctx context.Context, in *pb.GetProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
			if in == nil {
				t.Fatal("expected non-nil GetProfileRequest")
			}
			return &pb.ProfileResponse{
				Profile: &pb.Profile{
					Id:              "22222222-2222-2222-2222-222222222222",
					UserId:          "11111111-1111-1111-1111-111111111111",
					DisplayName:     "Alice",
					AvatarUrl:       &avatar,
					BirthDate:       &birthDate,
					Sex:             &sex,
					HeightCm:        &height,
					Timezone:        "Europe/Moscow",
					Locale:          "ru",
					DailyKcalTarget: &kcal,
					IdealWeightKg:   &idealWeight,
					ActivityLevel:   &activity,
				},
			}, nil
		},
	}

	h := newTestProfileHandler(client)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	rec := httptest.NewRecorder()

	h.Get(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got profileResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Profile == nil {
		t.Fatal("expected non-nil profile in response")
	}
	if got.Profile.ID != "22222222-2222-2222-2222-222222222222" || got.Profile.UserID != "11111111-1111-1111-1111-111111111111" {
		t.Errorf("unexpected ids in response: %+v", got.Profile)
	}
	if got.Profile.DisplayName != "Alice" || got.Profile.Timezone != "Europe/Moscow" || got.Profile.Locale != "ru" {
		t.Errorf("unexpected core fields in response: %+v", got.Profile)
	}
	if got.Profile.AvatarURL == nil || *got.Profile.AvatarURL != avatar {
		t.Errorf("unexpected avatar_url: %+v", got.Profile.AvatarURL)
	}
	if got.Profile.BirthDate == nil || *got.Profile.BirthDate != birthDate {
		t.Errorf("unexpected birth_date: %+v", got.Profile.BirthDate)
	}
}

func TestProfileHandler_PatchUpdate_Success(t *testing.T) {
	client := &mockProfileClient{
		updateProfileFn: func(ctx context.Context, in *pb.UpdateProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
			if in.DisplayName == nil || *in.DisplayName != "Alice Updated" {
				t.Errorf("unexpected display_name in grpc request: %+v", in.DisplayName)
			}
			if in.Timezone == nil || *in.Timezone != "Europe/Berlin" {
				t.Errorf("unexpected timezone in grpc request: %+v", in.Timezone)
			}
			if in.AvatarUrl != nil {
				t.Errorf("expected nil avatar_url for omitted field, got %q", *in.AvatarUrl)
			}

			tz := *in.Timezone
			return &pb.ProfileResponse{
				Profile: &pb.Profile{
					Id:          "22222222-2222-2222-2222-222222222222",
					UserId:      "11111111-1111-1111-1111-111111111111",
					DisplayName: *in.DisplayName,
					Timezone:    tz,
					Locale:      "ru",
				},
			}, nil
		},
	}

	h := newTestProfileHandler(client)
	payload := `{"display_name":"Alice Updated","timezone":"Europe/Berlin"}`
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me", strings.NewReader(payload))
	rec := httptest.NewRecorder()

	h.PatchUpdate(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}

	var got profileResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Profile == nil || got.Profile.DisplayName != "Alice Updated" || got.Profile.Timezone != "Europe/Berlin" {
		t.Errorf("unexpected updated profile: %+v", got.Profile)
	}
}

func TestProfileHandler_PatchUpdate_InvalidJSON(t *testing.T) {
	called := false
	client := &mockProfileClient{
		updateProfileFn: func(ctx context.Context, in *pb.UpdateProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
			called = true
			return nil, nil
		},
	}

	h := newTestProfileHandler(client)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me", strings.NewReader(`{invalid-json`))
	rec := httptest.NewRecorder()

	h.PatchUpdate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if called {
		t.Fatal("expected gRPC UpdateProfile not to be called on invalid JSON")
	}
}

func TestProfileHandler_GRPCErrorMapping(t *testing.T) {
	const internalSecret = "secret-db-connection-string-leaked"

	tests := []struct {
		name         string
		grpcErr      error
		wantHTTPCode int
		forbidSubstr string
	}{
		{
			name:         "InvalidArgument -> 400",
			grpcErr:      status.Error(codes.InvalidArgument, "invalid timezone"),
			wantHTTPCode: http.StatusBadRequest,
		},
		{
			name:         "Unauthenticated -> 401",
			grpcErr:      status.Error(codes.Unauthenticated, "missing user id"),
			wantHTTPCode: http.StatusUnauthorized,
		},
		{
			name:         "NotFound -> 404",
			grpcErr:      status.Error(codes.NotFound, "profile not found"),
			wantHTTPCode: http.StatusNotFound,
		},
		{
			name:         "Internal -> 500 without leaking details",
			grpcErr:      status.Error(codes.Internal, internalSecret),
			wantHTTPCode: http.StatusInternalServerError,
			forbidSubstr: internalSecret,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockProfileClient{
				getProfileFn: func(ctx context.Context, in *pb.GetProfileRequest, opts ...grpc.CallOption) (*pb.ProfileResponse, error) {
					return nil, tc.grpcErr
				},
			}

			h := newTestProfileHandler(client)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
			rec := httptest.NewRecorder()

			h.Get(rec, req)

			if rec.Code != tc.wantHTTPCode {
				t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, tc.wantHTTPCode, rec.Body.String())
			}
			if tc.forbidSubstr != "" && strings.Contains(rec.Body.String(), tc.forbidSubstr) {
				t.Fatalf("response leaked internal error detail %q: %s", tc.forbidSubstr, rec.Body.String())
			}
		})
	}
}

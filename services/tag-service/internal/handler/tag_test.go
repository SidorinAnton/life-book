package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	pb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockTagService struct {
	createTagFn func(ctx context.Context, params service.CreateTagParams) (*model.Tag, error)
	getTagFn    func(ctx context.Context, tagID uuid.UUID) (*model.Tag, error)
	listTagsFn  func(ctx context.Context, filter service.ListTagsFilter) ([]*model.Tag, error)
	updateTagFn func(ctx context.Context, tagID uuid.UUID, params service.UpdateTagParams) (*model.Tag, error)
	deleteTagFn func(ctx context.Context, tagID uuid.UUID) error
}

func (m *mockTagService) CreateTag(ctx context.Context, params service.CreateTagParams) (*model.Tag, error) {
	return m.createTagFn(ctx, params)
}
func (m *mockTagService) GetTag(ctx context.Context, tagID uuid.UUID) (*model.Tag, error) {
	return m.getTagFn(ctx, tagID)
}
func (m *mockTagService) ListTags(ctx context.Context, filter service.ListTagsFilter) ([]*model.Tag, error) {
	return m.listTagsFn(ctx, filter)
}
func (m *mockTagService) UpdateTag(ctx context.Context, tagID uuid.UUID, params service.UpdateTagParams) (*model.Tag, error) {
	return m.updateTagFn(ctx, tagID, params)
}
func (m *mockTagService) DeleteTag(ctx context.Context, tagID uuid.UUID) error {
	return m.deleteTagFn(ctx, tagID)
}

func newTestTagServer(svc TagService) *TagServer {
	return NewTagServer(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestTagServer_CreateAndGetTag_Success(t *testing.T) {
	tagID := uuid.New()
	userID := uuid.New()
	now := time.Now().UTC()

	srv := newTestTagServer(&mockTagService{
		createTagFn: func(ctx context.Context, params service.CreateTagParams) (*model.Tag, error) {
			if params.Name != "Work" {
				t.Fatalf("Name: got %q", params.Name)
			}
			return &model.Tag{
				ID: tagID, UserID: userID, Name: "Work", Slug: "work", CreatedAt: now, UpdatedAt: now,
			}, nil
		},
		getTagFn: func(ctx context.Context, id uuid.UUID) (*model.Tag, error) {
			if id != tagID {
				t.Fatalf("tagID: got %v", id)
			}
			return &model.Tag{
				ID: tagID, UserID: userID, Name: "Work", Slug: "work", CreatedAt: now, UpdatedAt: now,
			}, nil
		},
	})

	created, err := srv.CreateTag(context.Background(), &pb.CreateTagRequest{Name: "Work"})
	if err != nil || created.GetTag().GetId() != tagID.String() {
		t.Fatalf("CreateTag: resp=%+v err=%v", created, err)
	}

	got, err := srv.GetTag(context.Background(), &pb.GetTagRequest{TagId: tagID.String()})
	if err != nil || got.GetTag().GetSlug() != "work" {
		t.Fatalf("GetTag: resp=%+v err=%v", got, err)
	}
}

func TestTagServer_UpdateTag_ClearAndConflictValidation(t *testing.T) {
	tagID := uuid.New()
	color := "#000000"
	clearColor := true

	srv := newTestTagServer(&mockTagService{
		updateTagFn: func(ctx context.Context, id uuid.UUID, params service.UpdateTagParams) (*model.Tag, error) {
			t.Fatal("service must not be called when color and clear_color are both set")
			return nil, nil
		},
	})

	_, err := srv.UpdateTag(context.Background(), &pb.UpdateTagRequest{
		TagId:      tagID.String(),
		Color:      &color,
		ClearColor: &clearColor,
	})
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.InvalidArgument {
		t.Fatalf("got err=%v code=%v, want InvalidArgument", err, st.Code())
	}
}

func TestTagServer_ErrorMapping(t *testing.T) {
	tagID := uuid.New().String()

	tests := []struct {
		name     string
		svcErr   error
		wantCode codes.Code
	}{
		{name: "not found", svcErr: service.ErrTagNotFound, wantCode: codes.NotFound},
		{name: "already exists", svcErr: service.ErrTagAlreadyExists, wantCode: codes.AlreadyExists},
		{name: "empty update", svcErr: service.ErrEmptyTagUpdate, wantCode: codes.InvalidArgument},
		{name: "cycle", svcErr: service.ErrInvalidTagCycle, wantCode: codes.InvalidArgument},
		{name: "invalid input", svcErr: shaerrors.ErrInvalidInput, wantCode: codes.InvalidArgument},
		{name: "internal", svcErr: errors.New("db boom"), wantCode: codes.Internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestTagServer(&mockTagService{
				deleteTagFn: func(ctx context.Context, id uuid.UUID) error { return tt.svcErr },
			})
			_, err := srv.DeleteTag(context.Background(), &pb.DeleteTagRequest{TagId: tagID})
			st, ok := status.FromError(err)
			if !ok || st.Code() != tt.wantCode {
				t.Fatalf("got err=%v code=%v, want %v", err, st.Code(), tt.wantCode)
			}
		})
	}
}

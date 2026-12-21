package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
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

type mockEntityTagService struct {
	listTagsByEntityFn  func(ctx context.Context, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error)
	listEntitiesByTagFn func(ctx context.Context, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error)
}

func (m *mockEntityTagService) ListTagsByEntity(ctx context.Context, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error) {
	if m.listTagsByEntityFn == nil {
		return nil, errors.New("unexpected ListTagsByEntity call")
	}
	return m.listTagsByEntityFn(ctx, entityType, entityID)
}

func (m *mockEntityTagService) ListEntitiesByTag(ctx context.Context, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error) {
	if m.listEntitiesByTagFn == nil {
		return nil, errors.New("unexpected ListEntitiesByTag call")
	}
	return m.listEntitiesByTagFn(ctx, tagID, entityType)
}

func newTestEntityTagServer(svc EntityTagService) *EntityTagServer {
	return NewEntityTagServer(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestEntityTagServer_ListTagsByEntity_Success(t *testing.T) {
	userID := uuid.New()
	entityID := uuid.New()
	tagID := uuid.New()
	parentID := uuid.New()
	now := time.Now().UTC()
	color := "#ef5350"
	icon := "heart"

	srv := newTestEntityTagServer(&mockEntityTagService{
		listTagsByEntityFn: func(ctx context.Context, entityType model.EntityType, eid uuid.UUID) ([]*model.Tag, error) {
			if entityType != model.EntityTypeGoal || eid != entityID {
				t.Fatalf("unexpected args: entityType=%q eid=%v", entityType, eid)
			}
			return []*model.Tag{
				{
					ID:        tagID,
					UserID:    userID,
					Name:      "Здоровье",
					Slug:      "health",
					Color:     &color,
					Icon:      &icon,
					ParentID:  &parentID,
					IsSystem:  true,
					SortOrder: 10,
					CreatedAt: now,
					UpdatedAt: now,
				},
			}, nil
		},
	})

	resp, err := srv.ListTagsByEntity(context.Background(), &pb.ListTagsByEntityRequest{
		EntityType: string(model.EntityTypeGoal),
		EntityId:   entityID.String(),
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(resp.GetTags()) != 1 {
		t.Fatalf("expected 1 tag, got %d", len(resp.GetTags()))
	}
	got := resp.GetTags()[0]
	if got.GetId() != tagID.String() || got.GetUserId() != userID.String() || got.GetParentId() != parentID.String() {
		t.Errorf("unexpected tag IDs: %+v", got)
	}
	if got.GetName() != "Здоровье" || got.GetSlug() != "health" || !got.GetIsSystem() {
		t.Errorf("unexpected tag fields: %+v", got)
	}
}

func TestEntityTagServer_ListEntitiesByTag_Success(t *testing.T) {
	linkID := uuid.New()
	userID := uuid.New()
	tagID := uuid.New()
	entityID := uuid.New()
	now := time.Now().UTC()

	srv := newTestEntityTagServer(&mockEntityTagService{
		listEntitiesByTagFn: func(ctx context.Context, tid uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error) {
			if tid != tagID || entityType != model.EntityTypeHabit {
				t.Fatalf("unexpected args: tid=%v entityType=%q", tid, entityType)
			}
			return []*model.EntityTag{
				{
					ID:         linkID,
					UserID:     userID,
					TagID:      tagID,
					EntityType: model.EntityTypeHabit,
					EntityID:   entityID,
					CreatedAt:  now,
				},
			}, nil
		},
	})

	resp, err := srv.ListEntitiesByTag(context.Background(), &pb.ListEntitiesByTagRequest{
		TagId:      tagID.String(),
		EntityType: string(model.EntityTypeHabit),
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(resp.GetEntityTags()) != 1 {
		t.Fatalf("expected 1 entity_tag, got %d", len(resp.GetEntityTags()))
	}
	got := resp.GetEntityTags()[0]
	if got.GetId() != linkID.String() || got.GetTagId() != tagID.String() || got.GetEntityId() != entityID.String() {
		t.Errorf("unexpected entity_tag: %+v", got)
	}
	if got.GetEntityType() != string(model.EntityTypeHabit) {
		t.Errorf("entity_type: got %q, want %q", got.GetEntityType(), model.EntityTypeHabit)
	}
}

func TestEntityTagServer_InvalidRequests(t *testing.T) {
	srv := newTestEntityTagServer(&mockEntityTagService{
		listTagsByEntityFn: func(ctx context.Context, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error) {
			t.Fatal("ListTagsByEntity service must not be called on invalid request")
			return nil, nil
		},
		listEntitiesByTagFn: func(ctx context.Context, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error) {
			t.Fatal("ListEntitiesByTag service must not be called on invalid request")
			return nil, nil
		},
	})

	t.Run("ListTagsByEntity nil request", func(t *testing.T) {
		_, err := srv.ListTagsByEntity(context.Background(), nil)
		assertGRPCCode(t, err, codes.InvalidArgument)
	})

	t.Run("ListTagsByEntity invalid entity_id", func(t *testing.T) {
		_, err := srv.ListTagsByEntity(context.Background(), &pb.ListTagsByEntityRequest{
			EntityType: "goal",
			EntityId:   "not-a-uuid",
		})
		assertGRPCCode(t, err, codes.InvalidArgument)
	})

	t.Run("ListEntitiesByTag nil request", func(t *testing.T) {
		_, err := srv.ListEntitiesByTag(context.Background(), nil)
		assertGRPCCode(t, err, codes.InvalidArgument)
	})

	t.Run("ListEntitiesByTag empty tag_id", func(t *testing.T) {
		_, err := srv.ListEntitiesByTag(context.Background(), &pb.ListEntitiesByTagRequest{
			TagId:      "   ",
			EntityType: "habit",
		})
		assertGRPCCode(t, err, codes.InvalidArgument)
	})
}

func TestEntityTagServer_ErrorMapping(t *testing.T) {
	const secretDBErr = "pq: connection refused to postgres-prod.internal:5432"
	entityID := uuid.New().String()

	tests := []struct {
		name         string
		svcErr       error
		wantCode     codes.Code
		forbidSubstr string
	}{
		{name: "tag not found", svcErr: service.ErrTagNotFound, wantCode: codes.NotFound},
		{name: "entity tag not found", svcErr: service.ErrEntityTagNotFound, wantCode: codes.NotFound},
		{name: "invalid input", svcErr: shaerrors.ErrInvalidInput, wantCode: codes.InvalidArgument},
		{name: "internal without leaking details", svcErr: errors.New(secretDBErr), wantCode: codes.Internal, forbidSubstr: "postgres-prod.internal"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestEntityTagServer(&mockEntityTagService{
				listTagsByEntityFn: func(ctx context.Context, entityType model.EntityType, eid uuid.UUID) ([]*model.Tag, error) {
					return nil, tt.svcErr
				},
			})

			_, err := srv.ListTagsByEntity(context.Background(), &pb.ListTagsByEntityRequest{
				EntityType: "goal",
				EntityId:   entityID,
			})
			assertGRPCCode(t, err, tt.wantCode)
			if tt.forbidSubstr != "" && strings.Contains(status.Convert(err).Message(), tt.forbidSubstr) {
				t.Errorf("internal error leaked in grpc status message: %q", status.Convert(err).Message())
			}
		})
	}
}

func assertGRPCCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected gRPC error with code %v, got nil", want)
	}
	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T: %v", err, err)
	}
	if st.Code() != want {
		t.Fatalf("grpc code: got %v, want %v (message=%q)", st.Code(), want, st.Message())
	}
}

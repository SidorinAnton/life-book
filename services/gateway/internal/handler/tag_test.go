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
	"time"

	tagpb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockTagClient struct {
	createTagFn func(ctx context.Context, in *tagpb.CreateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	getTagFn    func(ctx context.Context, in *tagpb.GetTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	listTagsFn  func(ctx context.Context, in *tagpb.ListTagsRequest, opts ...grpc.CallOption) (*tagpb.ListTagsResponse, error)
	updateTagFn func(ctx context.Context, in *tagpb.UpdateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	deleteTagFn func(ctx context.Context, in *tagpb.DeleteTagRequest, opts ...grpc.CallOption) (*tagpb.EmptyResponse, error)
}

func (m *mockTagClient) CreateTag(ctx context.Context, in *tagpb.CreateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
	return m.createTagFn(ctx, in, opts...)
}
func (m *mockTagClient) GetTag(ctx context.Context, in *tagpb.GetTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
	return m.getTagFn(ctx, in, opts...)
}
func (m *mockTagClient) ListTags(ctx context.Context, in *tagpb.ListTagsRequest, opts ...grpc.CallOption) (*tagpb.ListTagsResponse, error) {
	return m.listTagsFn(ctx, in, opts...)
}
func (m *mockTagClient) UpdateTag(ctx context.Context, in *tagpb.UpdateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
	return m.updateTagFn(ctx, in, opts...)
}
func (m *mockTagClient) DeleteTag(ctx context.Context, in *tagpb.DeleteTagRequest, opts ...grpc.CallOption) (*tagpb.EmptyResponse, error) {
	return m.deleteTagFn(ctx, in, opts...)
}

type mockEntityTagClient struct {
	listTagsByEntityFn  func(ctx context.Context, in *tagpb.ListTagsByEntityRequest, opts ...grpc.CallOption) (*tagpb.ListTagsByEntityResponse, error)
	listEntitiesByTagFn func(ctx context.Context, in *tagpb.ListEntitiesByTagRequest, opts ...grpc.CallOption) (*tagpb.ListEntitiesByTagResponse, error)
}

func (m *mockEntityTagClient) ListTagsByEntity(ctx context.Context, in *tagpb.ListTagsByEntityRequest, opts ...grpc.CallOption) (*tagpb.ListTagsByEntityResponse, error) {
	return m.listTagsByEntityFn(ctx, in, opts...)
}
func (m *mockEntityTagClient) ListEntitiesByTag(ctx context.Context, in *tagpb.ListEntitiesByTagRequest, opts ...grpc.CallOption) (*tagpb.ListEntitiesByTagResponse, error) {
	return m.listEntitiesByTagFn(ctx, in, opts...)
}

func newTestTagHandler(tags TagClient, links EntityTagClient) *TagHandler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewTagHandler(tags, links, log)
}

func TestTagHandler_Create_SuccessAndInvalidJSON(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	color := "#ef5350"
	icon := "heart"
	parentID := "00000000-0000-0000-0000-000000000099"
	sortOrder := int32(10)

	client := &mockTagClient{
		createTagFn: func(ctx context.Context, in *tagpb.CreateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
			if in.GetName() != "Кардио" || in.GetSortOrder() != 10 {
				t.Fatalf("unexpected gRPC CreateTag request: %+v", in)
			}
			return &tagpb.TagResponse{
				Tag: &tagpb.Tag{
					Id:        "tag-1",
					UserId:    "user-1",
					Name:      "Кардио",
					Slug:      "kardio",
					Color:     &color,
					Icon:      &icon,
					ParentId:  &parentID,
					IsSystem:  false,
					SortOrder: sortOrder,
					CreatedAt: timestamppb.New(now),
					UpdatedAt: timestamppb.New(now),
				},
			}, nil
		},
	}

	h := newTestTagHandler(client, nil)

	body := `{"name":"Кардио","color":"#ef5350","icon":"heart","parent_id":"00000000-0000-0000-0000-000000000099","sort_order":10}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tags", strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}

	var got tagResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Tag == nil || got.Tag.ID != "tag-1" || got.Tag.Slug != "kardio" {
		t.Fatalf("unexpected tag response: %+v", got.Tag)
	}

	// Невалидный JSON не должен вызывать gRPC.
	called := false
	badClient := &mockTagClient{
		createTagFn: func(ctx context.Context, in *tagpb.CreateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
			called = true
			return nil, nil
		},
	}
	hBad := newTestTagHandler(badClient, nil)
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/tags", strings.NewReader(`{broken`))
	badRec := httptest.NewRecorder()
	hBad.Create(badRec, badReq)

	if badRec.Code != http.StatusBadRequest || called {
		t.Fatalf("invalid json: status=%d called=%v", badRec.Code, called)
	}
}

func TestTagHandler_Get_MissingPathIDAndSuccess(t *testing.T) {
	client := &mockTagClient{
		getTagFn: func(ctx context.Context, in *tagpb.GetTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
			if in.GetTagId() != "tag-42" {
				t.Fatalf("unexpected tag_id: %q", in.GetTagId())
			}
			return &tagpb.TagResponse{
				Tag: &tagpb.Tag{Id: "tag-42", UserId: "user-1", Name: "Work", Slug: "work"},
			}, nil
		},
	}
	h := newTestTagHandler(client, nil)

	// Пустой path value.
	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/tags/", nil)
	recEmpty := httptest.NewRecorder()
	h.Get(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusBadRequest {
		t.Fatalf("empty id: got %d, want 400", recEmpty.Code)
	}

	// Успешный запрос с PathValue.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tags/tag-42", nil)
	req.SetPathValue("id", "tag-42")
	rec := httptest.NewRecorder()
	h.Get(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get tag: got %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
}

func TestTagHandler_List_QueryFiltersAndValidation(t *testing.T) {
	parentID := "parent-1"
	client := &mockTagClient{
		listTagsFn: func(ctx context.Context, in *tagpb.ListTagsRequest, opts ...grpc.CallOption) (*tagpb.ListTagsResponse, error) {
			if in.GetParentId() != parentID || !in.GetIsSystem() {
				t.Fatalf("unexpected filters: %+v", in)
			}
			return &tagpb.ListTagsResponse{
				Tags: []*tagpb.Tag{
					{Id: "t1", UserId: "u1", Name: "Health", Slug: "health", IsSystem: true, ParentId: &parentID},
				},
			}, nil
		},
	}
	h := newTestTagHandler(client, nil)

	// Некорректный is_system.
	badReq := httptest.NewRequest(http.MethodGet, "/api/v1/tags?is_system=maybe", nil)
	badRec := httptest.NewRecorder()
	h.List(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad is_system: got %d, want 400", badRec.Code)
	}

	// Валидные фильтры.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tags?parent_id=parent-1&is_system=true", nil)
	rec := httptest.NewRecorder()
	h.List(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list tags: got %d, want 200", rec.Code)
	}

	var got listTagsResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil || len(got.Tags) != 1 {
		t.Fatalf("unexpected list response: got=%+v err=%v", got, err)
	}
}

func TestTagHandler_PatchUpdate_And_Delete(t *testing.T) {
	clearColor := true
	newName := "Updated"

	client := &mockTagClient{
		updateTagFn: func(ctx context.Context, in *tagpb.UpdateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
			if in.GetTagId() != "tag-1" || in.GetName() != "Updated" || !in.GetClearColor() {
				t.Fatalf("unexpected UpdateTag req: %+v", in)
			}
			return &tagpb.TagResponse{
				Tag: &tagpb.Tag{Id: "tag-1", UserId: "u1", Name: "Updated", Slug: "updated"},
			}, nil
		},
		deleteTagFn: func(ctx context.Context, in *tagpb.DeleteTagRequest, opts ...grpc.CallOption) (*tagpb.EmptyResponse, error) {
			if in.GetTagId() != "tag-1" {
				t.Fatalf("unexpected DeleteTag req: %+v", in)
			}
			return &tagpb.EmptyResponse{}, nil
		},
	}
	h := newTestTagHandler(client, nil)

	patchBody, _ := json.Marshal(updateTagBody{Name: &newName, ClearColor: &clearColor})
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/v1/tags/tag-1", strings.NewReader(string(patchBody)))
	patchReq.SetPathValue("id", "tag-1")
	patchRec := httptest.NewRecorder()
	h.PatchUpdate(patchRec, patchReq)
	if patchRec.Code != http.StatusOK {
		t.Fatalf("patch: got %d, want 200", patchRec.Code)
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/tags/tag-1", nil)
	delReq.SetPathValue("id", "tag-1")
	delRec := httptest.NewRecorder()
	h.Delete(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", delRec.Code)
	}
}

func TestTagHandler_EntityTagEndpoints_And_NotImplemented(t *testing.T) {
	// 1. links == nil -> 501.
	hNil := newTestTagHandler(&mockTagClient{}, nil)
	r1 := httptest.NewRequest(http.MethodGet, "/api/v1/tags/entities?entity_type=goal&entity_id=e1", nil)
	w1 := httptest.NewRecorder()
	hNil.ListByEntity(w1, r1)
	if w1.Code != http.StatusNotImplemented {
		t.Fatalf("ListByEntity nil client: got %d, want 501", w1.Code)
	}

	// 2. Неполные query-параметры -> 400.
	links := &mockEntityTagClient{
		listTagsByEntityFn: func(ctx context.Context, in *tagpb.ListTagsByEntityRequest, opts ...grpc.CallOption) (*tagpb.ListTagsByEntityResponse, error) {
			return &tagpb.ListTagsByEntityResponse{
				Tags: []*tagpb.Tag{{Id: "t1", UserId: "u1", Name: "Health", Slug: "health"}},
			}, nil
		},
		listEntitiesByTagFn: func(ctx context.Context, in *tagpb.ListEntitiesByTagRequest, opts ...grpc.CallOption) (*tagpb.ListEntitiesByTagResponse, error) {
			return &tagpb.ListEntitiesByTagResponse{
				EntityTags: []*tagpb.EntityTag{{Id: "et1", UserId: "u1", TagId: "t1", EntityType: "goal", EntityId: "e1"}},
			}, nil
		},
	}
	h := newTestTagHandler(&mockTagClient{}, links)

	rBad := httptest.NewRequest(http.MethodGet, "/api/v1/tags/entities?entity_type=goal", nil)
	wBad := httptest.NewRecorder()
	h.ListByEntity(wBad, rBad)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("missing entity_id: got %d, want 400", wBad.Code)
	}

	rOK := httptest.NewRequest(http.MethodGet, "/api/v1/tags/entities?entity_type=goal&entity_id=e1", nil)
	wOK := httptest.NewRecorder()
	h.ListByEntity(wOK, rOK)
	if wOK.Code != http.StatusOK {
		t.Fatalf("ListByEntity ok: got %d, want 200", wOK.Code)
	}

	rEnt := httptest.NewRequest(http.MethodGet, "/api/v1/tags/t1/entities?entity_type=goal", nil)
	rEnt.SetPathValue("id", "t1")
	wEnt := httptest.NewRecorder()
	h.ListEntitiesByTag(wEnt, rEnt)
	if wEnt.Code != http.StatusOK {
		t.Fatalf("ListEntitiesByTag ok: got %d, want 200", wEnt.Code)
	}
}

func TestTagHandler_GRPCErrorMapping(t *testing.T) {
	const leaked = "internal-postgres-dsn-secret"

	tests := []struct {
		name         string
		grpcErr      error
		wantHTTP     int
		forbidSubstr string
	}{
		{name: "AlreadyExists -> 409", grpcErr: status.Error(codes.AlreadyExists, "slug exists"), wantHTTP: http.StatusConflict},
		{name: "NotFound -> 404", grpcErr: status.Error(codes.NotFound, "tag not found"), wantHTTP: http.StatusNotFound},
		{name: "InvalidArgument -> 400", grpcErr: status.Error(codes.InvalidArgument, "bad input"), wantHTTP: http.StatusBadRequest},
		{name: "Internal -> 500 redacted", grpcErr: status.Error(codes.Internal, leaked), wantHTTP: http.StatusInternalServerError, forbidSubstr: leaked},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client := &mockTagClient{
				getTagFn: func(ctx context.Context, in *tagpb.GetTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error) {
					return nil, tc.grpcErr
				},
			}
			h := newTestTagHandler(client, nil)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/tags/t1", nil)
			req.SetPathValue("id", "t1")
			rec := httptest.NewRecorder()

			h.Get(rec, req)

			if rec.Code != tc.wantHTTP {
				t.Fatalf("status: got %d, want %d (body=%s)", rec.Code, tc.wantHTTP, rec.Body.String())
			}
			if tc.forbidSubstr != "" && strings.Contains(rec.Body.String(), tc.forbidSubstr) {
				t.Fatalf("leaked internal detail %q in response: %s", tc.forbidSubstr, rec.Body.String())
			}
		})
	}
}

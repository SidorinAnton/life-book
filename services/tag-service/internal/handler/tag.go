package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	pb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/db"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/SidorinAnton/life-book/shared/shaerrors"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TagService — минимальный интерфейс бизнес-логики для gRPC-хендлера тегов.
type TagService interface {
	CreateTag(ctx context.Context, params service.CreateTagParams) (*model.Tag, error)
	GetTag(ctx context.Context, tagID uuid.UUID) (*model.Tag, error)
	ListTags(ctx context.Context, filter service.ListTagsFilter) ([]*model.Tag, error)
	UpdateTag(ctx context.Context, tagID uuid.UUID, params service.UpdateTagParams) (*model.Tag, error)
	DeleteTag(ctx context.Context, tagID uuid.UUID) error
}

type TagServer struct {
	pb.UnimplementedTagServiceServer

	tags TagService
	log  *slog.Logger
}

func NewTagServer(tags TagService, log *slog.Logger) *TagServer {
	return &TagServer{tags: tags, log: log}
}

func (s *TagServer) CreateTag(ctx context.Context, req *pb.CreateTagRequest) (*pb.TagResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	var parentID *uuid.UUID
	if req.ParentId != nil {
		parsed, err := parseUUID(*req.ParentId, "parent_id")
		if err != nil {
			return nil, s.mapError(ctx, err, "create tag")
		}
		parentID = &parsed
	}

	created, err := s.tags.CreateTag(ctx, service.CreateTagParams{
		Name:      req.GetName(),
		Slug:      req.Slug,
		Color:     req.Color,
		Icon:      req.Icon,
		ParentID:  parentID,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		return nil, s.mapError(ctx, err, "create tag")
	}
	return toTagResponse(created), nil
}

func (s *TagServer) GetTag(ctx context.Context, req *pb.GetTagRequest) (*pb.TagResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	tagID, err := parseUUID(req.GetTagId(), "tag_id")
	if err != nil {
		return nil, s.mapError(ctx, err, "get tag")
	}

	tag, err := s.tags.GetTag(ctx, tagID)
	if err != nil {
		return nil, s.mapError(ctx, err, "get tag")
	}
	return toTagResponse(tag), nil
}

func (s *TagServer) ListTags(ctx context.Context, req *pb.ListTagsRequest) (*pb.ListTagsResponse, error) {
	var filter service.ListTagsFilter
	if req != nil {
		if req.ParentId != nil {
			parsed, err := parseUUID(*req.ParentId, "parent_id")
			if err != nil {
				return nil, s.mapError(ctx, err, "list tags")
			}
			filter.ParentID = &parsed
		}
		filter.IsSystem = req.IsSystem
	}

	tags, err := s.tags.ListTags(ctx, filter)
	if err != nil {
		return nil, s.mapError(ctx, err, "list tags")
	}

	out := make([]*pb.Tag, 0, len(tags))
	for _, t := range tags {
		out = append(out, toProtoTag(t))
	}
	return &pb.ListTagsResponse{Tags: out}, nil
}

func (s *TagServer) UpdateTag(ctx context.Context, req *pb.UpdateTagRequest) (*pb.TagResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	tagID, err := parseUUID(req.GetTagId(), "tag_id")
	if err != nil {
		return nil, s.mapError(ctx, err, "update tag")
	}

	params, err := toUpdateTagParams(req)
	if err != nil {
		return nil, s.mapError(ctx, err, "update tag")
	}

	updated, err := s.tags.UpdateTag(ctx, tagID, params)
	if err != nil {
		return nil, s.mapError(ctx, err, "update tag")
	}
	return toTagResponse(updated), nil
}

func (s *TagServer) DeleteTag(ctx context.Context, req *pb.DeleteTagRequest) (*pb.EmptyResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	tagID, err := parseUUID(req.GetTagId(), "tag_id")
	if err != nil {
		return nil, s.mapError(ctx, err, "delete tag")
	}

	if err := s.tags.DeleteTag(ctx, tagID); err != nil {
		return nil, s.mapError(ctx, err, "delete tag")
	}
	return &pb.EmptyResponse{}, nil
}

func (s *TagServer) mapError(ctx context.Context, err error, op string) error {
	switch {
	case errors.Is(err, service.ErrTagNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, service.ErrTagAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, service.ErrEmptyTagUpdate),
		errors.Is(err, service.ErrInvalidTagCycle):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return grpcx.MapError(err)
	}
}

func toUpdateTagParams(req *pb.UpdateTagRequest) (service.UpdateTagParams, error) {
	var params service.UpdateTagParams

	if req.Name != nil {
		params.Name = db.Some(req.GetName())
	}
	if req.Slug != nil {
		params.Slug = db.Some(req.GetSlug())
	}

	colorOpt, err := buildOptionalStringWithClear(req.Color, req.GetClearColor(), "color")
	if err != nil {
		return params, err
	}
	params.Color = colorOpt

	iconOpt, err := buildOptionalStringWithClear(req.Icon, req.GetClearIcon(), "icon")
	if err != nil {
		return params, err
	}
	params.Icon = iconOpt

	parentOpt, err := buildOptionalUUIDWithClear(req.ParentId, req.GetClearParentId(), "parent_id")
	if err != nil {
		return params, err
	}
	params.ParentID = parentOpt

	if req.SortOrder != nil {
		params.SortOrder = db.Some(req.GetSortOrder())
	}

	return params, nil
}

func buildOptionalStringWithClear(val *string, clear bool, field string) (db.Optional[string], error) {
	if clear && val != nil {
		return db.None[string](), fmt.Errorf("%w: cannot set and clear %s simultaneously", shaerrors.ErrInvalidInput, field)
	}
	if clear {
		return db.Null[string](), nil
	}
	if val != nil {
		return db.Some(*val), nil
	}
	return db.None[string](), nil
}

func buildOptionalUUIDWithClear(val *string, clear bool, field string) (db.Optional[uuid.UUID], error) {
	if clear && val != nil {
		return db.None[uuid.UUID](), fmt.Errorf("%w: cannot set and clear %s simultaneously", shaerrors.ErrInvalidInput, field)
	}
	if clear {
		return db.Null[uuid.UUID](), nil
	}
	if val != nil {
		parsed, err := parseUUID(*val, field)
		if err != nil {
			return db.None[uuid.UUID](), err
		}
		return db.Some(parsed), nil
	}
	return db.None[uuid.UUID](), nil
}

// TODO вынести в shared и использовать для IDшников
func parseUUID(raw, field string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return uuid.Nil, fmt.Errorf("%w: %s is required", shaerrors.ErrInvalidInput, field)
	}
	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: invalid %s format", shaerrors.ErrInvalidInput, field)
	}
	return parsed, nil
}

func toTagResponse(t *model.Tag) *pb.TagResponse {
	if t == nil {
		return nil
	}
	return &pb.TagResponse{Tag: toProtoTag(t)}
}

func toProtoTag(t *model.Tag) *pb.Tag {
	if t == nil {
		return nil
	}

	var parentID *string
	if t.ParentID != nil {
		s := t.ParentID.String()
		parentID = &s
	}

	return &pb.Tag{
		Id:        t.ID.String(),
		UserId:    t.UserID.String(),
		Name:      t.Name,
		Slug:      t.Slug,
		Color:     t.Color,
		Icon:      t.Icon,
		ParentId:  parentID,
		IsSystem:  t.IsSystem,
		SortOrder: t.SortOrder,
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
	}
}

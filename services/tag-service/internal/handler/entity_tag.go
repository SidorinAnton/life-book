package handler

import (
	"context"
	"errors"
	"log/slog"

	pb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/model"
	"github.com/SidorinAnton/life-book/services/tag-service/internal/service"
	"github.com/SidorinAnton/life-book/shared/grpcx"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// EntityTagService — минимальный интерфейс бизнес-логики для gRPC-хендлера связей.
type EntityTagService interface {
	ListTagsByEntity(ctx context.Context, entityType model.EntityType, entityID uuid.UUID) ([]*model.Tag, error)
	ListEntitiesByTag(ctx context.Context, tagID uuid.UUID, entityType model.EntityType) ([]*model.EntityTag, error)
}

type EntityTagServer struct {
	pb.UnimplementedEntityTagServiceServer

	links EntityTagService
	log   *slog.Logger
}

func NewEntityTagServer(links EntityTagService, log *slog.Logger) *EntityTagServer {
	return &EntityTagServer{links: links, log: log}
}

func (s *EntityTagServer) ListTagsByEntity(ctx context.Context, req *pb.ListTagsByEntityRequest) (*pb.ListTagsByEntityResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	entityID, err := parseUUID(req.GetEntityId(), "entity_id")
	if err != nil {
		return nil, s.mapError(ctx, err, "list tags by entity")
	}

	tags, err := s.links.ListTagsByEntity(ctx, model.EntityType(req.GetEntityType()), entityID)
	if err != nil {
		return nil, s.mapError(ctx, err, "list tags by entity")
	}

	out := make([]*pb.Tag, 0, len(tags))
	for _, t := range tags {
		out = append(out, toProtoTag(t))
	}
	return &pb.ListTagsByEntityResponse{Tags: out}, nil
}

func (s *EntityTagServer) ListEntitiesByTag(ctx context.Context, req *pb.ListEntitiesByTagRequest) (*pb.ListEntitiesByTagResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	tagID, err := parseUUID(req.GetTagId(), "tag_id")
	if err != nil {
		return nil, s.mapError(ctx, err, "list entities by tag")
	}

	links, err := s.links.ListEntitiesByTag(ctx, tagID, model.EntityType(req.GetEntityType()))
	if err != nil {
		return nil, s.mapError(ctx, err, "list entities by tag")
	}

	out := make([]*pb.EntityTag, 0, len(links))
	for _, l := range links {
		out = append(out, toProtoEntityTag(l))
	}
	return &pb.ListEntitiesByTagResponse{EntityTags: out}, nil
}

func (s *EntityTagServer) mapError(ctx context.Context, err error, op string) error {
	switch {
	case errors.Is(err, service.ErrTagNotFound),
		errors.Is(err, service.ErrEntityTagNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return grpcx.MapError(err)
	}
}

func toProtoEntityTag(et *model.EntityTag) *pb.EntityTag {
	if et == nil {
		return nil
	}

	return &pb.EntityTag{
		Id:         et.ID.String(),
		UserId:     et.UserID.String(),
		TagId:      et.TagID.String(),
		EntityType: string(et.EntityType),
		EntityId:   et.EntityID.String(),
		CreatedAt:  timestamppb.New(et.CreatedAt),
	}
}

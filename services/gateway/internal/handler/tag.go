package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	tagpb "github.com/SidorinAnton/life-book/proto/tag/v1"
	"github.com/SidorinAnton/life-book/shared/httpx"
	"google.golang.org/grpc"
)

type TagClient interface {
	CreateTag(ctx context.Context, in *tagpb.CreateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	GetTag(ctx context.Context, in *tagpb.GetTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	ListTags(ctx context.Context, in *tagpb.ListTagsRequest, opts ...grpc.CallOption) (*tagpb.ListTagsResponse, error)
	UpdateTag(ctx context.Context, in *tagpb.UpdateTagRequest, opts ...grpc.CallOption) (*tagpb.TagResponse, error)
	DeleteTag(ctx context.Context, in *tagpb.DeleteTagRequest, opts ...grpc.CallOption) (*tagpb.EmptyResponse, error)
}

type EntityTagClient interface {
	ListTagsByEntity(ctx context.Context, in *tagpb.ListTagsByEntityRequest, opts ...grpc.CallOption) (*tagpb.ListTagsByEntityResponse, error)
	ListEntitiesByTag(ctx context.Context, in *tagpb.ListEntitiesByTagRequest, opts ...grpc.CallOption) (*tagpb.ListEntitiesByTagResponse, error)
}

type TagHandler struct {
	tags  TagClient
	links EntityTagClient
	log   *slog.Logger
}

func NewTagHandler(tags TagClient, links EntityTagClient, log *slog.Logger) *TagHandler {
	return &TagHandler{tags: tags, links: links, log: log}
}

// ======= HTTP-DTO =======

type createTagBody struct {
	Name      string  `json:"name"`
	Slug      *string `json:"slug,omitempty"`
	Color     *string `json:"color,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	ParentID  *string `json:"parent_id,omitempty"`
	SortOrder *int32  `json:"sort_order,omitempty"`
}

type updateTagBody struct {
	Name          *string `json:"name,omitempty"`
	Slug          *string `json:"slug,omitempty"`
	Color         *string `json:"color,omitempty"`
	ClearColor    *bool   `json:"clear_color,omitempty"`
	Icon          *string `json:"icon,omitempty"`
	ClearIcon     *bool   `json:"clear_icon,omitempty"`
	ParentID      *string `json:"parent_id,omitempty"`
	ClearParentID *bool   `json:"clear_parent_id,omitempty"`
	SortOrder     *int32  `json:"sort_order,omitempty"`
}

type tagDTO struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Name      string  `json:"name"`
	Slug      string  `json:"slug"`
	Color     *string `json:"color,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	ParentID  *string `json:"parent_id,omitempty"`
	IsSystem  bool    `json:"is_system"`
	SortOrder int32   `json:"sort_order"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type tagResponse struct {
	Tag *tagDTO `json:"tag"`
}

type listTagsResponse struct {
	Tags []*tagDTO `json:"tags"`
}

type entityTagDTO struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	TagID      string `json:"tag_id"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	CreatedAt  string `json:"created_at"`
}

type listEntityTagsResponse struct {
	EntityTags []*entityTagDTO `json:"entity_tags"`
}

func toHTTPTag(t *tagpb.Tag) *tagDTO {
	if t == nil {
		return nil
	}

	out := &tagDTO{
		ID:        t.GetId(),
		UserID:    t.GetUserId(),
		Name:      t.GetName(),
		Slug:      t.GetSlug(),
		IsSystem:  t.GetIsSystem(),
		SortOrder: t.GetSortOrder(),
	}
	if t.Color != nil {
		v := t.GetColor()
		out.Color = &v
	}
	if t.Icon != nil {
		v := t.GetIcon()
		out.Icon = &v
	}
	if t.ParentId != nil {
		v := t.GetParentId()
		out.ParentID = &v
	}
	if ts := t.GetCreatedAt(); ts != nil {
		out.CreatedAt = ts.AsTime().UTC().Format(time.RFC3339)
	}
	if ts := t.GetUpdatedAt(); ts != nil {
		out.UpdatedAt = ts.AsTime().UTC().Format(time.RFC3339)
	}
	return out
}

func toHTTPEntityTag(et *tagpb.EntityTag) *entityTagDTO {
	if et == nil {
		return nil
	}
	out := &entityTagDTO{
		ID:         et.GetId(),
		UserID:     et.GetUserId(),
		TagID:      et.GetTagId(),
		EntityType: et.GetEntityType(),
		EntityID:   et.GetEntityId(),
	}
	if ts := et.GetCreatedAt(); ts != nil {
		out.CreatedAt = ts.AsTime().UTC().Format(time.RFC3339)
	}
	return out
}

// ======= Хендлеры =======

// Create godoc
// @Summary      Создание тега
// @Description  Создаёт пользовательский тег или подтег в рамках текущей сферы жизни.
// @Tags         tags
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      createTagBody  true  "Данные для создания тега"
// @Success      201      {object}  tagResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      409      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /tags [post]
func (h *TagHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body createTagBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	resp, err := h.tags.CreateTag(r.Context(), &tagpb.CreateTagRequest{
		Name:      body.Name,
		Slug:      body.Slug,
		Color:     body.Color,
		Icon:      body.Icon,
		ParentId:  body.ParentID,
		SortOrder: body.SortOrder,
	})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, tagResponse{Tag: toHTTPTag(resp.GetTag())})
}

// Get godoc
// @Summary      Получение тега
// @Description  Возвращает тег текущего пользователя по его идентификатору.
// @Tags         tags
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "UUID тега"
// @Success      200  {object}  tagResponse
// @Failure      400  {object}  httpx.ErrorBody
// @Failure      401  {object}  httpx.ErrorBody
// @Failure      404  {object}  httpx.ErrorBody
// @Failure      500  {object}  httpx.ErrorBody
// @Router       /tags/{id} [get]
func (h *TagHandler) Get(w http.ResponseWriter, r *http.Request) {
	tagID := r.PathValue("id")
	if tagID == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_id", "tag id is required")
		return
	}
	resp, err := h.tags.GetTag(r.Context(), &tagpb.GetTagRequest{TagId: tagID})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, tagResponse{Tag: toHTTPTag(resp.GetTag())})
}

// List godoc
// @Summary      Список тегов
// @Description  Возвращает теги текущего пользователя с опциональной фильтрацией по родителю и системному флагу.
// @Tags         tags
// @Security     BearerAuth
// @Produce      json
// @Param        parent_id  query     string  false  "UUID родительского тега"
// @Param        is_system  query     bool    false  "Фильтр по системным тегам (true/false)"
// @Success      200        {object}  listTagsResponse
// @Failure      400        {object}  httpx.ErrorBody
// @Failure      401        {object}  httpx.ErrorBody
// @Failure      500        {object}  httpx.ErrorBody
// @Router       /tags [get]
func (h *TagHandler) List(w http.ResponseWriter, r *http.Request) {
	var req tagpb.ListTagsRequest

	if rawParent := r.URL.Query().Get("parent_id"); rawParent != "" {
		req.ParentId = &rawParent
	}
	if rawSystem := r.URL.Query().Get("is_system"); rawSystem != "" {
		var isSystem bool
		switch rawSystem {
		case "true", "1":
			isSystem = true
		case "false", "0":
			isSystem = false
		default:
			httpx.WriteError(w, r, http.StatusBadRequest, "invalid_query", "is_system must be boolean")
			return
		}
		req.IsSystem = &isSystem
	}

	resp, err := h.tags.ListTags(r.Context(), &req)
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}

	out := make([]*tagDTO, 0, len(resp.GetTags()))
	for _, t := range resp.GetTags() {
		out = append(out, toHTTPTag(t))
	}
	httpx.WriteJSON(w, http.StatusOK, listTagsResponse{Tags: out})
}

// PatchUpdate godoc
// @Summary      Обновление тега
// @Description  Частично обновляет поля тега и/или сбрасывает опциональные значения через clear_*.
// @Tags         tags
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      string         true  "UUID тега"
// @Param        request  body      updateTagBody  true  "Поля для частичного обновления тега"
// @Success      200      {object}  tagResponse
// @Failure      400      {object}  httpx.ErrorBody
// @Failure      401      {object}  httpx.ErrorBody
// @Failure      404      {object}  httpx.ErrorBody
// @Failure      409      {object}  httpx.ErrorBody
// @Failure      500      {object}  httpx.ErrorBody
// @Router       /tags/{id} [patch]
func (h *TagHandler) PatchUpdate(w http.ResponseWriter, r *http.Request) {
	tagID := r.PathValue("id")
	if tagID == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_id", "tag id is required")
		return
	}
	var body updateTagBody
	if err := httpx.DecodeJSON(r, &body); err != nil {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_json", "invalid request body")
		return
	}
	resp, err := h.tags.UpdateTag(r.Context(), &tagpb.UpdateTagRequest{
		TagId:         tagID,
		Name:          body.Name,
		Slug:          body.Slug,
		Color:         body.Color,
		ClearColor:    body.ClearColor,
		Icon:          body.Icon,
		ClearIcon:     body.ClearIcon,
		ParentId:      body.ParentID,
		ClearParentId: body.ClearParentID,
		SortOrder:     body.SortOrder,
	})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, tagResponse{Tag: toHTTPTag(resp.GetTag())})
}

// Delete godoc
// @Summary      Удаление тега
// @Description  Удаляет тег текущего пользователя и каскадно снимает его связи с сущностями.
// @Tags         tags
// @Security     BearerAuth
// @Param        id   path      string  true  "UUID тега"
// @Success      204  "Тег удалён"
// @Failure      400  {object}  httpx.ErrorBody
// @Failure      401  {object}  httpx.ErrorBody
// @Failure      404  {object}  httpx.ErrorBody
// @Failure      500  {object}  httpx.ErrorBody
// @Router       /tags/{id} [delete]
func (h *TagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tagID := r.PathValue("id")
	if tagID == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_id", "tag id is required")
		return
	}
	if _, err := h.tags.DeleteTag(r.Context(), &tagpb.DeleteTagRequest{TagId: tagID}); err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListByEntity godoc
// @Summary      Теги сущности
// @Description  Возвращает список тегов, привязанных к конкретной сущности пользователя.
// @Tags         tags
// @Security     BearerAuth
// @Produce      json
// @Param        entity_type  query     string  true  "Тип сущности (goal, habit, note, task, ...)"
// @Param        entity_id    query     string  true  "UUID сущности"
// @Success      200          {object}  listTagsResponse
// @Failure      400          {object}  httpx.ErrorBody
// @Failure      401          {object}  httpx.ErrorBody
// @Failure      500          {object}  httpx.ErrorBody
// @Failure      501          {object}  httpx.ErrorBody
// @Router       /tags/entities [get]
func (h *TagHandler) ListByEntity(w http.ResponseWriter, r *http.Request) {
	if h.links == nil {
		httpx.WriteError(w, r, http.StatusNotImplemented, "not_implemented", "entity tags client is not configured")
		return
	}
	entityType := r.URL.Query().Get("entity_type")
	entityID := r.URL.Query().Get("entity_id")
	if entityType == "" || entityID == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_query", "entity_type and entity_id are required")
		return
	}
	resp, err := h.links.ListTagsByEntity(r.Context(), &tagpb.ListTagsByEntityRequest{
		EntityType: entityType,
		EntityId:   entityID,
	})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	out := make([]*tagDTO, 0, len(resp.GetTags()))
	for _, t := range resp.GetTags() {
		out = append(out, toHTTPTag(t))
	}
	httpx.WriteJSON(w, http.StatusOK, listTagsResponse{Tags: out})
}

// ListEntitiesByTag godoc
// @Summary      Сущности по тегу
// @Description  Возвращает связи сущностей указанного типа, помеченных выбранным тегом.
// @Tags         tags
// @Security     BearerAuth
// @Produce      json
// @Param        id           path      string  true  "UUID тега"
// @Param        entity_type  query     string  true  "Тип сущности (goal, habit, note, task, ...)"
// @Success      200          {object}  listEntityTagsResponse
// @Failure      400          {object}  httpx.ErrorBody
// @Failure      401          {object}  httpx.ErrorBody
// @Failure      404          {object}  httpx.ErrorBody
// @Failure      500          {object}  httpx.ErrorBody
// @Failure      501          {object}  httpx.ErrorBody
// @Router       /tags/{id}/entities [get]
func (h *TagHandler) ListEntitiesByTag(w http.ResponseWriter, r *http.Request) {
	if h.links == nil {
		httpx.WriteError(w, r, http.StatusNotImplemented, "not_implemented", "entity tags client is not configured")
		return
	}
	tagID := r.PathValue("id")
	entityType := r.URL.Query().Get("entity_type")
	if tagID == "" || entityType == "" {
		httpx.WriteError(w, r, http.StatusBadRequest, "invalid_query", "tag id and entity_type are required")
		return
	}
	resp, err := h.links.ListEntitiesByTag(r.Context(), &tagpb.ListEntitiesByTagRequest{
		TagId:      tagID,
		EntityType: entityType,
	})
	if err != nil {
		writeGRPCError(w, r, h.log, err)
		return
	}
	out := make([]*entityTagDTO, 0, len(resp.GetEntityTags()))
	for _, et := range resp.GetEntityTags() {
		out = append(out, toHTTPEntityTag(et))
	}
	httpx.WriteJSON(w, http.StatusOK, listEntityTagsResponse{EntityTags: out})
}

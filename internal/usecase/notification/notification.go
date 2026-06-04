package notification

import (
	"context"
	"notification-service/internal/domain"
	domainnotification "notification-service/internal/domain/notification"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

type CreateFromEventInput struct {
	UserID uuid.UUID
	Event  string
	Data   map[string]any
}

type ListResult struct {
	Items       []domainnotification.Notification
	UnreadCount int64
	Total       int64
}

func (u *UseCase) CreateFromEvent(ctx context.Context, input CreateFromEventInput) (*domainnotification.Notification, error) {
	event := strings.TrimSpace(input.Event)
	if input.UserID == uuid.Nil || event == "" {
		return nil, domain.ErrValidation
	}

	data := input.Data
	if data == nil {
		data = map[string]any{}
	}

	rendered, err := u.renderer.Render(event, data)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	entity := &domainnotification.Notification{
		ID:        uuid.New(),
		UserID:    input.UserID,
		Type:      rendered.Type,
		Title:     rendered.Title,
		Body:      rendered.Body,
		IsRead:    false,
		Metadata:  rendered.Metadata,
		CreatedAt: now,
	}

	if err := u.repo.Create(ctx, entity); err != nil {
		return nil, err
	}

	return entity, nil
}

func (u *UseCase) List(ctx context.Context, userID uuid.UUID, limit int, offset int) (*ListResult, error) {
	if userID == uuid.Nil {
		return nil, domain.ErrValidation
	}

	limit = normalizeLimit(limit)
	if offset < 0 {
		offset = 0
	}

	items, total, err := u.repo.ListByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, err
	}

	unreadCount, err := u.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &ListResult{
		Items:       items,
		UnreadCount: unreadCount,
		Total:       total,
	}, nil
}

func (u *UseCase) UnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	if userID == uuid.Nil {
		return 0, domain.ErrValidation
	}

	return u.repo.UnreadCount(ctx, userID)
}

func (u *UseCase) MarkRead(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	if userID == uuid.Nil || id == uuid.Nil {
		return domain.ErrValidation
	}

	return u.repo.MarkRead(ctx, userID, id)
}

func (u *UseCase) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	if userID == uuid.Nil {
		return domain.ErrValidation
	}

	return u.repo.MarkAllRead(ctx, userID)
}

func (u *UseCase) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	if userID == uuid.Nil || id == uuid.Nil {
		return domain.ErrValidation
	}

	return u.repo.Delete(ctx, userID, id)
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultLimit
	}
	if limit > maxLimit {
		return maxLimit
	}
	return limit
}

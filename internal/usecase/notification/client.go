package notification

import (
	"context"
	domainnotification "notification-service/internal/domain/notification"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, value *domainnotification.Notification) error
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	ListByUserID(ctx context.Context, userID uuid.UUID, limit int, offset int) ([]domainnotification.Notification, int64, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) error
	MarkRead(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	UnreadCount(ctx context.Context, userID uuid.UUID) (int64, error)
}

type Renderer interface {
	Render(event string, data map[string]any) (*domainnotification.RenderedNotification, error)
}

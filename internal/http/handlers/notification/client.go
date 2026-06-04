package notification

import (
	"context"
	domainnotification "notification-service/internal/domain/notification"
	usecasenotification "notification-service/internal/usecase/notification"

	"github.com/google/uuid"
)

type client interface {
	CreateFromEvent(ctx context.Context, input usecasenotification.CreateFromEventInput) (*domainnotification.Notification, error)
	Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, limit int, offset int) (*usecasenotification.ListResult, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) error
	MarkRead(ctx context.Context, userID uuid.UUID, id uuid.UUID) error
	UnreadCount(ctx context.Context, userID uuid.UUID) (int64, error)
}

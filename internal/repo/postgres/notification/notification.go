package notification

import (
	"context"
	"encoding/json"
	"notification-service/internal/domain"
	domainnotification "notification-service/internal/domain/notification"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repo) Create(ctx context.Context, value *domainnotification.Notification) error {
	metadata, err := json.Marshal(value.Metadata)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(
		ctx,
		`INSERT INTO notifications (id, user_id, type, title, body, is_read, metadata, created_at, read_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		value.ID,
		value.UserID,
		value.Type,
		value.Title,
		value.Body,
		value.IsRead,
		metadata,
		value.CreatedAt,
		value.ReadAt,
	)

	return err
}

func (r *Repo) ListByUserID(ctx context.Context, userID uuid.UUID, limit int, offset int) ([]domainnotification.Notification, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT id, user_id, type, title, body, is_read, metadata, created_at, read_at
		 FROM notifications
		 WHERE user_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`,
		userID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]domainnotification.Notification, 0, limit)
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *Repo) UnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	).Scan(&count)
	return count, err
}

func (r *Repo) MarkRead(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	tag, err := r.pool.Exec(
		ctx,
		`UPDATE notifications
		 SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		 WHERE id = $1 AND user_id = $2`,
		id,
		userID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *Repo) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	_, err := r.pool.Exec(
		ctx,
		`UPDATE notifications
		 SET is_read = TRUE, read_at = COALESCE(read_at, NOW())
		 WHERE user_id = $1 AND is_read = FALSE`,
		userID,
	)
	return err
}

func (r *Repo) Delete(ctx context.Context, userID uuid.UUID, id uuid.UUID) error {
	tag, err := r.pool.Exec(
		ctx,
		`DELETE FROM notifications WHERE id = $1 AND user_id = $2`,
		id,
		userID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanNotification(row pgx.Row) (domainnotification.Notification, error) {
	var item domainnotification.Notification
	var metadataBytes []byte

	err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.Type,
		&item.Title,
		&item.Body,
		&item.IsRead,
		&metadataBytes,
		&item.CreatedAt,
		&item.ReadAt,
	)
	if err != nil {
		return domainnotification.Notification{}, err
	}

	if len(metadataBytes) > 0 {
		if err := json.Unmarshal(metadataBytes, &item.Metadata); err != nil {
			return domainnotification.Notification{}, err
		}
	}
	if item.Metadata == nil {
		item.Metadata = map[string]any{}
	}

	return item, nil
}

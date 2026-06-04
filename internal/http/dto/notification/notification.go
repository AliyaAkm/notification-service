package notification

import "time"

type CreateEventRequest struct {
	UserID string         `json:"userId" binding:"required"`
	Event  string         `json:"event" binding:"required"`
	Data   map[string]any `json:"data"`
}

type NotificationResponse struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Type      string         `json:"type"`
	CreatedAt time.Time      `json:"createdAt"`
	IsRead    bool           `json:"isRead"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

type ListResponse struct {
	Items       []NotificationResponse `json:"items"`
	UnreadCount int64                  `json:"unreadCount"`
	Total       int64                  `json:"total"`
}

type UnreadCountResponse struct {
	UnreadCount int64 `json:"unreadCount"`
}

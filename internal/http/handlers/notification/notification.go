package notification

import (
	"errors"
	"net/http"
	"notification-service/internal/domain"
	domainnotification "notification-service/internal/domain/notification"
	dtonotification "notification-service/internal/http/dto/notification"
	"notification-service/internal/http/middleware"
	"notification-service/internal/http/respond"
	usecasenotification "notification-service/internal/usecase/notification"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) CreateFromEvent(c *gin.Context) {
	var req dtonotification.CreateEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respond.Error(c, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		respond.Error(c, http.StatusBadRequest, "validation", "invalid user id")
		return
	}

	result, err := h.client.CreateFromEvent(c.Request.Context(), usecasenotification.CreateFromEventInput{
		UserID: userID,
		Event:  req.Event,
		Data:   req.Data,
	})
	if err != nil {
		writeNotificationError(c, err)
		return
	}

	respond.JSON(c, http.StatusCreated, convertNotification(*result))
}

func (h *Handler) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respond.Error(c, http.StatusUnauthorized, "unauthorized", "missing authenticated user")
		return
	}

	result, err := h.client.List(c.Request.Context(), userID, queryInt(c, "limit"), queryInt(c, "offset"))
	if err != nil {
		writeNotificationError(c, err)
		return
	}

	items := make([]dtonotification.NotificationResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, convertNotification(item))
	}

	respond.JSON(c, http.StatusOK, dtonotification.ListResponse{
		Items:       items,
		UnreadCount: result.UnreadCount,
		Total:       result.Total,
	})
}

func (h *Handler) UnreadCount(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respond.Error(c, http.StatusUnauthorized, "unauthorized", "missing authenticated user")
		return
	}

	count, err := h.client.UnreadCount(c.Request.Context(), userID)
	if err != nil {
		writeNotificationError(c, err)
		return
	}

	respond.JSON(c, http.StatusOK, dtonotification.UnreadCountResponse{UnreadCount: count})
}

func (h *Handler) MarkRead(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respond.Error(c, http.StatusUnauthorized, "unauthorized", "missing authenticated user")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Error(c, http.StatusBadRequest, "validation", "invalid notification id")
		return
	}

	if err := h.client.MarkRead(c.Request.Context(), userID, id); err != nil {
		writeNotificationError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) MarkAllRead(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respond.Error(c, http.StatusUnauthorized, "unauthorized", "missing authenticated user")
		return
	}

	if err := h.client.MarkAllRead(c.Request.Context(), userID); err != nil {
		writeNotificationError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		respond.Error(c, http.StatusUnauthorized, "unauthorized", "missing authenticated user")
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respond.Error(c, http.StatusBadRequest, "validation", "invalid notification id")
		return
	}

	if err := h.client.Delete(c.Request.Context(), userID, id); err != nil {
		writeNotificationError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func convertNotification(item domainnotification.Notification) dtonotification.NotificationResponse {
	return dtonotification.NotificationResponse{
		ID:        item.ID.String(),
		Title:     item.Title,
		Body:      item.Body,
		Type:      item.Type,
		CreatedAt: item.CreatedAt,
		IsRead:    item.IsRead,
		Metadata:  item.Metadata,
	}
}

func queryInt(c *gin.Context, key string) int {
	value := c.Query(key)
	if value == "" {
		return 0
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return parsed
}

func writeNotificationError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		respond.Error(c, http.StatusBadRequest, "validation", "invalid notification request")
	case errors.Is(err, domain.ErrTemplateNotFound):
		respond.Error(c, http.StatusBadRequest, "unknown_event", "notification event is not supported")
	case errors.Is(err, domain.ErrNotFound):
		respond.Error(c, http.StatusNotFound, "not_found", domain.ErrNotFound.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		respond.Error(c, http.StatusUnauthorized, "unauthorized", domain.ErrUnauthorized.Error())
	case errors.Is(err, domain.ErrForbidden):
		respond.Error(c, http.StatusForbidden, "forbidden", domain.ErrForbidden.Error())
	default:
		c.Error(err)
		respond.Error(c, http.StatusInternalServerError, "internal", domain.ErrInternal.Error())
	}
}

package router

import (
	notificationhandler "notification-service/internal/http/handlers/notification"
	"notification-service/internal/http/middleware"

	"github.com/gin-gonic/gin"
)

func New(
	notificationHandler *notificationhandler.Handler,
	jwtMgr *middleware.Manager,
	internalAPIKey string,
	globalMiddlewares []gin.HandlerFunc,
) *gin.Engine {
	r := gin.New()
	r.Use(globalMiddlewares...)

	r.GET("/health", health)

	notifications := r.Group("/notifications")
	notifications.Use(middleware.Authenticate(jwtMgr))
	{
		notifications.GET("", notificationHandler.List)
		notifications.GET("/unread-count", notificationHandler.UnreadCount)
		notifications.PATCH("/read-all", notificationHandler.MarkAllRead)
		notifications.PATCH("/:id/read", notificationHandler.MarkRead)
		notifications.DELETE("/:id", notificationHandler.Delete)
	}

	internal := r.Group("/internal")
	internal.Use(middleware.InternalAPIKey(internalAPIKey))
	{
		internal.POST("/notification-events", notificationHandler.CreateFromEvent)
	}

	return r
}

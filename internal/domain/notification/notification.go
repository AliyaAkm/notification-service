package notification

import (
	"time"

	"github.com/google/uuid"
)

const (
	TypeLesson      = "lesson"
	TypePractice    = "practice"
	TypeAchievement = "achievement"
	TypeLevel       = "level"
	TypeMission     = "mission"
	TypeCourse      = "course"
	TypeAssessment  = "assessment"
	TypeModerator   = "moderator"
)

type Notification struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Type      string
	Title     string
	Body      string
	IsRead    bool
	Metadata  map[string]any
	CreatedAt time.Time
	ReadAt    *time.Time
}

type RenderedNotification struct {
	Type     string
	Title    string
	Body     string
	Metadata map[string]any
}

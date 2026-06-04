package template

import (
	"fmt"
	"notification-service/internal/domain"
	"notification-service/internal/domain/notification"
	"strings"
)

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(event string, data map[string]any) (*notification.RenderedNotification, error) {
	switch strings.TrimSpace(event) {
	case "lesson_completed":
		title := stringValue(data, "lessonTitle", "урок")
		return rendered(notification.TypeLesson, "Урок завершён", fmt.Sprintf("Вы завершили урок \"%s\".", title), data), nil
	case "practice_completed":
		title := stringValue(data, "practiceTitle", "практику")
		return rendered(notification.TypePractice, "Практика завершена", fmt.Sprintf("Вы завершили практику \"%s\".", title), data), nil
	case "achievement_unlocked":
		title := stringValue(data, "achievementTitle", "новое достижение")
		return rendered(notification.TypeAchievement, "Новое достижение", fmt.Sprintf("Вы получили достижение \"%s\".", title), data), nil
	case "level_reached":
		level := stringValue(data, "level", "")
		if level == "" {
			return rendered(notification.TypeLevel, "Новый уровень", "Вы перешли на новый уровень.", data), nil
		}
		return rendered(notification.TypeLevel, "Новый уровень", fmt.Sprintf("Вы достигли уровня %s.", level), data), nil
	case "daily_mission_completed":
		return rendered(notification.TypeMission, "Дневная цель выполнена", "Вы выполнили дневную учебную цель.", data), nil
	case "course_enrolled":
		title := stringValue(data, "courseTitle", "курс")
		return rendered(notification.TypeCourse, "Вы записаны на курс", fmt.Sprintf("Вы начали курс \"%s\".", title), data), nil
	case "course_completed":
		title := stringValue(data, "courseTitle", "курс")
		return rendered(notification.TypeCourse, "Курс завершён", fmt.Sprintf("Вы завершили курс \"%s\".", title), data), nil
	case "assessment_completed":
		score := stringValue(data, "score", "")
		if score == "" {
			return rendered(notification.TypeAssessment, "Тест завершён", "Результат диагностики сохранён.", data), nil
		}
		return rendered(notification.TypeAssessment, "Тест завершён", fmt.Sprintf("Результат диагностики: %s.", score), data), nil
	case "moderation_approved":
		title := stringValue(data, "contentTitle", "материал")
		return rendered(notification.TypeModerator, "Материал одобрен", fmt.Sprintf("Материал \"%s\" прошёл модерацию.", title), data), nil
	case "moderation_rejected":
		title := stringValue(data, "contentTitle", "материал")
		return rendered(notification.TypeModerator, "Материал отклонён", fmt.Sprintf("Материал \"%s\" не прошёл модерацию.", title), data), nil
	case "payment_succeeded":
		return rendered(notification.TypeCourse, "Оплата успешна", "Ваша оплата прошла успешно.", data), nil
	case "payment_failed":
		return rendered(notification.TypeCourse, "Оплата не прошла", "Не удалось обработать оплату. Попробуйте ещё раз.", data), nil
	case "password_changed":
		return rendered(notification.TypeModerator, "Пароль изменён", "Пароль вашего аккаунта был изменён.", data), nil
	default:
		return nil, domain.ErrTemplateNotFound
	}
}

func rendered(notificationType, title, body string, metadata map[string]any) *notification.RenderedNotification {
	return &notification.RenderedNotification{
		Type:     notificationType,
		Title:    title,
		Body:     body,
		Metadata: metadata,
	}
}

func stringValue(data map[string]any, key string, fallback string) string {
	value, ok := data[key]
	if !ok || value == nil {
		return fallback
	}

	switch typed := value.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return fallback
		}
		return typed
	default:
		text := strings.TrimSpace(fmt.Sprint(typed))
		if text == "" {
			return fallback
		}
		return text
	}
}

package events

import "time"

const TopicNotifications = "quickslot.notifications"

const (
	TypeAppointmentBooked    = "appointment.booked"
	TypeAppointmentCancelled = "appointment.cancelled"
)

type NotificationEvent struct {
	Type          string `json:"type"`
	UserID        int64  `json:"user_id"`
	UserEmail     string `json:"user_email"`
	AppointmentID int64  `json:"appointment_id"`
	SlotID        int64  `json:"slot_id"`
	OccurredAt    string `json:"occurred_at"`
}

func NewNotificationEvent(eventType string, userID int64, email string, appointmentID, slotID int64) NotificationEvent {
	return NotificationEvent{
		Type:          eventType,
		UserID:        userID,
		UserEmail:     email,
		AppointmentID: appointmentID,
		SlotID:        slotID,
		OccurredAt:    time.Now().UTC().Format(time.RFC3339),
	}
}

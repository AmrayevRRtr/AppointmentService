package notify

import (
 "context"
 "fmt"
 "log"
)

type Sender interface {
 Send(ctx context.Context, to, subject, body string) error
}

type LogSender struct{}

func (LogSender) Send(_ context.Context, to, subject, body string) error {
 log.Printf("[notification] to=%s subject=%q body=%s", to, subject, body)
 return nil
}

func SubjectFor(eventType string) string {
 switch eventType {
 case "appointment.booked":
  return "QuickSlot: Appointment Booked"
 case "appointment.cancelled":
  return "QuickSlot: Appointment Cancelled"
 default:
  return "QuickSlot: Notification"
 }
}

func BodyFor(eventType string, appointmentID, slotID int64) string {
 switch eventType {
 case "appointment.booked":
  return fmt.Sprintf("Your appointment #%d on slot #%d has been confirmed.", appointmentID, slotID)
 case "appointment.cancelled":
  return fmt.Sprintf("Your appointment #%d on slot #%d has been cancelled.", appointmentID, slotID)
 default:
  return fmt.Sprintf("Event %s: appointment=%d slot=%d", eventType, appointmentID, slotID)
 }
}
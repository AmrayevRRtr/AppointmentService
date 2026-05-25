package model

import "time"

type Appointment struct {
	ID     int64 `db:"id" json:"id"`
	UserID int64 `db:"user_id" json:"user_id"`
	SlotID int64 `db:"slot_id" json:"slot_id"`
}

type AppointmentHistoryItem struct {
	AppointmentID int64     `db:"appointment_id" json:"appointment_id"`
	SlotID        int64     `db:"slot_id" json:"slot_id"`
	EmployeeID    int64     `db:"employee_id" json:"employee_id"`
	StartTime     time.Time `db:"start_time" json:"start_time"`
	EndTime       time.Time `db:"end_time" json:"end_time"`
}

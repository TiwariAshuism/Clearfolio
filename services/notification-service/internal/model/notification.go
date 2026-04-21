package model

import (
	"time"

	"github.com/google/uuid"
)

type NotificationStatus string

const (
	StatusQueued    NotificationStatus = "queued"
	StatusSent      NotificationStatus = "sent"
	StatusDelivered NotificationStatus = "delivered"
	StatusOpened    NotificationStatus = "opened"
	StatusClicked   NotificationStatus = "clicked"
	StatusFailed    NotificationStatus = "failed"
)

type Notification struct {
	ID           uuid.UUID          `json:"id"`
	UserID       string             `json:"user_id"`
	Title        string             `json:"title"`
	Body         string             `json:"body"`
	Type         string             `json:"type"`
	Status       NotificationStatus `json:"status"`
	ExperimentID *string            `json:"experiment_id,omitempty"`
	Variant      *string            `json:"variant,omitempty"`
	DedupKey     *string            `json:"dedup_key,omitempty"`
	Metadata     map[string]any     `json:"metadata,omitempty"`
	CreatedAt    time.Time          `json:"created_at"`
	SentAt       *time.Time         `json:"sent_at,omitempty"`
	OpenedAt     *time.Time         `json:"opened_at,omitempty"`
	ClickedAt    *time.Time         `json:"clicked_at,omitempty"`
}

type Experiment struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Status       string         `json:"status"`
	Variants     map[string]any `json:"variants"`
	StartDate    time.Time      `json:"start_date"`
	EndDate      *time.Time     `json:"end_date,omitempty"`
	TargetMetric string         `json:"target_metric"`
	CreatedAt    time.Time      `json:"created_at"`
}

type Assignment struct {
	UserID       string    `json:"user_id"`
	ExperimentID string    `json:"experiment_id"`
	Variant      string    `json:"variant"`
	AssignedAt   time.Time `json:"assigned_at"`
}

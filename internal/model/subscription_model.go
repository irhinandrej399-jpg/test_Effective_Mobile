package model

import (
	"strings"
	"time"
)

type CustomDate struct {
	time.Time
}

func (cd *CustomDate) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "" || s == "null" {
		return nil
	}
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return err
	}
	cd.Time = t
	return nil
}

func (cd CustomDate) MarshalJSON() ([]byte, error) {
	return []byte("\"" + cd.Format("01-2006") + "\""), nil
}

// Subscription represents a user subscription record
// @Description Subscription model
type Subscription struct {
	ID          int        `json:"id,omitempty" db:"id" example:"1"`                                    // fix #2, #5, #6, #10
	UserID      string     `json:"user_id" db:"user_id" example:"550e8400-e29b-41d4-a716-446655440000"` // uuid
	ServiceName string     `json:"service_name" db:"service_name" example:"Netflix"`
	Price       int        `json:"price" db:"price" example:"400"`
	StartDate   time.Time  `json:"start_date" db:"start_date" example:"2026-04-01T00:00:00Z"`       // ISO 8601
	EndDate     *time.Time `json:"end_date,omitempty" db:"end_date" example:"2026-04-30T00:00:00Z"` // ISO 8601
}

// UpdateSubscriptionRequest используется для частичного обновления (fix #3)
type UpdateSubscriptionRequest struct {
	ServiceName *string    `json:"service_name,omitempty" example:"Netflix"`
	Price       *int       `json:"price,omitempty" example:"400"`
	StartDate   *time.Time `json:"start_date,omitempty" example:"2026-04-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date,omitempty" example:"2026-04-30T00:00:00Z"`
}

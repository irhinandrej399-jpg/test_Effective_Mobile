package repository

import (
	"testing"
	"time"

	"test/internal/model"
)

func TestTotalLogic(t *testing.T) {

	from := parseDate("01-2024")
	to := parseDate("03-2024")

	tests := []struct {
		name         string
		subscription model.Subscription
		expected     bool
	}{
		{
			name: "Подписка началась до периода и бессрочная",
			subscription: model.Subscription{
				StartDate: parseDate("12-2023"),
				EndDate:   nil,
				Price:     100,
			},
			expected: true,
		},
		{
			name: "Подписка началась внутри периода и бессрочная",
			subscription: model.Subscription{
				StartDate: parseDate("02-2024"),
				EndDate:   nil,
				Price:     200,
			},
			expected: true,
		},
		{
			name: "Подписка началась и закончилась внутри периода",
			subscription: model.Subscription{
				StartDate: parseDate("01-2024"),
				EndDate:   ptrTime(parseDate("02-2024")),
				Price:     300,
			},
			expected: true,
		},
		{
			name: "Подписка началась до периода и закончилась внутри",
			subscription: model.Subscription{
				StartDate: parseDate("11-2023"),
				EndDate:   ptrTime(parseDate("02-2024")),
				Price:     400,
			},
			expected: true,
		},
		{
			name: "Подписка началась до периода и закончилась после",
			subscription: model.Subscription{
				StartDate: parseDate("11-2023"),
				EndDate:   ptrTime(parseDate("05-2024")),
				Price:     500,
			},
			expected: true,
		},
		{
			name: "Подписка началась после периода",
			subscription: model.Subscription{
				StartDate: parseDate("04-2024"),
				EndDate:   nil,
				Price:     600,
			},
			expected: false,
		},
		{
			name: "Подписка закончилась до периода",
			subscription: model.Subscription{
				StartDate: parseDate("11-2023"),
				EndDate:   ptrTime(parseDate("12-2023")),
				Price:     700,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := tt.subscription.StartDate
			var end time.Time
			if tt.subscription.EndDate != nil {
				end = *tt.subscription.EndDate
			}

			condition := (start.Before(to) || start.Equal(to)) &&
				(end.IsZero() || end.After(from) || end.Equal(from))

			if condition != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, condition)
			}
		})
	}
}

func parseDate(s string) time.Time {
	t, _ := time.Parse("01-2006", s)
	return t
}

func ptrTime(t time.Time) *time.Time {
	return &t
}

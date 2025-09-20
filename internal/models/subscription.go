package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Subscription represents user's subscription to an online service
// @Description User's subscription information
type Subscription struct {
	ID           uuid.UUID `json:"id" db:"id" example:"a1b2c3d4-e5f6-1234-abcd-ef1234567890"`
	ServiceName  string    `json:"service_name" db:"service_name" example:"SberZvuk"`
	CostPerMonth int       `json:"cost_per_month" db:"cost_per_month" example:"1299"`
	UserID       uuid.UUID `json:"user_id" db:"user_id" example:"f6e5d4c3-b2a1-1234-dcba-fe0987654321"`
	StartDate    string    `json:"start_date" db:"start_date" example:"01-2025"`
	EndDate      *string   `json:"end_date,omitempty" db:"end_date" example:"02-2025"`
}

// CreateSubscriptionRequest represents the request to create a new subscription
// @Description Request body for creating subscription
type CreateSubscriptionRequest struct {
	ServiceName  string    `json:"service_name" validate:"required" example:"SberZvuk"`
	CostPerMonth int       `json:"cost_per_month" validate:"required,min=0" example:"1299"`
	UserID       uuid.UUID `json:"user_id" validate:"required" example:"f6e5d4c3-b2a1-1234-dcba-fe0987654321"`
	StartDate    string    `json:"start_date" validate:"required" example:"01-2025"`
	EndDate      *string   `json:"end_date,omitempty" example:"02-2025"`
}

// UpdateSubscriptionRequest represents the request to update a subscription
// @Description Request body for updating a subscription
type UpdateSubscriptionRequest struct {
	ServiceName  string  `json:"service_name,omitempty" example:"SberPrime"`
	CostPerMonth int     `json:"cost_per_month,omitempty" validate:"min=0" example:"2599"`
	StartDate    *string `json:"start_date,omitempty" example:"02-2025"`
	EndDate      *string `json:"end_date,omitempty" example:"03-2025"`
}

// SubscriptionFilter represents filters for querying subscriptions
// @Description Filters for querying subscriptions
type SubscriptionFilter struct {
	UserID      *uuid.UUID `json:"user_id,omitempty" example:"f6e5d4c3-b2a1-1234-dcba-fe0987654321"`
	ServiceName *string    `json:"service_name,omitempty" example:"SberZvuk"`
	StartDate   *string    `json:"start_date,omitempty" example:"01-2025"`
	EndDate     *string    `json:"end_date,omitempty" example:"02-2025"`
}

// SummaryCost represents the total cost and count of subscriptions
// @Description Summary of subscription costs
type SummaryCost struct {
	TotalCost int `json:"total_cost" example:"2599"`
}

func ValidateMonthYear(date string) error {
	if len(date) != 7 {
		return fmt.Errorf("date must be in MM-YYYY format")
	}

	parts := strings.Split(date, "-")
	if len(parts) != 2 {
		return fmt.Errorf("date must be in MM-YYYY format")
	}

	month := parts[0]
	year := parts[1]

	if len(month) != 2 || len(year) != 4 {
		return fmt.Errorf("date must be in MM-YYYY format")
	}

	if month < "01" || month > "12" {
		return fmt.Errorf("month must be between 01 and 12")
	}

	if year < "2000" || year > "2200" {
		return fmt.Errorf("year must be between 2000 and 2200")
	}

	return nil
}

func MonthYearTime(monthYear string) (time.Time, error) {
	if err := ValidateMonthYear(monthYear); err != nil {
		return time.Time{}, err
	}

	parts := strings.Split(monthYear, "-")
	month := parts[0]
	year := parts[1]

	return time.Parse("2006-01", fmt.Sprintf("%s-%s", year, month))
}

func TimeMonthYear(t time.Time) string {
	return fmt.Sprintf("%02d-%d", t.Month(), t.Year())
}

type TimeFilter struct {
	StartDate *time.Time
	EndDate   *time.Time
}

func (f *SubscriptionFilter) ConvertToTime() (*TimeFilter, error) {
	tf := &TimeFilter{}

	if f.StartDate != nil {
		startDate, err := MonthYearTime(*f.StartDate)
		if err != nil {
			return nil, fmt.Errorf("invalid start_date: %v", err)
		}
		tf.StartDate = &startDate
	}

	if f.EndDate != nil {
		endDate, err := MonthYearTime(*f.EndDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end_date: %v", err)
		}
		tf.EndDate = &endDate
	}
	return tf, nil
}

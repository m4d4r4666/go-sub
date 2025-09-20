package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/m4d4r4666/go-sub/internal/models"
	"github.com/sirupsen/logrus"
)

type SubscriptionRepo interface {
	Create(ctx context.Context, subscription *models.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, filter *models.SubscriptionFilter) ([]*models.Subscription, error)
	CalculateTotal(ctx context.Context, filter *models.SubscriptionFilter) (*models.SummaryCost, error)
}

type subscriptionRepo struct {
	db     *sql.DB
	logger *logrus.Logger
}

func NewSubscriptionRepo(db *sql.DB, logger *logrus.Logger) SubscriptionRepo {
	return &subscriptionRepo{
		db:     db,
		logger: logger,
	}
}

func (r *subscriptionRepo) Create(ctx context.Context, subscription *models.Subscription) error {
	query := `
		INSERT INTO subscriptions(service_name, cost_per_month,user_id, start_date,end_date)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`

	startDate, err := models.MonthYearTime(subscription.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start_date format: %v", err)
	}

	var endDate *time.Time
	if subscription.EndDate != nil {
		ed, err := models.MonthYearTime(*subscription.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date format: %v", err)
		}
		endDate = &ed
	}
	err = r.db.QueryRowContext(ctx, query, subscription.ServiceName, subscription.CostPerMonth, subscription.UserID, startDate, endDate).Scan(&subscription.ID)

	if err != nil {
		r.logger.WithError(err).Error("failed to create subscription")
		return err
	}

	return nil
}

func (r *subscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	query := `
		SELECT id,service_name,
		cost_per_month, 
		user_id, 
		start_date,
		end_date
		FROM subscriptions
		WHERE id=$1
	`
	var subscription models.Subscription
	var startDate time.Time
	var endDate *time.Time
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.CostPerMonth,
		&subscription.UserID,
		&startDate,
		&endDate,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		r.logger.WithError(err).Error("Failed to get subscription info by ID")
		return nil, err
	}

	subscription.StartDate = models.TimeMonthYear(startDate)
	if endDate != nil {
		endDateStr := models.TimeMonthYear(*endDate)
		subscription.EndDate = &endDateStr
	}
	return &subscription, nil
}

func (r *subscriptionRepo) Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) error {
	query := `
		UPDATE subscriptions
		SET service_name = COALESCE($1, service_name),
		    cost_per_month = COALESCE($2, cost_per_month),
			start_date = COALESCE($3, start_date),
			end_date=$4
		WHERE id = $5
	`

	var startDate *time.Time
	if req.StartDate != nil {
		parsedDate, err := models.MonthYearTime(*req.StartDate)
		if err != nil {
			return fmt.Errorf("invalid start_date format: %v", err)
		}
		startDate = &parsedDate
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsedDate, err := models.MonthYearTime(*req.EndDate)
		if err != nil {
			return fmt.Errorf("invalid end_date format: %v", err)
		}
		endDate = &parsedDate
	}

	_, err := r.db.ExecContext(ctx, query,
		req.ServiceName,
		req.CostPerMonth,
		startDate,
		endDate,
		id,
	)

	if err != nil {
		r.logger.WithError(err).Error("Failed to update subscription")
		return err
	}
	return nil
}

func (r *subscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		r.logger.WithError(err).Error("Failed to delete subscription")
		return err
	}

	return nil
}

func (r *subscriptionRepo) List(ctx context.Context, filter *models.SubscriptionFilter) ([]*models.Subscription, error) {
	query := `
		SELECT id, service_name, 
		cost_per_month, 
		user_id, 
		start_date, 
		end_date
		FROM subscriptions
		WHERE 1=1
	`

	args := []interface{}{}
	argCount := 0

	timeFilter, err := filter.ConvertToTime()
	if err != nil {
		return nil, err
	}

	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)
	}

	if filter.ServiceName != nil {
		argCount++
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, *filter.ServiceName)
	}

	if filter.StartDate != nil {
		argCount++
		query += fmt.Sprintf(" AND start_date >= $%d", argCount)
		args = append(args, *timeFilter.StartDate)
	}

	if filter.EndDate != nil {
		argCount++
		query += fmt.Sprintf(" AND (end_date is NULL or end_date <=$%d)", argCount)
		args = append(args, *timeFilter.EndDate)
	}

	query += " ORDER BY start_date DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		r.logger.WithError(err).Error("Failed to get subscriptions list")
		return nil, err
	}
	defer rows.Close()

	var subscriptions []*models.Subscription
	for rows.Next() {
		var subscription models.Subscription
		var startDate time.Time
		var endDate *time.Time
		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.CostPerMonth,
			&subscription.UserID,
			&startDate,
			&endDate,
		)
		if err != nil {
			r.logger.WithError(err).Error("Failed to scan subscription")
			return nil, err
		}
		subscription.StartDate = models.TimeMonthYear(startDate)
		if endDate != nil {
			endDateStr := models.TimeMonthYear(*endDate)
			subscription.EndDate = &endDateStr
		}

		subscriptions = append(subscriptions, &subscription)
	}
	return subscriptions, nil
}

func (r *subscriptionRepo) CalculateTotal(ctx context.Context, filter *models.SubscriptionFilter) (*models.SummaryCost, error) {
	query := `
		SELECT COALESCE(SUM(cost_per_month), 0)
		FROM subscriptions
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	timeFilter, err := filter.ConvertToTime()
	if err != nil {
		return nil, err
	}
	if filter.UserID != nil {
		argCount++
		query += fmt.Sprintf(" AND user_id = $%d", argCount)
		args = append(args, *filter.UserID)

	}

	if filter.ServiceName != nil {
		argCount++
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, *filter.ServiceName)
	}

	if filter.StartDate != nil {
		argCount++
		query += fmt.Sprintf(" AND start_date >= $%d", argCount)
		args = append(args, *timeFilter.StartDate)
	}

	if filter.EndDate != nil {
		argCount++
		query += fmt.Sprintf(" AND (end_date IS NULL OR end_date <= $%d)", argCount)
		args = append(args, *timeFilter.EndDate)
	}

	var summary models.SummaryCost
	err = r.db.QueryRowContext(ctx, query, args...).Scan(&summary.TotalCost)

	if err != nil {
		r.logger.WithError(err).Error("Failed to calculate summary cost")
		return nil, err
	}

	return &summary, nil
}

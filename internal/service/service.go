package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/m4d4r4666/go-sub/internal/models"
	"github.com/m4d4r4666/go-sub/internal/repository"
	"github.com/sirupsen/logrus"
)

type SubService interface {
	CreateSub(ctx context.Context, req *models.CreateSubscriptionRequest) (*models.Subscription, error)
	GetSub(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	UpdateSub(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) error
	DeleteSub(ctx context.Context, id uuid.UUID) error
	ListSubs(ctx context.Context, filter *models.SubscriptionFilter) ([]*models.Subscription, error)
	CalculateTotal(ctx context.Context, filter *models.SubscriptionFilter) (*models.SummaryCost, error)
}

type subService struct {
	repo   repository.SubscriptionRepo
	logger *logrus.Logger
}

func NewSubService(repo repository.SubscriptionRepo, logger *logrus.Logger) SubService {
	return &subService{
		repo:   repo,
		logger: logger,
	}
}

func (s *subService) CreateSub(ctx context.Context, req *models.CreateSubscriptionRequest) (*models.Subscription, error) {
	subscription := &models.Subscription{
		ServiceName:  req.ServiceName,
		CostPerMonth: req.CostPerMonth,
		UserID:       req.UserID,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
	}
	if err := s.repo.Create(ctx, subscription); err != nil {
		s.logger.WithError(err).Error("Failed to create subscription")
		return nil, err
	}
	return subscription, nil
}

func (s *subService) GetSub(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	subscription, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get subscription")
		return nil, err
	}

	if subscription == nil {
		return nil, nil
	}
	return subscription, nil
}

func (s *subService) UpdateSub(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.logger.WithError(err).Error("Failed to check subscription")
		return err
	}

	if existing == nil {
		return nil
	}

	return s.repo.Update(ctx, id, req)
}

func (s *subService) DeleteSub(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *subService) ListSubs(ctx context.Context, filter *models.SubscriptionFilter) ([]*models.Subscription, error) {
	return s.repo.List(ctx, filter)
}

func (s *subService) CalculateTotal(ctx context.Context, filter *models.SubscriptionFilter) (*models.SummaryCost, error) {
	if filter == nil {
		filter = &models.SubscriptionFilter{}
	}
	return s.repo.CalculateTotal(ctx, filter)
}

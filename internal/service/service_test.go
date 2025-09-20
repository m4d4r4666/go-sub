package service

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/m4d4r4666/go-sub/internal/models"
	"github.com/sirupsen/logrus"
)

type mockSubRepo struct {
	subscriptions map[uuid.UUID]*models.Subscription
}

// GetByID implements repository.SubscriptionRepo.
func (m *mockSubRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	panic("unimplemented")
}

func (m *mockSubRepo) Create(ctx context.Context, subscription *models.Subscription) error {
	subscription.ID = uuid.New()
	m.subscriptions[subscription.ID] = subscription
	return nil
}

func (m *mockSubRepo) GetById(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	sub, exists := m.subscriptions[id]
	if !exists {
		return nil, nil
	}
	return sub, nil
}

func (m *mockSubRepo) Update(ctx context.Context, id uuid.UUID, req *models.UpdateSubscriptionRequest) error {
	sub, exists := m.subscriptions[id]
	if !exists {
		return nil
	}
	if req.ServiceName != "" {
		sub.ServiceName = req.ServiceName
	}
	if req.CostPerMonth != 0 {
		sub.CostPerMonth = req.CostPerMonth
	}
	if req.StartDate != nil {
		sub.StartDate = *req.StartDate
	}
	sub.EndDate = req.EndDate
	return nil
}

func (m *mockSubRepo) Delete(ctx context.Context, id uuid.UUID) error {
	delete(m.subscriptions, id)
	return nil
}

func (m *mockSubRepo) List(ctx context.Context, filter *models.SubscriptionFilter) ([]*models.Subscription, error) {
	var result []*models.Subscription
	for _, sub := range m.subscriptions {
		if filter.UserID != nil && sub.UserID != *filter.UserID {
			continue
		}
		if filter.ServiceName != nil && sub.ServiceName != *filter.ServiceName {
			continue
		}
		result = append(result, sub)
	}
	return result, nil
}

func (m *mockSubRepo) CalculateTotal(ctx context.Context, filter *models.SubscriptionFilter) (*models.SummaryCost, error) {
	var total int
	var count int

	for _, sub := range m.subscriptions {
		if filter.UserID != nil && sub.UserID != *filter.UserID {
			continue
		}
		if filter.ServiceName != nil && sub.ServiceName != *filter.ServiceName {
			continue
		}
		total += sub.CostPerMonth
		count++
	}
	return &models.SummaryCost{TotalCost: total}, nil
}

func TestSubService(t *testing.T) {
	logger := logrus.New()
	mockRepo := &mockSubRepo{
		subscriptions: make(map[uuid.UUID]*models.Subscription),
	}
	service := NewSubService(mockRepo, logger)
	ctx := context.Background()
	userID := uuid.New()
	startDate := "01-2025"

	t.Run("CreateSubscription", func(t *testing.T) {
		req := &models.CreateSubscriptionRequest{
			ServiceName:  "vkmock",
			CostPerMonth: 199,
			UserID:       userID,
			StartDate:    startDate,
		}
		sub, err := service.CreateSub(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create subscription: %v", err)
		}
		if sub.ServiceName != "vkmock" {
			t.Errorf("Expected service name vkmock, got: %s", sub.ServiceName)
		}
	})

	t.Run("GetSubscription", func(t *testing.T) {
		req := &models.CreateSubscriptionRequest{
			ServiceName:  "sbprimemock",
			CostPerMonth: 499,
			UserID:       userID,
			StartDate:    startDate,
		}

		createdSub, err := service.CreateSub(ctx, req)
		if err != nil {
			t.Fatalf("Failed to create subscription: %v", err)
		}

		sub, err := service.GetSub(ctx, createdSub.ID)
		if err != nil {
			t.Fatalf("Failed to get subscription: %v", err)
		}

		if sub.ServiceName != "sbprimemock" {
			t.Errorf("Expected service name sbprimemock, got: %s", sub.ServiceName)
		}
	})
}

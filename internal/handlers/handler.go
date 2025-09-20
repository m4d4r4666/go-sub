package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/m4d4r4666/go-sub/internal/models"
	"github.com/m4d4r4666/go-sub/internal/service"
	"github.com/sirupsen/logrus"
)

type SubHandler struct {
	service service.SubService
	logger  *logrus.Logger
}

func NewSubHandler(service service.SubService, logger *logrus.Logger) *SubHandler {
	return &SubHandler{
		service: service,
		logger:  logger,
	}
}

// CreateSub godoc
// @Summary Create a new subscription
// @Description Create a new subscription for user
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body models.CreateSubscriptionRequest true "Subscription data"
// @Success 201 {object} models.Subscription
// @Failure 400
// @Failure 500
// @Router /api/v1/subscriptions [post]
func (h *SubHandler) CreateSub(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WithError(err).Error("Failed to decode request body")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := models.ValidateMonthYear(req.StartDate); err != nil {
		http.Error(w, fmt.Sprintf("Invalid start_date format: %v", err), http.StatusBadRequest)
		return
	}

	if req.EndDate != nil {
		if err := models.ValidateMonthYear(*req.EndDate); err != nil {
			http.Error(w, fmt.Sprintf("Invalid end_date format: %v", err), http.StatusBadRequest)
			return
		}
	}

	if req.ServiceName == "" || req.CostPerMonth < 0 || req.UserID == uuid.Nil {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	subscription, err := h.service.CreateSub(r.Context(), &req)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create subscription")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(subscription)
}

// GetSub dodoc
// @Summary Get a subscription by ID
// @Description Get subscription details by its ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} models.Subscription
// @Failure 400
// @Failure 404
// @Failure 500
// @Router /api/v1/subscriptions/{id} [get]
func (h *SubHandler) GetSub(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}

	subscription, err := h.service.GetSub(r.Context(), id)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get subscription")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if subscription == nil {
		http.Error(w, "Subscription not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscription)
}

// UpdateSub godoc
// @Summary Update a subscription
// @Description Update an existing subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body models.UpdateSubscriptionRequest true "Subscription update data"
// @Success 204
// @Failure 400
// @Router /api/v1/subscriptions/{id} [put]
func (h *SubHandler) UpdateSub(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}

	var req models.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.WithError(err).Error("Failed to decode request")
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.StartDate != nil {
		if err := models.ValidateMonthYear(*req.StartDate); err != nil {
			http.Error(w, fmt.Sprintf("Invalid start_date format: %v", err), http.StatusBadRequest)
			return
		}
	}
	if req.EndDate != nil {
		if err := models.ValidateMonthYear(*req.EndDate); err != nil {
			http.Error(w, fmt.Sprintf("Invalid end_date format: %v", err), http.StatusBadRequest)
			return
		}
	}

	if err := h.service.UpdateSub(r.Context(), id, &req); err != nil {
		h.logger.WithError(err).Error("Failed to update subscription")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteSub godoc
// @Summary Delete a subscription
// @Description Delete a subscription by ID
// @Tags subscriptions
// @Param id path string true "Subscription ID"
// @Success 204
// @Router /api/v1/subscriptions/{id} [delete]
func (h *SubHandler) DeleteSub(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "Invalid subscription ID", http.StatusBadRequest)
		return
	}
	if err := h.service.DeleteSub(r.Context(), id); err != nil {
		h.logger.WithError(err).Error("Failed to delete subscription")
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ListSubs godoc
// @Summary List subscriptions
// @Description Get a list of subscriptions with optional filtering
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "Filter by UserID"
// @Param service_name query string false "Filter by Service Name"
// @Param start_date query string false "Filter by start date (MM-YYYY)"
// @Param end_date query string false "Filter by end date (MM-YYYY)"
// @Success 200 {array} models.Subscription
// @Router /api/v1/subscriptions [get]
func (h *SubHandler) ListSubs(w http.ResponseWriter, r *http.Request) {
	filter := &models.SubscriptionFilter{}

	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			filter.UserID = &userID
		}
	}

	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		filter.ServiceName = &serviceName
	}

	if startDateStr := r.URL.Query().Get("start_date"); startDateStr != "" {
		if err := models.ValidateMonthYear(startDateStr); err != nil {
			http.Error(w, fmt.Sprintf("Invalid start_date format:%v", err), http.StatusBadRequest)
			return
		}
		filter.StartDate = &startDateStr
	}

	if endDateStr := r.URL.Query().Get("end_date"); endDateStr != "" {
		if err := models.ValidateMonthYear(endDateStr); err != nil {
			http.Error(w, fmt.Sprintf("Invalid end_date format: %v", err), http.StatusBadRequest)
			return
		}
		filter.EndDate = &endDateStr
	}

	subscriptions, err := h.service.ListSubs(r.Context(), filter)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list subscriptions")
		http.Error(w, "Internal server error", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscriptions)
}

// CalculateTotalCost godoc
// @Summary Calculate total cost of subscriptions
// @Description Calculate the total monthly cost of subscriptions with optional filters
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "Filter by User ID"
// @Param service_name query string false "Filter by Service Name"
// @Param start_date query string false "Filter by start date (MM-YYYY)"
// @Param end_date query string false "Filter by end date (MM-YYYY)"
// @Success 200 {object} models.SummaryCost
// @Router /api/v1/subscriptions/cost [get]
func (h *SubHandler) CalculateTotalCost(w http.ResponseWriter, r *http.Request) {
	filter := &models.SubscriptionFilter{}

	if userIDStr := r.URL.Query().Get("user_id"); userIDStr != "" {
		if userID, err := uuid.Parse(userIDStr); err == nil {
			filter.UserID = &userID
		} else {
			http.Error(w, "Invalid user_id format", http.StatusBadRequest)
			return
		}
	}

	if serviceName := r.URL.Query().Get("service_name"); serviceName != "" {
		filter.ServiceName = &serviceName
	}

	if startDateStr := r.URL.Query().Get("start_date"); startDateStr != "" {
		if err := models.ValidateMonthYear(startDateStr); err != nil {
			http.Error(w, fmt.Sprintf("Invalid start_date format: %v", err), http.StatusBadRequest)
			return
		}
		filter.StartDate = &startDateStr
	}

	if endDateStr := r.URL.Query().Get("end_date"); endDateStr != "" {
		if err := models.ValidateMonthYear(endDateStr); err != nil {
			http.Error(w, fmt.Sprintf("Invalid end_date format: %v", err), http.StatusBadRequest)
			return
		}
		filter.EndDate = &endDateStr
	}

	summ, err := h.service.CalculateTotal(r.Context(), filter)
	if err != nil {
		h.logger.WithError(err).Error("Failed to calculate total cost")
		http.Error(w, "Internal server error", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summ)
}

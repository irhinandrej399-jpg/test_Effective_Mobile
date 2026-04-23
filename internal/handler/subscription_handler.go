package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"

	"test/internal/model"
	"test/internal/repository"
	"test/internal/service"
	logger "test/pkg/loger"
)

type SubscriptionHandler struct {
	svc *service.SubscriptionService
}

func NewSubscriptionHandler(s *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: s}
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

func parseMonth(s string) (time.Time, error) {
	return time.Parse("01-2006", s)
}

// Create godoc
// @Summary Create subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body model.Subscription true "Subscription"
// @Success 201 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		respondError(w, http.StatusBadRequest, "invalid body")
		return
	}

	// fix #2: Create возвращает созданную подписку с ID
	created, err := h.svc.Create(sub)
	if err != nil {
		logger.Log.Error("Create subscription failed", zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, created)
}

// List godoc
// @Summary Get all subscriptions
// @Tags subscriptions
// @Produce json
// @Param limit query int false "Limit (default 20, max 100)"
// @Param offset query int false "Offset (default 0)"
// @Success 200 {array} model.Subscription
// @Failure 500 {object} map[string]string
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	// fix #7: пагинация
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	subs, err := h.svc.List(limit, offset)
	if err != nil {
		logger.Log.Error("List subscriptions failed", zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, subs)
}

// Get godoc
// @Summary Get subscription by ID
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} model.Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sub, err := h.svc.GetByID(id)
	if err != nil {
		// fix #4: возвращаем 404 для несуществующей записи
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		logger.Log.Error("Get subscription failed", zap.String("id", id), zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, sub)
}

// Update godoc
// @Summary Update subscription (partial)
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "Subscription ID"
// @Param subscription body model.UpdateSubscriptionRequest true "Fields to update"
// @Success 200 {object} model.Subscription
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	// fix #1: используем id из URL как ID подписки, не user_id
	id := chi.URLParam(r, "id")

	// fix #3: декодируем в UpdateSubscriptionRequest для частичного обновления
	var req model.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid body")
		return
	}

	updated, err := h.svc.Update(id, req)
	if err != nil {
		// fix #4: возвращаем 404 для несуществующей записи
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		logger.Log.Error("Update subscription failed", zap.String("id", id), zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, updated)
}

// Delete godoc
// @Summary Delete subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "Subscription ID"
// @Success 200 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(id); err != nil {
		// fix #4: возвращаем 404 для несуществующей записи
		if errors.Is(err, repository.ErrNotFound) {
			respondError(w, http.StatusNotFound, "subscription not found")
			return
		}
		logger.Log.Error("Delete subscription failed", zap.String("id", id), zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// Total godoc
// @Summary Calculate total subscriptions cost
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "User ID"
// @Param service_name query string false "Service name"
// @Param from query string true "Start period (MM-YYYY)"
// @Param to query string true "End period (MM-YYYY)"
// @Success 200 {object} map[string]int
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) Total(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var (
		userID      *string
		serviceName *string
	)
	if v := q.Get("user_id"); v != "" {
		userID = &v
	}
	if v := q.Get("service_name"); v != "" {
		serviceName = &v
	}

	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		respondError(w, http.StatusBadRequest, "from and to are required")
		return
	}

	from, err := parseMonth(fromStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid from format (MM-YYYY)")
		return
	}
	to, err := parseMonth(toStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid to format (MM-YYYY)")
		return
	}

	total, err := h.svc.Total(userID, serviceName, from, to)
	if err != nil {
		logger.Log.Error("Total calculation failed", zap.Error(err))
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]int{"total": total})
}

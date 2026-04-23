package service

import (
	"errors"
	"time"

	"test/internal/model"
)

type SubscriptionService struct {
	repo Db
}

//go:generate mockery --name=Db --output=./mocks --outpkg=mocks
type Db interface {
	Create(s model.Subscription) (*model.Subscription, error)
	GetByID(id string) (*model.Subscription, error)
	List(limit, offset int) ([]model.Subscription, error)
	Update(id string, req model.UpdateSubscriptionRequest) (*model.Subscription, error)
	Delete(id string) error
	Total(userID *string, serviceName *string, from time.Time, to time.Time) (int, error)
}

func NewSubscriptionService(r Db) *SubscriptionService {
	return &SubscriptionService{repo: r}
}

func validateCreate(sub model.Subscription) error {
	if sub.ServiceName == "" {
		return errors.New("service_name is required")
	}
	if sub.Price <= 0 {
		return errors.New("price must be > 0")
	}
	if sub.UserID == "" {
		return errors.New("user_id is required")
	}
	if sub.StartDate.IsZero() {
		return errors.New("start_date is required")
	}
	if sub.EndDate != nil && sub.EndDate.Before(sub.StartDate) {
		return errors.New("end_date cannot be before start_date")
	}
	return nil
}

func validateUpdate(req model.UpdateSubscriptionRequest) error {
	if req.Price != nil && *req.Price <= 0 {
		return errors.New("price must be > 0")
	}
	if req.StartDate != nil && req.EndDate != nil && req.EndDate.Before(*req.StartDate) {
		return errors.New("end_date cannot be before start_date")
	}
	return nil
}

// Create — fix #2: возвращает созданную подписку с ID
func (s *SubscriptionService) Create(sub model.Subscription) (*model.Subscription, error) {
	if err := validateCreate(sub); err != nil {
		return nil, err
	}
	return s.repo.Create(sub)
}

// List — fix #7: принимает limit/offset для пагинации
func (s *SubscriptionService) List(limit, offset int) ([]model.Subscription, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(limit, offset)
}

func (s *SubscriptionService) GetByID(id string) (*model.Subscription, error) {
	return s.repo.GetByID(id)
}

// Update — fix #3: частичное обновление; fix #4: прокидывает ErrNotFound
func (s *SubscriptionService) Update(id string, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	if err := validateUpdate(req); err != nil {
		return nil, err
	}
	return s.repo.Update(id, req)
}

// Delete — fix #4: прокидывает ErrNotFound
func (s *SubscriptionService) Delete(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return s.repo.Delete(id)
}

func (s *SubscriptionService) Total(userID *string, serviceName *string, from time.Time, to time.Time) (int, error) {
	if from.After(to) {
		return 0, errors.New("from cannot be after to")
	}
	return s.repo.Total(userID, serviceName, from, to)
}

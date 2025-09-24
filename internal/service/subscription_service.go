package service

import (
    "context"
    "errors"
    "fmt"
    "regexp"
    "time"

    "SubscriptionService/internal/domain"
    "SubscriptionService/internal/storage"
)

type SubscriptionService interface {
    Create(ctx context.Context, req domain.CreateSubscriptionRequest) (domain.Subscription, error)
    GetByID(ctx context.Context, id string) (domain.Subscription, error)
    List(ctx context.Context, userID, serviceName string) ([]domain.Subscription, error)
    Update(ctx context.Context, id string, req domain.UpdateSubscriptionRequest) (domain.Subscription, error)
    Delete(ctx context.Context, id string) error
    CalculateTotal(ctx context.Context, from, to string, userID, serviceName string) (int64, error)
}

type subscriptionService struct {
    repo storage.SubscriptionRepository
}

func NewSubscriptionService(repo storage.SubscriptionRepository) SubscriptionService {
    return &subscriptionService{repo: repo}
}

var monthYearRegexp = regexp.MustCompile(`^(0[1-9]|1[0-2])-\d{4}$`)

func parseMonthYear(value string) (time.Time, error) {
    if !monthYearRegexp.MatchString(value) {
        return time.Time{}, fmt.Errorf("invalid month format, expected MM-YYYY")
    }
    t, err := time.Parse("01-2006", value)
    if err != nil {
        return time.Time{}, err
    }
    return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

func (s *subscriptionService) Create(ctx context.Context, req domain.CreateSubscriptionRequest) (domain.Subscription, error) {
    if req.ServiceName == "" {
        return domain.Subscription{}, errors.New("service_name is required")
    }
    if req.Price <= 0 {
        return domain.Subscription{}, errors.New("price must be positive")
    }
    if req.UserID == "" {
        return domain.Subscription{}, errors.New("user_id is required")
    }
    start, err := parseMonthYear(req.StartMonth)
    if err != nil {
        return domain.Subscription{}, fmt.Errorf("start_date: %w", err)
    }
    var endPtr *time.Time
    if req.EndMonth != nil && *req.EndMonth != "" {
        e, err := parseMonthYear(*req.EndMonth)
        if err != nil {
            return domain.Subscription{}, fmt.Errorf("end_date: %w", err)
        }
        endPtr = &e
    }
    model := domain.Subscription{
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      req.UserID,
        StartDate:   start,
        EndDate:     endPtr,
    }
    return s.repo.Create(ctx, model)
}

func (s *subscriptionService) GetByID(ctx context.Context, id string) (domain.Subscription, error) {
    if id == "" {
        return domain.Subscription{}, errors.New("id is required")
    }
    return s.repo.GetByID(ctx, id)
}

func (s *subscriptionService) List(ctx context.Context, userID, serviceName string) ([]domain.Subscription, error) {
    return s.repo.List(ctx, userID, serviceName)
}

func (s *subscriptionService) Update(ctx context.Context, id string, req domain.UpdateSubscriptionRequest) (domain.Subscription, error) {
    if id == "" {
        return domain.Subscription{}, errors.New("id is required")
    }
    if req.ServiceName == "" {
        return domain.Subscription{}, errors.New("service_name is required")
    }
    if req.Price <= 0 {
        return domain.Subscription{}, errors.New("price must be positive")
    }
    if req.UserID == "" {
        return domain.Subscription{}, errors.New("user_id is required")
    }
    start, err := parseMonthYear(req.StartMonth)
    if err != nil {
        return domain.Subscription{}, fmt.Errorf("start_date: %w", err)
    }
    var endPtr *time.Time
    if req.EndMonth != nil && *req.EndMonth != "" {
        e, err := parseMonthYear(*req.EndMonth)
        if err != nil {
            return domain.Subscription{}, fmt.Errorf("end_date: %w", err)
        }
        endPtr = &e
    }
    model := domain.Subscription{
        ID:          id,
        ServiceName: req.ServiceName,
        Price:       req.Price,
        UserID:      req.UserID,
        StartDate:   start,
        EndDate:     endPtr,
    }
    return s.repo.Update(ctx, model)
}

func (s *subscriptionService) Delete(ctx context.Context, id string) error {
    if id == "" {
        return errors.New("id is required")
    }
    return s.repo.Delete(ctx, id)
}

func (s *subscriptionService) CalculateTotal(ctx context.Context, from, to string, userID, serviceName string) (int64, error) {
    if from == "" || to == "" {
        return 0, errors.New("from and to are required in MM-YYYY format")
    }
    fromMonth, err := parseMonthYear(from)
    if err != nil {
        return 0, fmt.Errorf("from: %w", err)
    }
    toMonth, err := parseMonthYear(to)
    if err != nil {
        return 0, fmt.Errorf("to: %w", err)
    }
    if toMonth.Before(fromMonth) {
        return 0, errors.New("to must be the same or after from")
    }
    return s.repo.CalculateTotal(ctx, fromMonth, toMonth, userID, serviceName)
}

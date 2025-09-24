package storage

import (
    "context"
    "errors"
    "fmt"
    "time"

    "SubscriptionService/internal/domain"

    "github.com/jackc/pgx/v4"
    "github.com/jackc/pgx/v4/pgxpool"
)

var ErrNotFound = errors.New("not found")

type SubscriptionRepository interface {
    Create(ctx context.Context, s domain.Subscription) (domain.Subscription, error)
    GetByID(ctx context.Context, id string) (domain.Subscription, error)
    List(ctx context.Context, userID, serviceName string) ([]domain.Subscription, error)
    Update(ctx context.Context, s domain.Subscription) (domain.Subscription, error)
    Delete(ctx context.Context, id string) error
    CalculateTotal(ctx context.Context, fromMonth, toMonth time.Time, userID, serviceName string) (int64, error)
}

type subscriptionRepository struct {
    pool *pgxpool.Pool
}

func NewSubscriptionRepository(pool *pgxpool.Pool) SubscriptionRepository {
    return &subscriptionRepository{pool: pool}
}

func (r *subscriptionRepository) Create(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
    const q = `
        INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, date_trunc('month', $4::date), date_trunc('month', $5::date))
        RETURNING id, service_name, price, user_id, start_date, end_date
    `
    row := r.pool.QueryRow(ctx, q, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate)
    var res domain.Subscription
    if err := row.Scan(&res.ID, &res.ServiceName, &res.Price, &res.UserID, &res.StartDate, &res.EndDate); err != nil {
        return domain.Subscription{}, fmt.Errorf("insert subscription: %w", err)
    }
    return res, nil
}

func (r *subscriptionRepository) GetByID(ctx context.Context, id string) (domain.Subscription, error) {
    const q = `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions WHERE id = $1
    `
    var s domain.Subscription
    err := r.pool.QueryRow(ctx, q, id).Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return domain.Subscription{}, ErrNotFound
        }
        return domain.Subscription{}, fmt.Errorf("get subscription: %w", err)
    }
    return s, nil
}

func (r *subscriptionRepository) List(ctx context.Context, userID, serviceName string) ([]domain.Subscription, error) {
    q := `
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        WHERE (NULLIF($1,'')::uuid IS NULL OR user_id = NULLIF($1,'')::uuid)
          AND ($2 = '' OR service_name = $2)
        ORDER BY start_date DESC, service_name
    `
    rows, err := r.pool.Query(ctx, q, userID, serviceName)
    if err != nil {
        return nil, fmt.Errorf("list subscriptions: %w", err)
    }
    defer rows.Close()
    var res []domain.Subscription
    for rows.Next() {
        var s domain.Subscription
        if err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &s.StartDate, &s.EndDate); err != nil {
            return nil, fmt.Errorf("scan subscription: %w", err)
        }
        res = append(res, s)
    }
    if rows.Err() != nil {
        return nil, rows.Err()
    }
    return res, nil
}

func (r *subscriptionRepository) Update(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
    const q = `
        UPDATE subscriptions
        SET service_name = $2, price = $3, user_id = $4, start_date = date_trunc('month', $5::date), end_date = date_trunc('month', $6::date)
        WHERE id = $1
        RETURNING id, service_name, price, user_id, start_date, end_date
    `
    row := r.pool.QueryRow(ctx, q, s.ID, s.ServiceName, s.Price, s.UserID, s.StartDate, s.EndDate)
    var res domain.Subscription
    if err := row.Scan(&res.ID, &res.ServiceName, &res.Price, &res.UserID, &res.StartDate, &res.EndDate); err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return domain.Subscription{}, ErrNotFound
        }
        return domain.Subscription{}, fmt.Errorf("update subscription: %w", err)
    }
    return res, nil
}

func (r *subscriptionRepository) Delete(ctx context.Context, id string) error {
    const q = `DELETE FROM subscriptions WHERE id = $1`
    ct, err := r.pool.Exec(ctx, q, id)
    if err != nil {
        return fmt.Errorf("delete subscription: %w", err)
    }
    if ct.RowsAffected() == 0 {
        return ErrNotFound
    }
    return nil
}

func (r *subscriptionRepository) CalculateTotal(ctx context.Context, fromMonth, toMonth time.Time, userID, serviceName string) (int64, error) {
    const q = `
        SELECT COALESCE(SUM(price), 0) AS total
        FROM subscriptions
        WHERE (NULLIF($3,'')::uuid IS NULL OR user_id = NULLIF($3,'')::uuid)
          AND ($4 = '' OR service_name = $4)
          AND start_date <= $2
          AND (end_date IS NULL OR end_date >= $1)
    `
    var total int64
    if err := r.pool.QueryRow(ctx, q, fromMonth, toMonth, userID, serviceName).Scan(&total); err != nil {
        return 0, fmt.Errorf("calculate total: %w", err)
    }
    return total, nil
}

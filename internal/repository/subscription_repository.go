package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"test/internal/model"
)

var ErrNotFound = errors.New("subscription not found")

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

// Create — fix #2: добавлен RETURNING id, возвращает созданную подписку с ID
func (r *SubscriptionRepository) Create(s model.Subscription) (*model.Subscription, error) {
	var endDate interface{}
	if s.EndDate != nil {
		endDate = s.EndDate
	} else {
		endDate = nil
	}

	err := r.db.QueryRow(
		`INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id`,
		s.ServiceName, s.Price, s.UserID, s.StartDate, endDate,
	).Scan(&s.ID)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetByID — fix #1: WHERE id=$1 вместо user_id=$1; fix #6: SELECT включает id
func (r *SubscriptionRepository) GetByID(id string) (*model.Subscription, error) {
	row := r.db.QueryRow(
		`SELECT id, service_name, price, user_id, start_date, end_date
		 FROM subscriptions WHERE id=$1`, id)

	var s model.Subscription
	var startDate time.Time
	var endDate sql.NullTime

	err := row.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &startDate, &endDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound // fix #4
	}
	if err != nil {
		return nil, err
	}
	s.StartDate = startDate
	if endDate.Valid {
		s.EndDate = &endDate.Time
	}
	return &s, nil
}

// List — fix #5: SELECT включает id; fix #7: добавлена пагинация (limit/offset)
func (r *SubscriptionRepository) List(limit, offset int) ([]model.Subscription, error) {
	rows, err := r.db.Query(
		`SELECT id, service_name, price, user_id, start_date, end_date
		 FROM subscriptions
		 ORDER BY id
		 LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []model.Subscription
	for rows.Next() {
		var s model.Subscription
		var startDate time.Time
		var endDate sql.NullTime

		err := rows.Scan(&s.ID, &s.ServiceName, &s.Price, &s.UserID, &startDate, &endDate)
		if err != nil {
			return nil, err
		}
		s.StartDate = startDate
		if endDate.Valid {
			s.EndDate = &endDate.Time
		}
		subs = append(subs, s)
	}
	if subs == nil {
		subs = []model.Subscription{}
	}
	return subs, nil
}

// Update — fix #1: WHERE id=$1; fix #3: частичное обновление через UpdateSubscriptionRequest;
// fix #4: возвращает ErrNotFound если запись не найдена
func (r *SubscriptionRepository) Update(id string, req model.UpdateSubscriptionRequest) (*model.Subscription, error) {
	// Сначала получаем текущую запись
	current, err := r.GetByID(id)
	if err != nil {
		return nil, err // уже содержит ErrNotFound если не найдено
	}

	// Применяем только переданные поля (partial update)
	if req.ServiceName != nil {
		current.ServiceName = *req.ServiceName
	}
	if req.Price != nil {
		current.Price = *req.Price
	}
	if req.StartDate != nil {
		current.StartDate = *req.StartDate
	}
	// EndDate: если явно передан nil — не трогаем; если передан указатель — обновляем
	if req.EndDate != nil {
		current.EndDate = req.EndDate
	}

	var endDate interface{}
	if current.EndDate != nil {
		endDate = current.EndDate
	}

	result, err := r.db.Exec(
		`UPDATE subscriptions
		 SET service_name=$1, price=$2, start_date=$3, end_date=$4
		 WHERE id=$5`,
		current.ServiceName, current.Price, current.StartDate, endDate, id,
	)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, ErrNotFound // fix #4
	}

	return current, nil
}

// Delete — fix #1: WHERE id=$1; fix #4: возвращает ErrNotFound если запись не найдена
func (r *SubscriptionRepository) Delete(id string) error {
	result, err := r.db.Exec(`DELETE FROM subscriptions WHERE id=$1`, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound // fix #4
	}
	return nil
}

// Total — fix #8: учитывается количество месяцев пересечения подписки с периодом;
// fix #13: безопасное построение SQL через args slice без fmt.Sprintf для user/service фильтров
func (r *SubscriptionRepository) Total(userID *string, serviceName *string, from time.Time, to time.Time) (int, error) {
	// Базовый запрос: для каждой подписки считаем пересечение с периодом [from, to]
	// и умножаем price на количество полных месяцев пересечения.
	// subscriptionEnd = COALESCE(end_date, to) — если нет end_date, считаем до конца периода.
	// overlapStart = GREATEST(start_date, from)
	// overlapEnd   = LEAST(COALESCE(end_date, to), to)
	// months = (year diff * 12 + month diff) + 1  — количество месяцев включительно
	baseQuery := `
		SELECT COALESCE(SUM(
			price * (
				(EXTRACT(YEAR FROM LEAST(COALESCE(end_date, $1::date), $1::date)) -
				 EXTRACT(YEAR FROM GREATEST(start_date, $2::date))) * 12 +
				(EXTRACT(MONTH FROM LEAST(COALESCE(end_date, $1::date), $1::date)) -
				 EXTRACT(MONTH FROM GREATEST(start_date, $2::date))) + 1
			)
		), 0)::int
		FROM subscriptions
		WHERE start_date <= $1
		  AND (end_date >= $2 OR end_date IS NULL)
	`

	// fix #13: фильтры добавляются безопасно через нумерованные плейсхолдеры без fmt.Sprintf в SQL
	args := []interface{}{to, from}
	paramIndex := 3

	if userID != nil && *userID != "" {
		baseQuery += fmt.Sprintf(" AND user_id = $%d", paramIndex)
		args = append(args, *userID)
		paramIndex++
	}
	if serviceName != nil && *serviceName != "" {
		baseQuery += fmt.Sprintf(" AND service_name = $%d", paramIndex)
		args = append(args, *serviceName)
		paramIndex++
	}
	_ = paramIndex

	var total int
	if err := r.db.QueryRow(baseQuery, args...).Scan(&total); err != nil {
		return 0, fmt.Errorf("failed to calculate total: %w", err)
	}
	return total, nil
}

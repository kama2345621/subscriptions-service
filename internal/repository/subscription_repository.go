package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kama2345621/subscriptions-service/internal/model"
)

type SubscriptionRepository struct {
	db *pgxpool.Pool
}

func NewSubscriptionRepository(db *pgxpool.Pool) *SubscriptionRepository {
	return &SubscriptionRepository{
		db: db,
	}
}

func (r *SubscriptionRepository) CreateSubscription(subscription *model.Subscription) error {
	query := `
		INSERT INTO subscriptions (
			service_name,
			price,
			user_id,
			start_date,
			end_date
		)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(
		context.Background(),
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	)

	return err
}

func (r *SubscriptionRepository) GetSubscriptions() ([]model.Subscription, error) {
	query := `
		SELECT
			id,
			service_name,
			price,
			user_id,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
	`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	subscriptions := make([]model.Subscription, 0)

	for rows.Next() {
		var subscription model.Subscription

		err := rows.Scan(
			&subscription.ID,
			&subscription.ServiceName,
			&subscription.Price,
			&subscription.UserID,
			&subscription.StartDate,
			&subscription.EndDate,
			&subscription.CreatedAt,
			&subscription.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, nil
}
func (r *SubscriptionRepository) GetSubscriptionByID(id string) (*model.Subscription, error) {
	query := `
		SELECT
			id,
			service_name,
			price,
			user_id,
			start_date,
			end_date,
			created_at,
			updated_at
		FROM subscriptions
		WHERE id = $1
	`

	var subscription model.Subscription

	err := r.db.QueryRow(
		context.Background(),
		query,
		id,
	).Scan(
		&subscription.ID,
		&subscription.ServiceName,
		&subscription.Price,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
		&subscription.CreatedAt,
		&subscription.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &subscription, nil
}
func (r *SubscriptionRepository) DeleteSubscription(id string) error {
	query := `
		DELETE FROM subscriptions
		WHERE id = $1
	`

	_, err := r.db.Exec(
		context.Background(),
		query,
		id,
	)

	return err
}
func (r *SubscriptionRepository) UpdateSubscription(
	id string,
	subscription *model.Subscription,
) error {

	query := `
		UPDATE subscriptions
		SET
			service_name = $1,
			price = $2,
			user_id = $3,
			start_date = $4,
			end_date = $5,
			updated_at = NOW()
		WHERE id = $6
	`

	_, err := r.db.Exec(
		context.Background(),
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		id,
	)

	return err
}
func (r *SubscriptionRepository) GetTotalCost(
	userID string,
	serviceName string,
) (int, error) {

	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE user_id = $1
		AND service_name = $2
	`

	var total int

	err := r.db.QueryRow(
		context.Background(),
		query,
		userID,
		serviceName,
	).Scan(&total)

	if err != nil {
		return 0, err
	}

	return total, nil
}
func (r *SubscriptionRepository) DeleteSubscriptionByID(id string) error {
	query := `DELETE FROM subscriptions WHERE id = $1`

	_, err := r.db.Exec(context.Background(), query, id)
	return err
}
func (r *SubscriptionRepository) UpdateSubscriptionByID(
	id string,
	subscription *model.Subscription,
) error {

	query := `
	UPDATE subscriptions
	SET
		service_name = $1,
		price = $2,
		user_id = $3,
		start_date = $4,
		end_date = $5,
		updated_at = NOW()
	WHERE id = $6
	`

	_, err := r.db.Exec(
		context.Background(),
		query,
		subscription.ServiceName,
		subscription.Price,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
		id,
	)

	return err
}

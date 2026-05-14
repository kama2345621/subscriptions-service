package service

import (
	"github.com/kama2345621/subscriptions-service/internal/model"
	"github.com/kama2345621/subscriptions-service/internal/repository"
)

type SubscriptionService struct {
	repo *repository.SubscriptionRepository
}

func NewSubscriptionService(repo *repository.SubscriptionRepository) *SubscriptionService {
	return &SubscriptionService{
		repo: repo,
	}
}

func (s *SubscriptionService) CreateSubscription(subscription *model.Subscription) error {
	return s.repo.CreateSubscription(subscription)
}
func (s *SubscriptionService) GetSubscriptions() ([]model.Subscription, error) {
	return s.repo.GetSubscriptions()
}
func (s *SubscriptionService) GetSubscriptionByID(id string) (*model.Subscription, error) {
	return s.repo.GetSubscriptionByID(id)
}
func (s *SubscriptionService) DeleteSubscription(id string) error {
	return s.repo.DeleteSubscription(id)
}
func (s *SubscriptionService) UpdateSubscription(
	id string,
	subscription *model.Subscription,
) error {

	return s.repo.UpdateSubscription(id, subscription)
}
func (s *SubscriptionService) GetTotalCost(
	userID string,
	serviceName string,
) (int, error) {

	return s.repo.GetTotalCost(userID, serviceName)
}
func (s *SubscriptionService) DeleteSubscriptionByID(id string) error {
	return s.repo.DeleteSubscriptionByID(id)
}
func (s *SubscriptionService) UpdateSubscriptionByID(
	id string,
	subscription *model.Subscription,
) error {

	return s.repo.UpdateSubscriptionByID(id, subscription)
}

package service

import (
	"context"

	"subscribe-server/internal/model"
)

type ISubscription interface {
	Create(ctx context.Context, in *model.SubscriptionCreateInput) (*model.SubscriptionCreateOutput, error)
}

var localSubscription ISubscription

func Subscription() ISubscription {
	if localSubscription == nil {
		panic("implement not found for interface ISubscription, forgot register?")
	}
	return localSubscription
}

func RegisterSubscription(i ISubscription) {
	localSubscription = i
}

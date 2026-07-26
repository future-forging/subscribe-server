package subscription

import apisubscription "subscribe-server/api/subscription"

func NewV1() apisubscription.ISubscriptionV1 {
	return &ControllerV1{}
}

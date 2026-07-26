package subscription

import (
	"context"

	v1 "subscribe-server/api/subscription/v1"
)

type ISubscriptionV1 interface {
	Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error)
}

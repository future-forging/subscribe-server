package subscription

import (
	"context"

	"github.com/gogf/gf/v2/os/gtime"

	"subscribe-server/internal/dao"
	"subscribe-server/internal/model/do"
)

type subscriptionRecord struct {
	ProductCode  string
	Email        string
	SourceOrigin string
	Status       string
}

type subscriptionStore interface {
	Exists(ctx context.Context, productCode, email string) (bool, error)
	Insert(ctx context.Context, record subscriptionRecord) error
}

type daoSubscriptionStore struct{}

func (s *daoSubscriptionStore) Exists(
	ctx context.Context,
	productCode string,
	email string,
) (bool, error) {
	columns := dao.Subscriptions.Columns()
	count, err := dao.Subscriptions.Ctx(ctx).
		Where(columns.ProductCode, productCode).
		Where(columns.Email, email).
		Count()
	return count > 0, err
}

func (s *daoSubscriptionStore) Insert(ctx context.Context, record subscriptionRecord) error {
	_, err := dao.Subscriptions.Ctx(ctx).Data(do.Subscriptions{
		ProductCode:  record.ProductCode,
		Email:        record.Email,
		SourceOrigin: record.SourceOrigin,
		Status:       record.Status,
		CreatedAt:    gtime.Now(),
	}).Insert()
	return err
}

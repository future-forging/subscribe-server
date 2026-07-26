package subscription

import (
	"context"
	"strings"
	"sync"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"subscribe-server/internal/consts"
	"subscribe-server/internal/model"
	"subscribe-server/internal/service"
)

func init() {
	service.RegisterSubscription(New())
}

func New() service.ISubscription {
	return newWithStore(&daoSubscriptionStore{})
}

type sSubscription struct {
	writeMu sync.Mutex
	store   subscriptionStore
}

func newWithStore(store subscriptionStore) *sSubscription {
	return &sSubscription{store: store}
}

func (s *sSubscription) Create(
	ctx context.Context,
	in *model.SubscriptionCreateInput,
) (*model.SubscriptionCreateOutput, error) {
	if in == nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, "订阅参数不能为空")
	}

	site, ok := consts.ResolveSubscriptionSite(strings.TrimSpace(in.SourceOrigin))
	if !ok || site.ProductCode != strings.TrimSpace(in.ProductCode) {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "当前来源不允许订阅")
	}

	// Bots commonly fill hidden fields. Return the same successful response but
	// do not persist anything, so the endpoint does not reveal the trap.
	if strings.TrimSpace(in.Website) != "" {
		return &model.SubscriptionCreateOutput{Accepted: true}, nil
	}

	email := normalizeEmail(in.Email)
	if err := g.Validator().
		Data(email).
		Rules("required|email|max-length:200").
		Messages("请输入邮箱地址|邮箱格式不正确|邮箱长度不能超过200个字符").
		Run(ctx); err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidParameter, err.String())
	}

	// The database intentionally has no unique index for this MVP. Serializing
	// the check-and-insert sequence prevents duplicates inside one process.
	// This is not a cross-instance uniqueness guarantee.
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	exists, err := s.store.Exists(ctx, site.ProductCode, email)
	if err != nil {
		g.Log().Errorf(
			ctx,
			"subscription lookup failed: product=%s email=%s cause=%T",
			site.ProductCode,
			maskEmail(email),
			gerror.Cause(err),
		)
		return nil, gerror.NewCode(gcode.CodeOperationFailed, "订阅服务暂时不可用")
	}
	if exists {
		return &model.SubscriptionCreateOutput{Accepted: true}, nil
	}

	if err = s.store.Insert(ctx, subscriptionRecord{
		ProductCode:  site.ProductCode,
		Email:        email,
		SourceOrigin: site.Origin,
		Status:       consts.SubscriptionStatusSubscribed,
	}); err != nil {
		g.Log().Errorf(
			ctx,
			"subscription insert failed: product=%s email=%s cause=%T",
			site.ProductCode,
			maskEmail(email),
			gerror.Cause(err),
		)
		return nil, gerror.NewCode(gcode.CodeOperationFailed, "订阅服务暂时不可用")
	}

	return &model.SubscriptionCreateOutput{Accepted: true}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func maskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 {
		return "***"
	}
	local := []rune(email[:at])
	if len(local) == 0 {
		return "***" + email[at:]
	}
	return string(local[0]) + "***" + email[at:]
}

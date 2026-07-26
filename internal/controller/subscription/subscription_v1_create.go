package subscription

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"

	v1 "subscribe-server/api/subscription/v1"
	"subscribe-server/internal/consts"
	"subscribe-server/internal/model"
	"subscribe-server/internal/service"
)

func (c *ControllerV1) Create(
	ctx context.Context,
	req *v1.CreateReq,
) (*v1.CreateRes, error) {
	request := ghttp.RequestFromCtx(ctx)
	if request == nil {
		return nil, gerror.NewCode(gcode.CodeInternalError, "请求上下文不存在")
	}

	productCode := request.GetCtxVar(consts.ContextKeySubscriptionProductCode).String()
	sourceOrigin := request.GetCtxVar(consts.ContextKeySubscriptionSourceOrigin).String()
	if productCode == "" || sourceOrigin == "" {
		return nil, gerror.NewCode(gcode.CodeNotAuthorized, "当前来源不允许订阅")
	}

	output, err := service.Subscription().Create(ctx, &model.SubscriptionCreateInput{
		ProductCode:  productCode,
		Email:        req.Email,
		SourceOrigin: sourceOrigin,
		Website:      req.Website,
	})
	if err != nil {
		return nil, err
	}

	return &v1.CreateRes{Accepted: output.Accepted}, nil
}

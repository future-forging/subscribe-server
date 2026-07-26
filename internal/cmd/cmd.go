package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"subscribe-server/internal/controller/subscription"
	_ "subscribe-server/internal/logic/subscription"
	"subscribe-server/internal/middleware"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server()
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(
					middleware.Response,
					middleware.SubscriptionOrigin,
				)
				group.Bind(
					subscription.NewV1(),
				)
			})
			s.Run()
			return nil
		},
	}
)

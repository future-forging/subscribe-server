package middleware

import (
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/net/ghttp"

	"subscribe-server/internal/consts"
)

// SubscriptionOrigin allows only waiting-page origins that are mapped to
// products by the server. Origin is an abuse-reduction signal, not a secret
// authentication mechanism: non-browser clients can forge it.
func SubscriptionOrigin(r *ghttp.Request) {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	site, ok := consts.ResolveSubscriptionSite(origin)
	if !ok {
		writeError(
			r,
			http.StatusForbidden,
			gcode.CodeNotAuthorized.Code(),
			"当前来源不允许订阅",
		)
		return
	}

	headers := r.Response.Header()
	headers.Set("Access-Control-Allow-Origin", site.Origin)
	headers.Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	headers.Set("Access-Control-Allow-Headers", "Content-Type")
	headers.Set("Access-Control-Max-Age", "600")
	headers.Add("Vary", "Origin")

	if r.Method == http.MethodOptions {
		r.Response.WriteHeader(http.StatusNoContent)
		r.ExitAll()
		return
	}

	r.SetCtxVar(consts.ContextKeySubscriptionProductCode, site.ProductCode)
	r.SetCtxVar(consts.ContextKeySubscriptionSourceOrigin, site.Origin)
	r.Middleware.Next()
}

package middleware

import (
	"net/http"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type responseBody struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Response converts GoFrame handler responses into a stable JSON envelope and
// uses meaningful HTTP status codes for browser clients.
func Response(r *ghttp.Request) {
	r.Middleware.Next()

	if r.Response.BufferLength() > 0 || r.Response.Status == http.StatusNoContent {
		return
	}

	err := r.GetError()
	if err == nil {
		r.Response.WriteHeader(http.StatusOK)
		r.Response.WriteJson(responseBody{
			Code:    gcode.CodeOK.Code(),
			Message: "OK",
			Data:    r.GetHandlerResponse(),
		})
		return
	}

	code := gerror.Code(err)
	if code == gcode.CodeNil {
		code = gcode.CodeInternalError
	}
	status := statusForCode(code)
	message := err.Error()
	if status >= http.StatusInternalServerError {
		g.Log().Errorf(r.Context(), "subscription request failed: path=%s error=%v", r.URL.Path, err)
		message = "服务暂时不可用，请稍后再试"
	}

	r.Response.WriteHeader(status)
	r.Response.WriteJson(responseBody{
		Code:    code.Code(),
		Message: message,
		Data:    nil,
	})
}

func statusForCode(code gcode.Code) int {
	switch code.Code() {
	case gcode.CodeValidationFailed.Code(), gcode.CodeInvalidParameter.Code():
		return http.StatusBadRequest
	case gcode.CodeNotAuthorized.Code(), gcode.CodeSecurityReason.Code():
		return http.StatusForbidden
	case gcode.CodeNotFound.Code():
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func writeError(r *ghttp.Request, status int, code int, message string) {
	r.Response.WriteHeader(status)
	r.Response.WriteJson(responseBody{
		Code:    code,
		Message: message,
		Data:    nil,
	})
	r.ExitAll()
}

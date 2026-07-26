package v1

import "github.com/gogf/gf/v2/frame/g"

type CreateReq struct {
	g.Meta  `path:"/api/v1/subscriptions" tags:"Subscription" method:"post" summary:"订阅产品更新通知"`
	Email   string `json:"email" v:"required|email|max-length:200#请输入邮箱地址|邮箱格式不正确|邮箱长度不能超过200个字符" dc:"订阅邮箱"`
	Website string `json:"website" v:"max-length:200#蜜罐字段长度不能超过200个字符" dc:"反机器人蜜罐字段，正常请求保持为空"`
}

type CreateRes struct {
	Accepted bool `json:"accepted" dc:"请求已被接受"`
}

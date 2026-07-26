// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Subscriptions is the golang structure for table subscriptions.
type Subscriptions struct {
	Id           uint64      `json:"id"           orm:"id"            description:"id"`                           // id
	ProductCode  string      `json:"productCode"  orm:"product_code"  description:"产品编码"`                         // 产品编码
	Email        string      `json:"email"        orm:"email"         description:"邮箱"`                           // 邮箱
	SourceOrigin string      `json:"sourceOrigin" orm:"source_origin" description:"订阅地址来源"`                       // 订阅地址来源
	Status       string      `json:"status"       orm:"status"        description:"状态：subscribed待处理，exported已导出"` // 状态：subscribed待处理，exported已导出
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"`                         // 创建时间
}

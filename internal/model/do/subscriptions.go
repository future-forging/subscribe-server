// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Subscriptions is the golang structure of table subscriptions for DAO operations like Where/Data.
type Subscriptions struct {
	g.Meta       `orm:"table:subscriptions, do:true"`
	Id           any         // id
	ProductCode  any         // 产品编码
	Email        any         // 邮箱
	SourceOrigin any         // 订阅地址来源
	Status       any         // 状态：subscribed待处理，exported已导出
	CreatedAt    *gtime.Time // 创建时间
}

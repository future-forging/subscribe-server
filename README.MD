# Subscribe Server

面向多个产品等待页的轻量订阅服务。当前允许以下正式来源：

| Origin | product_code |
| --- | --- |
| `https://acro.dreamflow.cn` | `acro` |
| `https://dreamflow.cn` | `dreamflow` |

服务端根据浏览器的 `Origin` 决定产品编码，前端不能自行提交
`product_code`、`source_origin` 或 `status`。

## 启动

数据库直接使用 `manifest/config/config.yaml` 中的 GoFrame
`database.default` 配置，不再增加额外的环境变量覆盖层。

```bash
go run .
```

默认监听 `:8100`。

## 订阅接口

```http
POST /api/v1/subscriptions
Content-Type: application/json

{
  "email": "user@example.com",
  "website": ""
}
```

等待页示例：

```js
const response = await fetch(
  "https://subscribe.dreamflow.cn/api/v1/subscriptions",
  {
    method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({
      email,
      website: "",
    }),
  },
);
const result = await response.json();
```

`website` 是隐藏蜜罐字段，正常用户必须保持为空。新订阅和重复订阅都会返回：

```json
{
  "code": 0,
  "message": "OK",
  "data": {
    "accepted": true
  }
}
```

## 部署边界

- 当前通过进程锁实现应用层去重，只允许部署一个服务实例。
- `Origin` 不是身份认证，脚本可以伪造；生产环境仍需配置 IP 限流。
- Nginx 限流示例见 `manifest/nginx/subscribe.conf.example`。
- 服务端口应仅对反向代理或内部网络开放。
- 导出邮箱时继续使用 `DISTINCT` 兜底历史重复数据。

```sql
SELECT DISTINCT email
FROM subscriptions
WHERE product_code = 'acro'
  AND status = 'subscribed';
```

# API 接口文档

基础路径：`/api`

## 认证

请求头：`Authorization: Bearer <token>`

## 小程序 `/mp`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /mp/login | 微信登录 `{code}` |
| GET | /mp/me | 当前用户 |
| POST | /mp/bind-phone | 绑定手机 `{phone, name}` |
| GET | /mp/queue | 队列概览 |
| GET | /mp/config/public | 公开配置 |
| GET | /mp/wallet | 余额 |
| GET | /mp/wallet/ledgers | 流水 |
| POST | /mp/wallet/recharge | 创建充值单 |
| POST | /mp/wallet/recharge/confirm | 开发模式确认充值 |
| POST | /mp/upload | 上传图片 multipart |
| POST | /mp/orders | 创建订单 |
| GET | /mp/orders | 我的订单 |
| GET | /mp/orders/:id | 订单详情 |
| POST | /mp/orders/:id/arrive | 确认到达 |
| POST | /mp/orders/:id/complete | 装车完成 |
| POST | /mp/orders/:id/cancel | 取消订单 |
| GET | /mp/worker/tasks | 工人装车任务 |

## 管理后台 `/admin`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /admin/login | 登录 |
| GET | /admin/stats/dashboard | 仪表盘 |
| GET | /admin/stats/daily | 日统计 |
| GET | /admin/users | 用户列表 |
| POST | /admin/users/worker | 注册工人 |
| PUT | /admin/users/:id/role | 修改角色 |
| POST | /admin/users/:id/recharge | 后台充值 |
| GET | /admin/orders | 订单列表 |
| PUT | /admin/orders/:id | 修改订单 |
| POST | /admin/orders/:id/assign | 指派工人 |
| POST | /admin/orders/:id/cancel | 取消订单 |
| GET | /admin/config | 获取配置 |
| PUT | /admin/config | 更新配置 |
| GET | /admin/wallet/ledgers | 流水查询 |

## 公示大屏 `/screen`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /screen/login | 口令登录 `{passcode}` |
| GET | /screen/queue | 队列数据 |
| WS | /screen/ws?token= | WebSocket 实时推送 |

## 响应格式

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

`code !== 0` 表示业务错误。

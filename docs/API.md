# API 接口文档

基础路径：`/api`（生产环境 `https://xingmengai.top/api`）

## 认证

请求头：`Authorization: Bearer <token>`

三类 token：小程序（mp）、管理后台（admin）、大屏（screen），分别通过对应登录接口获取，互不通用。

## 小程序 `/mp`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /mp/login | 微信登录 `{code}`（DEV_MODE 下支持 `dev_test` / `dev_worker`） |
| GET | /mp/me | 当前用户 |
| POST | /mp/bind-phone | 绑定手机 `{phone, name}` |
| GET | /mp/queue | 队列概览（他人订单脱敏，含本人装车中订单详情） |
| GET | /mp/config/public | 公开配置 |
| GET | /mp/wallet | 余额 |
| GET | /mp/wallet/ledgers | 流水 |
| POST | /mp/wallet/recharge | 创建充值单 |
| POST | /mp/wallet/recharge/confirm | 开发模式确认充值 |
| POST | /mp/wallet/withdraw | 提现（开发模式模拟到账） |
| POST | /mp/upload | 上传图片 multipart |
| POST | /mp/orders | 创建订单 |
| GET | /mp/orders | 我的订单（`?status=` 可筛选） |
| GET | /mp/orders/:id | 订单详情 |
| POST | /mp/orders/:id/arrive | 确认到达（排队/爽约 → 已到达） |
| POST | /mp/orders/:id/start-loading | 开始装车（已到达 → 装车中，被派工人操作） |
| POST | /mp/orders/:id/complete | 装车结束（装车中 → 已完成） |
| POST | /mp/orders/:id/cancel | 取消订单（装车中订单不可由小程序取消） |
| GET | /mp/worker/tasks | 工人被派订单（`?scope=all` 含历史，默认仅活动单） |

## 管理后台 `/admin`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /admin/login | 登录，返回 token 与角色（super / admin） |
| POST | /admin/verify-password | 敏感操作二次密码验证 |
| GET | /admin/stats/dashboard | 订单概览统计 |
| GET | /admin/stats/daily | 日统计 |
| GET | /admin/stats/range | 日期范围统计 |
| GET | /admin/users | 用户列表 |
| POST | /admin/users | 新增用户（驾驶员/工人） |
| PUT | /admin/users/:id | 修改用户 |
| DELETE | /admin/users/:id | 删除用户 |
| PUT | /admin/users/:id/role | 修改角色 |
| PUT | /admin/users/:id/status | 启用/禁用 |
| POST | /admin/users/:id/recharge | 后台充值 |
| GET | /admin/wallet/ledgers | 流水查询 |
| GET | /admin/orders | 订单列表（`status=all/unfinished/具体状态`，`keyword=` 搜索） |
| GET | /admin/orders/:id | 订单详情 |
| PUT | /admin/orders/:id | 修改订单（已完成/已取消不可改） |
| POST | /admin/orders/:id/assign | 指派工人 `{worker_ids}` |
| POST | /admin/orders/:id/cancel | 取消订单（装车中订单仅此入口可取消） |
| GET | /admin/admins | 管理员账号列表（仅超管） |
| POST | /admin/admins | 新增管理员（仅超管） |
| DELETE | /admin/admins/:id | 删除管理员（仅超管，不能删自己） |
| GET | /admin/config | 获取系统配置 |
| PUT | /admin/config | 更新系统配置（仅超管） |
| GET | /admin/orders/:id/fund-flow | 订单详情 + 该单全部资金流水（含账户流向） |
| PUT | /admin/admins/:id/password | 重置管理员密码（仅超管，含自己） |
| GET | /admin/storage | 服务器磁盘/内存占用与告警状态 |
| POST | /admin/storage/ack | 确认已弹出存储告警（记录提醒时间） |

## 公示大屏 `/screen`

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /screen/login | 口令登录 `{passcode}` |
| GET | /screen/queue | 队列数据（排队含已到达，装车中含开始时间） |
| WS | /screen/ws?token= | WebSocket 实时推送（`queue_update` 消息） |

## 响应格式

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

`code !== 0` 表示业务错误；`401` 表示未登录或 token 失效。

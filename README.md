# 砖厂线上排队系统

前后端分离的砖厂排队管理系统，支持驾驶员小程序下单排队、工人装车、管理后台与公示大屏。

**生产环境已上线**：https://xingmengai.top （管理后台 `/admin`，公示大屏 `/screen`）

## 技术栈

| 模块 | 技术 |
|------|------|
| 后端 | Go 1.22 + Gin + GORM + MySQL |
| 小程序 | 微信原生 |
| Web | Vue 3 + Vite + Element Plus |
| 部署 | 云服务器 Docker Compose + 宿主机 Nginx HTTPS（本地也可用 Docker Compose） |

## 目录结构

```
queuesystem/
  backend/       # Go API
  miniprogram/   # 微信小程序（驾驶员 + 装车工人）
  web/           # 管理后台 + 公示大屏
  deploy/        # Docker Compose、Nginx、生产环境变量与部署脚本
  docs/          # 文档
```

## 文档索引

| 文档 | 内容 |
|------|------|
| [docs/REPORT.md](docs/REPORT.md) | 工作汇报：已完成功能、部署情况、遗留事项 |
| [docs/LOGIC.md](docs/LOGIC.md) | 业务逻辑：订单状态机、派工算法、ETA、资金结算、权限 |
| [docs/API.md](docs/API.md) | API 接口文档 |
| [docs/DEPLOY.md](docs/DEPLOY.md) | 部署指南（云服务器 Docker Compose + 本地 Docker） |

## 快速开始（本地开发）

### 1. 启动 MySQL

确保本地 MySQL 运行，创建数据库 `queuesystem`，或使用 Docker：

```bash
docker run -d --name qs-mysql -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=queuesystem -p 3306:3306 mysql:8.0
```

### 2. 启动后端

```bash
cd backend
set DEV_MODE=true
set MYSQL_DSN=root:root@tcp(localhost:3306)/queuesystem?charset=utf8mb4&parseTime=True&loc=Local
go run ./cmd/server/
```

默认管理员：`admin` / `admin123`（超级管理员）
默认大屏口令：`888888`

### 3. 启动 Web 前端

```bash
cd web
npm install
npm run dev
```

- 管理后台：http://localhost:5173/admin/login
- 公示大屏：http://localhost:5173/screen/login

### 4. 小程序

1. 用微信开发者工具打开 `miniprogram/` 目录
2. 本地调试时将 `miniprogram/config.js` 中 `apiBase` 改为本地后端地址、`devMode` 改为 `true`（显示开发模式登录按钮，后端 `DEV_MODE=true` 时支持 `dev_test` / `dev_worker` 登录码）
3. 生产使用时 `apiBase` 指向 `https://xingmengai.top/api`、`devMode: false`

## 角色说明

| 角色 | 入口 | 说明 |
|------|------|------|
| 驾驶员 | 小程序 | 绑定手机、充值/提现、下单排队、到厂确认、取消订单 |
| 装车工人 | 小程序 | 查看被派订单、开始装车、装车结束 |
| 超级管理员 | Web /admin | 全部权限，含系统配置与管理员账号管理 |
| 普通管理员 | Web /admin | 订单/用户/流水/统计等日常操作（不含系统配置） |
| 公示大屏 | Web /screen | 口令登录，WebSocket 实时展示排队与装车队列 |

## 核心业务

详细规则见 [docs/LOGIC.md](docs/LOGIC.md)，要点：

- **订单流转**：排队中 → 已到达 → 装车中 → 已完成；装车开始前保留原排名，开始后排名归零
- **智能派工**：到达/开始/完成/取消时对全部已到达订单重新派工，空闲工人优先、排名靠前的车优先
- **ETA 预测**：按每 100 片砖平均耗时（近 7 天数据每日自动更新）逐单计算，自动跳过休息时间段（支持跨天）
- **资金**：下单扣保证金（可选扣砖款）；完成/取消统一结算，未装车取消退砖款；爽约按分钟累计、结束时统一扣款
- **爽约**：轮到后超宽限期转爽约，期间完成指定单数仍未到达自动取消
- **监控**：每天 06:00 检查服务器磁盘/内存，占用过高分级弹窗提醒管理后台

## 部署

生产环境已改为 **Docker Compose**（旧 systemd `queuesystem` 已停用）：

- 详见 [docs/DEPLOY.md](docs/DEPLOY.md)
- 容器：`queuesystem-api`（API）、`queuesystem-web`（前端，本机 8081）
- 宿主机 Nginx 继续负责 HTTPS、`/myself/` 个人站；MySQL 本机运行不入容器

```bash
# 本地 Docker
cd web && npm install && npm run build
cd ../deploy
# 编辑 .env
docker compose up -d --build

# 云服务器生产
cd /opt/queuesystem/app/deploy
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

## 默认配置

| 配置项 | 键 | 默认值 |
|--------|----|--------|
| 砖块倍数 | brick_qty_multiple | 1000 |
| 砖块单价（分） | brick_unit_price | 50 |
| 保证金因子（分/片） | deposit_factor | 10 |
| 每单派工人数 | workers_per_order | 2 |
| 默认行程（分钟） | default_travel_minutes | 15 |
| 下单需付砖款 | require_brick_payment | 关闭 |
| 100 片砖装车平均耗时（秒） | secs_per_100_bricks | 100（每日按近 7 天数据自动更新） |
| 爽约宽限期（分钟） | grace_minutes | 30 |
| 爽约扣款（分/分钟） | noshow_deduct_per_minute | 5 |
| 爽约自动取消单数 | noshow_cancel_after_x | 3 |
| 休息时间段 | rest_periods | 空（JSON，支持跨天如 22:00-06:00） |
| 大屏口令 | screen_passcode | 888888 |

可在管理后台「系统配置」中修改（仅超级管理员）。

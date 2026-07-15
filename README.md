# 砖厂线上排队系统

前后端分离的砖厂排队管理系统，支持驾驶员小程序下单排队、工人装车、管理后台与公示大屏。

## 技术栈

| 模块 | 技术 |
|------|------|
| 后端 | Go 1.22 + Gin + GORM + MySQL |
| 小程序 | 微信原生 |
| Web | Vue 3 + Vite + Element Plus |
| 部署 | Docker Compose + Nginx |

## 目录结构

```
queuesystem/
  backend/       # Go API
  miniprogram/   # 微信小程序
  web/           # 管理后台 + 公示大屏
  deploy/        # Docker Compose 部署
  docs/          # 文档
```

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

默认管理员：`admin` / `admin123`  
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
2. 修改 `app.js` 中 `apiBase` 为你的后端地址
3. 开发模式可使用「开发模式登录」按钮（`DEV_MODE=true` 时后端支持 `dev_test` / `dev_worker` 码）

## Docker 部署

```bash
cd deploy
cp .env.example .env   # 修改 JWT_SECRET 等
cd ../web && npm install && npm run build
cd ../deploy
docker compose up -d --build
```

访问 http://服务器IP/admin/login

## 角色说明

| 角色 | 入口 | 说明 |
|------|------|------|
| 驾驶员 | 小程序 | 绑定手机、充值、下单排队、到厂确认、装车完成 |
| 装车工人 | 小程序 | 查看装车任务、确认装车完成 |
| 管理者 | Web /admin | 订单/用户/配置/统计/充值 |
| 公示大屏 | Web /screen | 口令登录后展示排队与装车队列 |

## 核心业务

- 虚拟余额账户：后台充值 + 微信支付充值（预留扩展，开发模式可模拟）
- 下单扣保证金（可选扣砖款），余额不足禁止下单
- 砖块数量须为后台配置倍数
- 排队 ETA 预测与建议出发时间
- 爽约自动扣款与取消
- 到达确认后进入装车队列，自动/手动派工

## 迁移

备份以下内容后在新服务器恢复：

1. MySQL 数据：`mysqldump queuesystem > backup.sql`
2. 上传文件：`uploads` 卷或目录
3. 环境变量：`.env`

```bash
docker compose down
# 恢复数据后
docker compose up -d
```

## 默认配置

| 配置项 | 默认值 |
|--------|--------|
| 砖块倍数 | 1000 |
| 砖块单价 | 50 分 |
| 保证金因子 | 10 |
| 默认行程 | 15 分钟 |
| 大屏口令 | 888888 |
| 下单需付砖款 | 关闭 |

可在管理后台「系统配置」中修改。

# 部署指南

## 环境要求

- Docker & Docker Compose
- Node.js 18+（构建 Web 前端）
- 微信开发者工具（小程序）

## 生产部署步骤

### 1. 配置环境变量

```bash
cd deploy
cp .env.example .env
```

编辑 `.env`：

| 变量 | 说明 |
|------|------|
| MYSQL_ROOT_PASSWORD | MySQL 密码 |
| JWT_SECRET | JWT 签名密钥（务必修改） |
| DEV_MODE | 生产环境设为 `false` |
| WX_APP_ID | 微信小程序 AppID |
| WX_APP_SECRET | 微信小程序 Secret |
| WX_MCH_ID | 微信支付商户号（充值用） |
| WX_PAY_KEY | 微信支付密钥 |
| WX_NOTIFY_URL | 支付回调地址 |

### 2. 构建 Web 前端

```bash
cd web
npm install
npm run build
```

### 3. 启动服务

```bash
cd deploy
docker compose up -d --build
```

### 4. 验证

- 健康检查：`curl http://localhost/health`
- 管理后台：`http://域名/admin/login`
- 公示大屏：`http://域名/screen/login`

## 数据备份

```bash
# MySQL
docker compose exec mysql mysqldump -uroot -p queuesystem > backup.sql

# 上传文件
docker run --rm -v deploy_uploads_data:/data -v $(pwd):/backup alpine tar czf /backup/uploads.tar.gz /data
```

## 数据恢复

```bash
docker compose exec -T mysql mysql -uroot -p queuesystem < backup.sql
```

## Nginx 说明

- `/api/*` 反代到 Go API
- `/uploads/*` 反代到 API 静态文件
- 其他路径托管 Vue 构建产物

## 微信小程序配置

1. 在微信公众平台配置服务器域名（request、uploadFile）
2. 修改 `miniprogram/app.js` 中 `apiBase` 为 `https://你的域名/api`
3. 修改 `miniprogram/project.config.json` 中的 `appid`

## 开发模式

本地开发时设置 `DEV_MODE=true`：

- 小程序可用 `dev_test` / `dev_worker` 模拟登录
- 微信充值可走 mock 确认接口
- 无需配置微信 AppID

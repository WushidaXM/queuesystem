# 部署指南

生产环境采用 **Docker Compose** 部署排队系统（API + Web），宿主机 Nginx 继续负责 HTTPS 终结、个人网站 `/myself/` 与 MySQL 外网端口转发。MySQL 保持本机运行，不被容器替换。

服务器：Ubuntu 24.04，域名 `xingmengai.top`。

## 一、架构说明

```
浏览器
  │ HTTPS :443
  ▼
宿主机 Nginx（证书、/myself/、/static/、33306→MySQL）
  ├─ /api/ 、/health  ──► Docker api（network_mode=host，:8080）
  ├─ /uploads/        ──► /opt/queuesystem/uploads（与 api 共用挂载）
  └─ / 、/admin、/screen ──► Docker web（127.0.0.1:8081）
```

| 组件 | 位置 / 名称 | 说明 |
|------|-------------|------|
| 应用代码 | `/opt/queuesystem/app/` | backend、web/dist、deploy 配置 |
| 上传文件 | `/opt/queuesystem/uploads/` | 与 api 容器挂载共用 |
| API 容器 | `queuesystem-api` | host 网络，直连本机 MySQL `127.0.0.1:3306` |
| Web 容器 | `queuesystem-web` | 仅本机 `8081→80`，由宿主机 Nginx 反代 |
| Compose | `deploy/docker-compose.prod.yml` | 生产编排 |
| 环境变量 | `deploy/.env.prod` | 生产密钥与 DSN |
| 旧 systemd | `queuesystem.service` | **已停用**，改由 Docker 托管 |

## 二、首次部署 / 重新部署

在能 SSH 到服务器的机器上（或本仓库 `deploy/sshtool`）：

### 1. 本地准备

```bash
# 构建前端
cd web && npm install && npm run build

# 打包（示例：backend + web/dist + deploy 配置）
# 解压到服务器 /opt/queuesystem/app/
```

### 2. 服务器安装 Docker（仅首次）

```bash
# Ubuntu
curl -fsSL https://get.docker.com | sh
# 或使用仓库内脚本 deploy/sshtool/install-docker.sh
systemctl enable --now docker
```

### 3. 停掉旧的二进制部署

```bash
systemctl stop queuesystem
systemctl disable queuesystem
```

**不要**停止 `mysql` / 宿主机 `nginx`（个人站与证书依赖它们）。

### 4. 启动 Docker 服务

```bash
cd /opt/queuesystem/app/deploy
# 确认 .env.prod 中 MYSQL_DSN 为 127.0.0.1:3306（host 网络）
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

更新宿主机 Nginx 站点配置（仓库内 `deploy/nginx-site-remote.conf`）：

```bash
cp /opt/queuesystem/app/deploy/nginx-site-remote.conf /etc/nginx/sites-available/default
nginx -t && systemctl reload nginx
```

也可直接执行：`deploy/sshtool/docker-deploy.sh`（需已把应用放到 `/opt/queuesystem/app`）。

### 5. 验证

```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod ps
curl http://127.0.0.1:8080/health
curl -k https://xingmengai.top/health
curl -k -o /dev/null -w "%{http_code}\n" https://xingmengai.top/admin/login
curl -k -o /dev/null -w "%{http_code}\n" https://xingmengai.top/myself/
systemctl is-active mysql nginx   # 应为 active
systemctl is-active queuesystem   # 应为 inactive
```

## 三、日常更新

```bash
# 1. 本地改代码后重新 build 前端，同步到服务器 /opt/queuesystem/app
# 2. 服务器上：
cd /opt/queuesystem/app/deploy
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build
```

仅改前端静态文件时，更新 `web/dist` 后重启 web 容器即可：

```bash
docker restart queuesystem-web
```

## 四、环境变量（`.env.prod`）

| 变量 | 说明 |
|------|------|
| MYSQL_DSN | `root:...@tcp(127.0.0.1:3306)/queuesystem?...`（api 使用 host 网络） |
| JWT_SECRET | JWT 签名密钥 |
| DEV_MODE | 当前 `true`（模拟充值/提现）；接入真实支付后改 `false` |
| WX_APP_ID / WX_APP_SECRET | 微信小程序凭据 |
| WX_MCH_ID / WX_PAY_KEY / WX_NOTIFY_URL | 微信支付（可留空） |

## 五、本地 Docker 开发

本地可继续用默认 `docker-compose.yml`（映射宿主机 80）：

```bash
cd web && npm run build
cd ../deploy
# 编辑 .env（可用云库 xingmengai.top:33306）
docker compose up -d --build
```

访问 `http://localhost/admin/login`。

## 六、数据备份与恢复

```bash
# MySQL（本机或经 33306）
mysqldump -uroot -p queuesystem > backup.sql

# 上传文件
tar czf uploads-backup.tar.gz -C /opt/queuesystem uploads

# 恢复
mysql -uroot -p queuesystem < backup.sql
tar xzf uploads-backup.tar.gz -C /opt/queuesystem
```

## 七、微信小程序配置

1. 公众平台 → 服务器域名：将 `https://xingmengai.top` 加入 request / uploadFile / downloadFile。
2. `miniprogram/config.js`：生产 `apiBase: 'https://xingmengai.top/api'`、`devMode: false`。
3. `project.config.json` 的 `appid` 须与 `.env.prod` 中 `WX_APP_ID` 一致。
4. 体验版：开发者工具上传 → 公众平台选为体验版 → 添加体验成员。

## 八、开发模式说明

`DEV_MODE=true` 时：

- 小程序可用 `dev_test` / `dev_worker` 模拟登录
- 充值/提现走 Mock
- 配置了 AppSecret 后，真实微信 `code` 登录仍可用

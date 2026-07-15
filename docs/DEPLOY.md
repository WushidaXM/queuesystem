# 部署指南

生产环境当前采用**云服务器直接部署**（systemd + Nginx），本地开发可用 Docker Compose。

## 一、云服务器部署（当前生产方式）

服务器：Ubuntu 24.04，域名 `xingmengai.top`，已有 Nginx 与 MySQL。

### 部署结构

| 组件 | 位置 | 说明 |
|------|------|------|
| 后端二进制 | `/opt/queuesystem/bin/server` | Windows 上交叉编译（GOOS=linux GOARCH=amd64） |
| Web 静态文件 | `/opt/queuesystem/web/` | `npm run build` 产物 |
| 上传文件 | `/opt/queuesystem/uploads/` | 车辆图片等 |
| systemd 服务 | `/etc/systemd/system/queuesystem.service` | 开机自启、崩溃自动重启，环境变量写在 unit 内 |
| Nginx 站点 | `/etc/nginx/sites-available/default` | HTTPS，反代 API 与 WebSocket，托管 Web |

参考文件：`deploy/queuesystem.service`（systemd 单元）、`deploy/nginx-site-remote.conf`（Nginx 站点配置）。

### Nginx 路由

- `/api/` → 反代 `127.0.0.1:8080`（含 WebSocket 升级，需 `map $http_upgrade $connection_upgrade` 配合，否则大屏 WS 握手 400）
- `/uploads/` → 反代后端静态文件
- `/health` → 后端健康检查
- `/`（含 `/admin`、`/screen`）→ `/opt/queuesystem/web` SPA
- `/myself/`、`/static/` → 保留原个人网站与静态资源

### 更新发布步骤

```bash
# 1. 本地构建（Windows PowerShell）
cd backend
$env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
go build -o ../deploy/server-linux-amd64 ./cmd/server/
cd ../web; npm run build

# 2. 上传到服务器（scp 或 deploy/sshtool 脚本）
#    server-linux-amd64 → /opt/queuesystem/bin/server
#    web/dist/*         → /opt/queuesystem/web/

# 3. 服务器上重启
systemctl restart queuesystem
systemctl status queuesystem
```

### 环境变量（systemd unit 内）

| 变量 | 说明 |
|------|------|
| PORT | 后端端口，默认 8080 |
| MYSQL_DSN | 服务器上直连本机 MySQL `127.0.0.1:3306` |
| JWT_SECRET | JWT 签名密钥 |
| UPLOAD_DIR | `/opt/queuesystem/uploads` |
| DEV_MODE | 当前为 `true`（保留模拟充值/提现），接入真实支付后改 `false` |
| WX_APP_ID / WX_APP_SECRET | 微信小程序凭据（真实微信登录必需） |

### 验证

```bash
curl https://xingmengai.top/health          # {"code":0,...}
systemctl is-active queuesystem nginx mysql # 均为 active
```

## 二、本地 Docker 部署

### 1. 配置环境变量

编辑 `deploy/.env`：

| 变量 | 说明 |
|------|------|
| MYSQL_DSN | 数据库连接串 |
| JWT_SECRET | JWT 签名密钥（务必修改） |
| DEV_MODE | 本地开发设为 `true` |
| WX_APP_ID / WX_APP_SECRET | 微信小程序凭据 |
| WX_MCH_ID / WX_PAY_KEY / WX_NOTIFY_URL | 微信支付（可留空，Mock 模式） |

### 2. 构建并启动

```bash
cd web && npm install && npm run build
cd ../deploy
docker compose up -d --build
```

访问 `http://localhost/admin/login`。

### 3. 数据备份与恢复

```bash
# MySQL 备份
mysqldump -h<host> -P<port> -uroot -p queuesystem > backup.sql
# 上传文件（Docker 卷）
docker run --rm -v deploy_uploads_data:/data -v $(pwd):/backup alpine tar czf /backup/uploads.tar.gz /data
# 恢复
mysql -h<host> -uroot -p queuesystem < backup.sql
```

服务器直接部署时备份 `/opt/queuesystem/uploads/` 目录即可。

## 三、微信小程序配置

1. 微信公众平台 → 开发设置 → 服务器域名，添加 `https://xingmengai.top` 到 request / uploadFile / downloadFile 合法域名。
2. `miniprogram/config.js`：生产 `apiBase: 'https://xingmengai.top/api'`、`devMode: false`；本地调试改回本地地址并开 `devMode`。
3. `miniprogram/project.config.json` 中 `appid` 须与后端 `WX_APP_ID` 一致。
4. 分发体验版：开发者工具上传代码 → 公众平台选为体验版 → 添加体验成员 → 分享二维码。

## 四、开发模式说明

后端 `DEV_MODE=true` 时：

- 小程序可用 `dev_test`（驾驶员）/ `dev_worker`（工人）模拟登录
- 微信充值走 Mock 确认接口，提现模拟到账
- 不影响真实微信登录（配置了 AppSecret 后真实 code 正常换取 openid）

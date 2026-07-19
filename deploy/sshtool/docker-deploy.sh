#!/bin/bash
# 停旧 systemd 项目并用 Docker Compose 启动
set -e
APP=/opt/queuesystem/app
UPLOADS=/opt/queuesystem/uploads

echo "=== stop old systemd service ==="
systemctl stop queuesystem 2>/dev/null || true
systemctl disable queuesystem 2>/dev/null || true

echo "=== ensure dirs ==="
mkdir -p "$APP" "$UPLOADS" /opt/queuesystem/web

echo "=== update host nginx ==="
cp "$APP/deploy/nginx-site-remote.conf" /etc/nginx/sites-available/default
if [ -f /etc/nginx/sites-enabled/default ] && [ ! -L /etc/nginx/sites-enabled/default ]; then
  cp "$APP/deploy/nginx-site-remote.conf" /etc/nginx/sites-enabled/default
fi
nginx -t
systemctl reload nginx

echo "=== docker compose up ==="
cd "$APP/deploy"
docker compose -f docker-compose.prod.yml --env-file .env.prod down --remove-orphans 2>/dev/null || true
docker rm -f queuesystem-api queuesystem-web 2>/dev/null || true
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d --build

echo "=== wait health ==="
for i in 1 2 3 4 5 6 7 8 9 10; do
  if curl -sf http://127.0.0.1:8080/health >/dev/null; then
    echo "api healthy"
    break
  fi
  sleep 3
done

echo "=== status ==="
docker compose -f docker-compose.prod.yml --env-file .env.prod ps
curl -s http://127.0.0.1:8080/health; echo
curl -s -o /dev/null -w "web8081:%{http_code}\n" http://127.0.0.1:8081/
curl -s -k -o /dev/null -w "https_health:%{http_code}\n" https://127.0.0.1/health -H 'Host: xingmengai.top'
curl -s -k -o /dev/null -w "https_admin:%{http_code}\n" https://127.0.0.1/admin/login -H 'Host: xingmengai.top'
curl -s -k -o /dev/null -w "https_myself:%{http_code}\n" https://127.0.0.1/myself/ -H 'Host: xingmengai.top'
curl -s -k -o /dev/null -w "https_uploads:%{http_code}\n" https://127.0.0.1/uploads/2026/07/20260718_164eea51.png -H 'Host: xingmengai.top'
systemctl is-active mysql nginx
ss -tlnp | grep -E ':(80|443|8080|8081|3306)\b' || true

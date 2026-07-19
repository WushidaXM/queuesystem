#!/bin/bash
set -e
systemctl stop queuesystem
cp /tmp/qsdeploy/server /opt/queuesystem/bin/server
chmod +x /opt/queuesystem/bin/server
rm -rf /opt/queuesystem/web/*
tar -xzf /tmp/qsdeploy/webdist.tar.gz -C /opt/queuesystem/web
cp /tmp/qsdeploy/nginx-default /etc/nginx/sites-available/default
if [ -f /etc/nginx/sites-enabled/default ] && [ ! -L /etc/nginx/sites-enabled/default ]; then
  cp /tmp/qsdeploy/nginx-default /etc/nginx/sites-enabled/default
fi
nginx -t
systemctl reload nginx
systemctl start queuesystem
sleep 2
systemctl is-active queuesystem nginx
echo "---"
curl -s -o /dev/null -w "uploads nginx: %{http_code} type=%{content_type} size=%{size_download}\n" -k https://127.0.0.1/uploads/2026/07/20260718_164eea51.png -H 'Host: xingmengai.top'
curl -s http://127.0.0.1:8080/health; echo
ls /opt/queuesystem/web/assets/Board*

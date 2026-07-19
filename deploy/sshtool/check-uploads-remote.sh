#!/bin/bash
echo "=== uploads dir ==="
ls -la /opt/queuesystem/uploads/2026/07/ 2>/dev/null | head -15
echo "=== sample file ==="
ls -la /opt/queuesystem/uploads/2026/07/20260718_164eea51.png 2>/dev/null
echo "=== service env ==="
systemctl show queuesystem -p Environment --no-pager
echo "=== curl local ==="
curl -s -o /dev/null -w "%{http_code} %{content_type} %{size_download}\n" http://127.0.0.1:8080/uploads/2026/07/20260718_164eea51.png
echo "=== nginx uploads ==="
curl -s -k -o /dev/null -w "%{http_code} %{content_type} %{size_download}\n" https://127.0.0.1/uploads/2026/07/20260718_164eea51.png -H 'Host: xingmengai.top'
echo "=== web board assets ==="
ls /opt/queuesystem/web/assets/Board* 2>/dev/null

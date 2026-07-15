#!/bin/bash
PASS=$(mysql -uroot -p123456 -N -e "SELECT value FROM queuesystem.system_configs WHERE \`key\`='screen_passcode'" 2>/dev/null)
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/api/screen/login -H 'Content-Type: application/json' -d "{\"passcode\":\"$PASS\"}" | sed -E 's/.*token":"([^"]+).*/\1/')
echo "== direct backend =="
curl -s -i --max-time 5 "http://127.0.0.1:8080/api/screen/ws?token=$TOKEN" \
  -H 'Upgrade: websocket' -H 'Connection: Upgrade' \
  -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' -H 'Sec-WebSocket-Version: 13' | head -8
echo "== via nginx =="
curl -s -i -k --max-time 5 "https://127.0.0.1/api/screen/ws?token=$TOKEN" \
  -H 'Host: xingmengai.top' -H 'Upgrade: websocket' -H 'Connection: Upgrade' \
  -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' -H 'Sec-WebSocket-Version: 13' | head -8

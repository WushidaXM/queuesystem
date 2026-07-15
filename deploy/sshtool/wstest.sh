#!/bin/bash
PASS=$(mysql -uroot -p123456 -N -e "SELECT value FROM queuesystem.system_configs WHERE \`key\`='screen_passcode'" 2>/dev/null)
echo "passcode=$PASS"
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/api/screen/login -H 'Content-Type: application/json' -d "{\"passcode\":\"$PASS\"}" | sed -E 's/.*token":"([^"]+).*/\1/')
echo "token_len=${#TOKEN}"
curl -s -k -o /dev/null -w 'ws upgrade http: %{http_code}\n' "https://127.0.0.1/api/screen/ws?token=$TOKEN" \
  -H 'Host: xingmengai.top' -H 'Upgrade: websocket' -H 'Connection: Upgrade' \
  -H 'Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==' -H 'Sec-WebSocket-Version: 13' --max-time 5

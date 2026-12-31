#!/bin/bash
# macOS only. Keep development credentials and LAN settings out of release builds.
set -euo pipefail
cd "$(dirname "$0")/.."
cli="${WECHAT_CLI:-/Applications/wechatwebdevtools.app/Contents/MacOS/cli}"
root="$PWD/dist/device"
export UNI_OUTPUT_DIR="$root/mp-weixin"
mkdir -p "$root"
rm -f "$root/preview.png"
if [[ -n "${DEVICE_API_ORIGIN:-}" ]]; then
  export VITE_IDENTITY_BASE_URL="${DEVICE_API_ORIGIN%/}"
else
  ip=$(ipconfig getifaddr "${DEVICE_INTERFACE:-en0}") || { echo '请指定 DEVICE_INTERFACE 或 DEVICE_API_ORIGIN'; exit 1; }
  export VITE_IDENTITY_BASE_URL="http://$ip:8081"
fi
node --input-type=module <<'JS'
import {isIP} from 'node:net';
const origin = process.env.VITE_IDENTITY_BASE_URL;
const {hostname, protocol, origin: canonical} = new URL(origin);
const lan = isIP(hostname) === 4 && /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(hostname);
if (canonical !== origin || /^(localhost|127\.|\[::1\])/.test(hostname) ||
    !(protocol === 'https:' || (protocol === 'http:' && lan))) throw Error('请使用局域网 IPv4 或 HTTPS 服务地址');
for (const path of ['/health/ready', '/v1/meetups']) {
  const response = await fetch(origin + path, {redirect:'error', signal:AbortSignal.timeout(6000)});
  const {code, data} = await response.json();
  if (!response.ok || code !== '1000000' || !(path === '/health/ready' ? data?.ready : Array.isArray(data))) throw Error(path + ' 检查失败');
}
console.log('服务就绪', origin);
JS
"$cli" islogin | grep -Eq '"login" *: *true' || { echo '请登录微信开发者工具'; exit 1; }

# uni dev enables HTTP only in this isolated preview. Stop after the first successful compile.
log="$root/build.log"
node_modules/.bin/uni -p mp-weixin >"$log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
for ((i=0; i<120; i++)); do
  grep -q 'Build complete' "$log" && break
  kill -0 "$pid" 2>/dev/null || break
  sleep 1
done
grep -q 'Build complete' "$log" || { tail -40 "$log"; exit 1; }
kill "$pid"
wait "$pid" || true
trap - EXIT
cd "$UNI_OUTPUT_DIR"
grep -Fq "$VITE_IDENTITY_BASE_URL" config/identity.js
# uni copies the original design exports too. Only resize the disposable preview copies.
rm -f static/groups/*-strip.jpg
sips -Z 420 static/profile-a/decorative-tickets.png >/dev/null
sips -Z 480 -s formatOptions 65 static/group-detail/*.jpg static/posterwall/*.jpg static/profile-a/*.jpg >/dev/null
sips -Z 960 -s formatOptions 75 static/entry/city-walk.jpg >/dev/null
"$cli" preview --project "$UNI_OUTPUT_DIR" --qr-format image --qr-output "$root/preview.png" --info-output "$root/info.json"
test -s "$root/preview.png"
echo "$root/preview.png"

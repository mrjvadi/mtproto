#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────
#  MTProto Node Agent — هر ۱۵ ثانیه آمار ارسال می‌کند
#  نصب:  bash <(curl -s https://yourpanel.com/agent.sh)
#  یا:   chmod +x agent.sh && sudo ./agent.sh
# ─────────────────────────────────────────────────────────────
set -euo pipefail

# ── تنظیمات ─────────────────────────────────────────────────
PANEL_URL="${PANEL_URL:-http://PANEL_IP:8080}"
TOKEN="${TOKEN:-change-this-secret-token-in-production}"
INTERVAL="${INTERVAL:-15}"
LOG_FILE="/var/log/mtproto-agent.log"
PID_FILE="/var/run/mtproto-agent.pid"

# ── ابزارها ──────────────────────────────────────────────────
require(){ command -v "$1" &>/dev/null || { echo "❌ $1 required"; exit 1; }; }
require curl; require awk; require cat

# ── آدرس IP سرور ─────────────────────────────────────────────
get_ip(){
  curl -s --max-time 5 ifconfig.me 2>/dev/null \
  || curl -s --max-time 5 api.ipify.org 2>/dev/null \
  || hostname -I | awk '{print $1}'
}

# ── آمار سیستم ──────────────────────────────────────────────
get_cpu(){
  awk '{u=$2+$4; t=$2+$4+$5; if(NR==1){u1=u;t1=t} else {printf "%d", (u-u1)*100/(t-t1)}}' \
    <(cat /proc/stat|grep '^cpu ') <(sleep 1; cat /proc/stat|grep '^cpu ')
}

get_ram(){
  awk '/MemTotal/{t=$2} /MemAvailable/{a=$2} END{printf "%d",(t-a)*100/t}' /proc/meminfo
}

get_connections(){
  ss -s 2>/dev/null | awk '/TCP:/{print $4+0}' || netstat -an 2>/dev/null | grep -c ESTABLISHED || echo 0
}

get_rx_bytes(){
  awk '/eth0|ens|enp/{print $2; exit}' /proc/net/dev 2>/dev/null || echo 0
}

get_tx_bytes(){
  awk '/eth0|ens|enp/{print $10; exit}' /proc/net/dev 2>/dev/null || echo 0
}

# ── ارسال heartbeat ──────────────────────────────────────────
send_beat(){
  local ip cpu ram conns rx tx payload
  ip=$(get_ip)
  cpu=$(get_cpu)
  ram=$(get_ram)
  conns=$(get_connections)
  rx=$(get_rx_bytes)
  tx=$(get_tx_bytes)

  payload=$(cat <<JSON
{
  "ip":          "${ip}",
  "cpu":         ${cpu},
  "ram":         ${ram},
  "connections": ${conns},
  "rx_bytes":    ${rx},
  "tx_bytes":    ${tx}
}
JSON
)

  local http_code
  http_code=$(curl -s -o /dev/null -w "%{http_code}" \
    --max-time 10 \
    -X POST "${PANEL_URL}/api/heartbeat" \
    -H "Content-Type: application/json" \
    -H "X-Panel-Token: ${TOKEN}" \
    -d "${payload}" 2>/dev/null)

  if [[ "${http_code}" == "200" ]]; then
    echo "$(date '+%H:%M:%S') ✅ beat sent — cpu=${cpu}% ram=${ram}% conns=${conns}"
  else
    echo "$(date '+%H:%M:%S') ⚠️  beat failed (http ${http_code})"
  fi
}

# ── نصب به عنوان سرویس systemd ──────────────────────────────
install_service(){
  local script_path="/usr/local/bin/mtproto-agent.sh"
  cp "$0" "${script_path}"
  chmod +x "${script_path}"

  cat > /etc/systemd/system/mtproto-agent.service <<EOF
[Unit]
Description=MTProto Panel Node Agent
After=network.target

[Service]
Type=simple
ExecStart=${script_path} --run
Environment="PANEL_URL=${PANEL_URL}"
Environment="TOKEN=${TOKEN}"
Environment="INTERVAL=${INTERVAL}"
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

  systemctl daemon-reload
  systemctl enable --now mtproto-agent
  echo "✅ Service installed and started"
  systemctl status mtproto-agent --no-pager
}

# ── حلقه اصلی ───────────────────────────────────────────────
run_loop(){
  echo "🚀 MTProto Agent starting — panel: ${PANEL_URL}"
  echo $$ > "${PID_FILE}"
  trap 'rm -f ${PID_FILE}; exit 0' SIGTERM SIGINT
  while true; do
    send_beat | tee -a "${LOG_FILE}"
    sleep "${INTERVAL}"
  done
}

# ── آرگومان‌ها ───────────────────────────────────────────────
case "${1:-}" in
  --install)  install_service ;;
  --run)      run_loop ;;
  --once)     send_beat ;;
  *)
    echo "Usage:"
    echo "  PANEL_URL=http://1.2.3.4:8080 TOKEN=yourtoken $0 --install"
    echo "  $0 --run      # foreground loop"
    echo "  $0 --once     # send one beat"
    run_loop
    ;;
esac

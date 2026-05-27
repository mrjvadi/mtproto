#!/usr/bin/env bash
# ════════════════════════════════════════════════════════════
#  MTProto Panel — Node Agent
#  هر ۱۵ ثانیه آمار CPU/RAM/Connections رو به پنل می‌فرسته
#
#  نصب:
#    curl -fsSL http://PANEL:8080/scripts/agent.sh | \
#      PANEL_URL="http://PANEL:8080" NODE_TOKEN="abc123" bash -s -- --install
# ════════════════════════════════════════════════════════════
set -euo pipefail

PANEL_URL="${PANEL_URL:-}"
NODE_TOKEN="${NODE_TOKEN:-}"
MASTER_TOKEN="${MASTER_TOKEN:-}"
INTERVAL="${INTERVAL:-15}"
AGENT_BIN="/usr/local/bin/mtproto-agent"
SERVICE_NAME="mtproto-agent"
LOG_FILE="/var/log/mtproto-agent.log"

R='\033[0;31m'; G='\033[0;32m'; C='\033[0;36m'; Y='\033[1;33m'; N='\033[0m'
ok()   { echo -e "${G}[agent] $*${N}"; }
info() { echo -e "${C}[agent] $*${N}"; }
warn() { echo -e "${Y}[agent] $*${N}"; }
die()  { echo -e "${R}[agent] $*${N}"; exit 1; }

check_config(){
  [[ -z "$PANEL_URL" ]] && die "PANEL_URL is not set"
  [[ -z "$NODE_TOKEN" && -z "$MASTER_TOKEN" ]] && die "NODE_TOKEN or MASTER_TOKEN must be set"
  [[ $EUID -eq 0 ]] || die "Run as root"
}

get_iface(){
  ip route 2>/dev/null | awk '/default/{print $5; exit}' || ls /sys/class/net | grep -v lo | head -1
}

get_cpu(){
  local f1 f2 u1 t1 u2 t2
  f1=$(grep '^cpu ' /proc/stat); sleep 1; f2=$(grep '^cpu ' /proc/stat)
  u1=$(echo "$f1" | awk '{print $2+$4}'); t1=$(echo "$f1" | awk '{print $2+$3+$4+$5+$6+$7+$8}')
  u2=$(echo "$f2" | awk '{print $2+$4}'); t2=$(echo "$f2" | awk '{print $2+$3+$4+$5+$6+$7+$8}')
  echo $(( (u2-u1)*100 / (t2-t1+1) ))
}

get_ram(){
  awk '/MemTotal/{t=$2} /MemAvailable/{a=$2} END{printf "%d",(t-a)*100/t}' /proc/meminfo
}

get_connections(){
  ss -t state established 2>/dev/null | tail -n +2 | wc -l || echo 0
}

get_rx(){ local i; i=$(get_iface); awk -v i="$i" '$1==i":"{print $2}' /proc/net/dev 2>/dev/null || echo 0; }
get_tx(){ local i; i=$(get_iface); awk -v i="$i" '$1==i":"{print $10}' /proc/net/dev 2>/dev/null || echo 0; }

send_beat(){
  local cpu ram conns rx tx server_ip auth_header body code ts
  cpu=$(get_cpu); ram=$(get_ram); conns=$(get_connections); rx=$(get_rx); tx=$(get_tx)
  server_ip=$(ip route get 8.8.8.8 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") print $(i+1); exit}' || hostname -I | awk '{print $1}')
  body=$(printf '{"ip":"%s","cpu":%d,"ram":%d,"connections":%d,"rx_bytes":%d,"tx_bytes":%d}' "$server_ip" "$cpu" "$ram" "$conns" "$rx" "$tx")
  [[ -n "$NODE_TOKEN" ]] && auth_header="X-Node-Token: ${NODE_TOKEN}" || auth_header="X-Panel-Token: ${MASTER_TOKEN}"
  code=$(curl -s -o /dev/null -w "%{http_code}" --max-time 10 --retry 2 --retry-delay 3 \
    -X POST "${PANEL_URL}/api/heartbeat" -H "Content-Type: application/json" -H "$auth_header" -d "$body" 2>/dev/null || echo "000")
  ts=$(date '+%Y-%m-%d %H:%M:%S')
  case "$code" in
    200) echo "$ts  OK   cpu=${cpu}%  ram=${ram}%  conns=${conns}" ;;
    401) echo "$ts  ERR  Invalid token (401)" ;;
    000) echo "$ts  ERR  Cannot reach panel" ;;
    *)   echo "$ts  ERR  HTTP ${code}" ;;
  esac
}

run_loop(){
  info "Agent started — ${PANEL_URL}  interval=${INTERVAL}s"
  echo "$$" > /run/mtproto-agent.pid
  trap 'rm -f /run/mtproto-agent.pid; exit 0' SIGTERM SIGINT
  while true; do send_beat | tee -a "${LOG_FILE}"; sleep "${INTERVAL}"; done
}

install_service(){
  check_config
  info "Installing to ${AGENT_BIN}..."
  cp "$0" "${AGENT_BIN}"; chmod +x "${AGENT_BIN}"
  cat > "/etc/systemd/system/${SERVICE_NAME}.service" << UNIT
[Unit]
Description=MTProto Panel Node Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${AGENT_BIN} --run
Environment="PANEL_URL=${PANEL_URL}"
Environment="NODE_TOKEN=${NODE_TOKEN}"
Environment="MASTER_TOKEN=${MASTER_TOKEN}"
Environment="INTERVAL=${INTERVAL}"
Restart=always
RestartSec=15
StandardOutput=append:${LOG_FILE}
StandardError=append:${LOG_FILE}

[Install]
WantedBy=multi-user.target
UNIT
  systemctl daemon-reload
  systemctl enable "${SERVICE_NAME}"
  systemctl restart "${SERVICE_NAME}"
  sleep 2
  systemctl is-active --quiet "${SERVICE_NAME}" && ok "Agent running" || warn "Check: journalctl -u ${SERVICE_NAME} -n 20"
}

uninstall_service(){
  systemctl stop "${SERVICE_NAME}" 2>/dev/null || true
  systemctl disable "${SERVICE_NAME}" 2>/dev/null || true
  rm -f "/etc/systemd/system/${SERVICE_NAME}.service" "${AGENT_BIN}"
  systemctl daemon-reload
  ok "Removed"
}

case "${1:-}" in
  --install)   install_service ;;
  --uninstall) uninstall_service ;;
  --run)       run_loop ;;
  --once)      check_config; send_beat ;;
  --status)    systemctl status "${SERVICE_NAME}" --no-pager; echo; tail -20 "${LOG_FILE}" 2>/dev/null ;;
  *) echo "Usage: PANEL_URL=... NODE_TOKEN=... $0 --install"; exit 1 ;;
esac

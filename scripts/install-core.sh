#!/usr/bin/env bash
# ════════════════════════════════════════════════════════════
#  MTProto Panel — Core Node Install
#  نصب telemt + agent با یک TOKEN اختصاصی برای این سرور
#
#  استفاده:
#    curl -fsSL http://PANEL:8080/scripts/install-core.sh | \
#      PANEL_URL="http://PANEL:8080" \
#      NODE_TOKEN="<token-from-panel>" \
#      SECRET="<32hex>" \
#      TLS_DOMAIN="petrovich.ru" \
#      bash
#
#  یا با دانلود مستقیم:
#    wget http://PANEL:8080/scripts/install-core.sh
#    PANEL_URL=... NODE_TOKEN=... SECRET=... bash install-core.sh
# ════════════════════════════════════════════════════════════
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive

# ── Config از environment ────────────────────────────────────
PANEL_URL="${PANEL_URL:-}"
NODE_TOKEN="${NODE_TOKEN:-}"            # per-node token از پنل
SECRET="${SECRET:-}"                   # 32 hex — خودکار اگه خالی باشه
TLS_DOMAIN="${TLS_DOMAIN:-petrovich.ru}"
PROXY_PORT="${PROXY_PORT:-443}"
MODE="${MODE:-tls}"                    # tls | secure | classic
PROXY_PROTO="${PROXY_PROTO:-true}"     # true = behind HAProxy
INTERVAL="${INTERVAL:-15}"

# ── رنگ ──────────────────────────────────────────────────────
R='\033[0;31m'; G='\033[0;32m'; C='\033[0;36m'; Y='\033[1;33m'; NC='\033[0m'
ok()   { echo -e "${G}  ✅ $*${NC}"; }
info() { echo -e "${C}  ➜  $*${NC}"; }
step() { echo -e "\n${C}══ $* ${NC}"; }
die()  { echo -e "${R}  ❌ $*${NC}"; exit 1; }

# ── pre-flight ───────────────────────────────────────────────
[[ $EUID -eq 0 ]] || die "Run as root: sudo bash install-core.sh"
command -v systemctl &>/dev/null || die "systemd required"

if [[ -z "$SECRET" ]]; then
  SECRET=$(head -c 16 /dev/urandom | xxd -p -c 32 2>/dev/null \
        || cat /dev/urandom | tr -dc 'a-f0-9' | head -c 32)
fi
[[ ${#SECRET} -eq 32 ]] || die "SECRET must be 32 hex chars (got ${#SECRET})"

echo ""
echo -e "${C}════════════════════════════════════════════${NC}"
echo -e "${C}  MTProto Core Node Setup (telemt)          ${NC}"
echo -e "${C}════════════════════════════════════════════${NC}"
echo -e "  Mode      : ${Y}${MODE}${NC}"
echo -e "  Port      : ${Y}${PROXY_PORT}${NC}"
echo -e "  TLS Domain: ${Y}${TLS_DOMAIN}${NC}"
echo -e "  Secret    : ${Y}${SECRET}${NC}"
[[ -n "$NODE_TOKEN" ]] && echo -e "  Token     : ${Y}${NODE_TOKEN:0:16}...${NC}"
echo ""

# ── dependencies ─────────────────────────────────────────────
step "Installing dependencies"
apt-get update -qq
apt-get install -y curl wget ca-certificates git xxd 2>/dev/null
ok "Dependencies ready"

# ── Rust ─────────────────────────────────────────────────────
step "Checking Rust"
if ! command -v cargo &>/dev/null; then
  info "Installing Rust..."
  curl -fsSL https://sh.rustup.rs | sh -s -- -y --profile minimal --no-modify-path
  source "$HOME/.cargo/env"
  echo 'source "$HOME/.cargo/env"' >> /etc/profile.d/rust.sh
else
  source "$HOME/.cargo/env" 2>/dev/null || true
  ok "Rust $(rustc --version 2>/dev/null | awk '{print $2}')"
fi

# ── telemt ───────────────────────────────────────────────────
step "Building telemt"
info "Cloning repository..."
cd /tmp && rm -rf telemt
git clone --depth=1 https://github.com/telemt/telemt.git
cd telemt
info "Compiling (this takes ~2-5 min first time)..."
cargo build --release 2>&1 | tail -5
install -m 755 target/release/telemt /usr/local/bin/telemt
ok "telemt installed: $(/usr/local/bin/telemt --version 2>/dev/null | head -1 || echo 'ok')"

# ── config directories ───────────────────────────────────────
step "Setting up config"
mkdir -p /etc/telemt /var/lib/telemt/tlsfront

# ── mode flags ───────────────────────────────────────────────
case "$MODE" in
  classic) MODE_LINES="classic = true\nsecure  = false\ntls     = false" ;;
  secure)  MODE_LINES="classic = false\nsecure  = true\ntls     = false" ;;
  tls|*)   MODE_LINES="classic = false\nsecure  = false\ntls     = true" ;;
esac

PROXY_PROTO_LINE=""
[[ "$PROXY_PROTO" == "true" ]] && PROXY_PROTO_LINE="proxy_protocol = true"

MY_IP=$(ip route get 8.8.8.8 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") print $(i+1); exit}' \
        || curl -s --max-time 5 ifconfig.me || hostname -I | awk '{print $1}')

# ── write config.toml ────────────────────────────────────────
cat > /etc/telemt/config.toml << TOML
# telemt config — generated $(date '+%Y-%m-%d %H:%M:%S')
# https://github.com/telemt/telemt

[general]
use_middle_proxy = false
log_level        = "normal"

[general.modes]
$(printf "$MODE_LINES")

[general.links]
show        = "*"
public_host = "${MY_IP}"
public_port = ${PROXY_PORT}

[server]
port = ${PROXY_PORT}
${PROXY_PROTO_LINE}

[server.api]
enabled                 = true
listen                  = "0.0.0.0:9091"
whitelist               = ["127.0.0.0/8"]
minimal_runtime_enabled = false

[[server.listeners]]
ip = "0.0.0.0"

[censorship]
tls_domain    = "${TLS_DOMAIN}"
mask          = true
tls_emulation = true
tls_front_dir = "/var/lib/telemt/tlsfront"

[access.users]
proxy = "${SECRET}"
TOML

ok "config.toml written"

# ── systemd service ──────────────────────────────────────────
cat > /etc/systemd/system/telemt.service << UNIT
[Unit]
Description=Telemt MTProxy
After=network-online.target
Wants=network-online.target
Documentation=https://github.com/telemt/telemt

[Service]
Type=simple
ExecStart=/usr/local/bin/telemt /etc/telemt/config.toml
Restart=always
RestartSec=5
LimitNOFILE=1048576
WorkingDirectory=/var/lib/telemt

[Install]
WantedBy=multi-user.target
UNIT

systemctl daemon-reload
systemctl enable telemt
systemctl restart telemt
sleep 2
systemctl is-active --quiet telemt && ok "telemt running" || {
  die "telemt failed — check: journalctl -u telemt -n 30"
}

# ── agent install ─────────────────────────────────────────────
if [[ -n "$PANEL_URL" && -n "$NODE_TOKEN" ]]; then
  step "Installing Panel Agent"
  info "Downloading agent..."
  
  AGENT_BIN="/usr/local/bin/mtproto-agent"
  
  # دانلود agent از پنل یا از همین دایرکتوری
  if curl -fsSL --max-time 15 "${PANEL_URL}/scripts/agent.sh" -o "$AGENT_BIN" 2>/dev/null; then
    ok "Agent downloaded from panel"
  elif [[ -f "$(dirname "$0")/agent.sh" ]]; then
    cp "$(dirname "$0")/agent.sh" "$AGENT_BIN"
    ok "Agent copied from local"
  else
    # inline fallback agent
    cat > "$AGENT_BIN" << 'AGENT'
#!/usr/bin/env bash
PANEL_URL="${PANEL_URL:-}"; NODE_TOKEN="${NODE_TOKEN:-}"; INTERVAL="${INTERVAL:-15}"
get_iface(){ ip route 2>/dev/null | awk '/default/{print $5; exit}' || ls /sys/class/net | grep -v lo | head -1; }
get_cpu(){ local f1 f2 u1 t1 u2 t2; f1=$(grep '^cpu ' /proc/stat); sleep 1; f2=$(grep '^cpu ' /proc/stat)
  u1=$(echo "$f1"|awk '{print $2+$4}'); t1=$(echo "$f1"|awk '{print $2+$3+$4+$5}')
  u2=$(echo "$f2"|awk '{print $2+$4}'); t2=$(echo "$f2"|awk '{print $2+$3+$4+$5}')
  echo $(( (u2-u1)*100/(t2-t1+1) )); }
get_ram(){ awk '/MemTotal/{t=$2}/MemAvailable/{a=$2}END{printf "%d",(t-a)*100/t}' /proc/meminfo; }
get_connections(){ ss -t state established 2>/dev/null | tail -n +2 | wc -l || echo 0; }
get_rx(){ local i; i=$(get_iface); awk -v i="$i" '$1==i":"{print $2}' /proc/net/dev 2>/dev/null || echo 0; }
get_tx(){ local i; i=$(get_iface); awk -v i="$i" '$1==i":"{print $10}' /proc/net/dev 2>/dev/null || echo 0; }
send_beat(){
  local cpu ram conns rx tx ip body code
  cpu=$(get_cpu); ram=$(get_ram); conns=$(get_connections); rx=$(get_rx); tx=$(get_tx)
  ip=$(ip route get 8.8.8.8 2>/dev/null | awk '{for(i=1;i<=NF;i++) if($i=="src") print $(i+1); exit}' || hostname -I | awk '{print $1}')
  body=$(printf '{"ip":"%s","cpu":%d,"ram":%d,"connections":%d,"rx_bytes":%d,"tx_bytes":%d}' "$ip" "$cpu" "$ram" "$conns" "$rx" "$tx")
  code=$(curl -s -o /dev/null -w "%{http_code}" --max-time 10 -X POST "${PANEL_URL}/api/heartbeat" \
    -H "Content-Type: application/json" -H "X-Node-Token: ${NODE_TOKEN}" -d "$body" 2>/dev/null || echo "000")
  echo "$(date '+%H:%M:%S') ${code} cpu=${cpu}% ram=${ram}% conns=${conns}"
}
while true; do send_beat | tee -a /var/log/mtproto-agent.log; sleep "${INTERVAL}"; done
AGENT
    ok "Agent (inline) written"
  fi

  chmod +x "$AGENT_BIN"

  cat > /etc/systemd/system/mtproto-agent.service << UNIT
[Unit]
Description=MTProto Panel Node Agent
After=network-online.target telemt.service

[Service]
Type=simple
ExecStart=${AGENT_BIN} --run
Environment="PANEL_URL=${PANEL_URL}"
Environment="NODE_TOKEN=${NODE_TOKEN}"
Environment="INTERVAL=${INTERVAL}"
Restart=always
RestartSec=15
StandardOutput=append:/var/log/mtproto-agent.log
StandardError=append:/var/log/mtproto-agent.log

[Install]
WantedBy=multi-user.target
UNIT

  systemctl daemon-reload
  systemctl enable mtproto-agent
  systemctl restart mtproto-agent
  sleep 2
  systemctl is-active --quiet mtproto-agent && ok "Agent running" || warn "Check: journalctl -u mtproto-agent -n 10"
else
  echo ""
  warn "PANEL_URL or NODE_TOKEN not set — agent not installed"
  warn "Install later with:"
  warn "  PANEL_URL=http://PANEL:8080 NODE_TOKEN=<token> bash /path/to/agent.sh --install"
fi

# ── connect link ─────────────────────────────────────────────
step "Connection Info"
case "$MODE" in
  secure)
    LINK="tg://proxy?server=${MY_IP}&port=${PROXY_PORT}&secret=dd${SECRET}"
    ;;
  tls)
    HEX_DOMAIN=$(printf '%s' "$TLS_DOMAIN" | xxd -p | tr -d '\n' 2>/dev/null \
              || printf '%s' "$TLS_DOMAIN" | od -A n -t x1 | tr -d ' \n')
    LINK="tg://proxy?server=${MY_IP}&port=${PROXY_PORT}&secret=ee${SECRET}${HEX_DOMAIN}"
    ;;
  *)
    LINK="tg://proxy?server=${MY_IP}&port=${PROXY_PORT}&secret=${SECRET}"
    ;;
esac

echo ""
echo -e "${C}════════════════════════════════════════════${NC}"
echo -e "${G}  ✅ Core Node Ready!${NC}"
echo -e "${C}────────────────────────────────────────────${NC}"
echo -e "  Node IP  : ${Y}${MY_IP}${NC}"
echo -e "  Port     : ${Y}${PROXY_PORT}${NC}"
echo -e "  Secret   : ${Y}${SECRET}${NC}"
echo -e "  Mode     : ${Y}${MODE}${NC}"
echo -e "${C}────────────────────────────────────────────${NC}"
echo -e "  Connect  : ${G}${LINK}${NC}"
echo -e "${C}────────────────────────────────────────────${NC}"
echo -e "  Status   : systemctl status telemt"
echo -e "  Logs     : journalctl -u telemt -f"
echo -e "${C}════════════════════════════════════════════${NC}"
echo ""

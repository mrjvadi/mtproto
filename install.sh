#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────────────
#  MTProto Control Plane — نصب یک‌خطی
#  اجرا: bash <(curl -s https://yourserver.com/install.sh)
# ─────────────────────────────────────────────────────────────────────────
set -euo pipefail

RED='\033[0;31m'; GREEN='\033[0;32m'; CYAN='\033[0;36m'; NC='\033[0m'
ok(){ echo -e "${GREEN}✅ $*${NC}"; }
info(){ echo -e "${CYAN}ℹ  $*${NC}"; }
err(){ echo -e "${RED}❌ $*${NC}"; exit 1; }

# ── بررسی root ───────────────────────────────────────────────
[[ $EUID -eq 0 ]] || err "Please run as root: sudo bash install.sh"

PANEL_DIR="${PANEL_DIR:-/opt/mtproto-panel}"
TOKEN="${MASTER_TOKEN:-$(openssl rand -base64 32)}"
PORT="${PANEL_PORT:-8080}"

info "Installing MTProto Control Plane to ${PANEL_DIR}"

# ── Go ────────────────────────────────────────────────────────
if ! command -v go &>/dev/null; then
  info "Installing Go…"
  apt-get update -qq && apt-get install -y golang-go 2>/dev/null \
  || { curl -fsSL https://golang.org/dl/go1.21.6.linux-amd64.tar.gz | tar -C /usr/local -xz
       export PATH=$PATH:/usr/local/go/bin; echo 'export PATH=$PATH:/usr/local/go/bin' >> /etc/profile; }
fi
ok "Go $(go version | awk '{print $3}')"

# ── کپی فایل‌ها ──────────────────────────────────────────────
mkdir -p "${PANEL_DIR}"/{templates,static}
cp main.go go.mod "${PANEL_DIR}/"
cp templates/index.html "${PANEL_DIR}/templates/"

# ── Build ─────────────────────────────────────────────────────
cd "${PANEL_DIR}"
go build -ldflags="-s -w" -o panel . && ok "Binary built"

# ── systemd ──────────────────────────────────────────────────
cat > /etc/systemd/system/mtproto-panel.service <<EOF
[Unit]
Description=MTProto Control Plane Panel
After=network.target

[Service]
Type=simple
WorkingDirectory=${PANEL_DIR}
ExecStart=${PANEL_DIR}/panel
Environment="MASTER_TOKEN=${TOKEN}"
Environment="LISTEN_ADDR=:${PORT}"
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now mtproto-panel
ok "Service started on port ${PORT}"

# ── خلاصه ────────────────────────────────────────────────────
echo ""
echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${GREEN}  MTProto Control Plane installed!${NC}"
echo -e "  Panel URL : ${CYAN}http://$(curl -s ifconfig.me):${PORT}${NC}"
echo -e "  Token     : ${CYAN}${TOKEN}${NC}"
echo -e ""
echo -e "  برای نصب agent روی هر نود:"
echo -e "  ${CYAN}PANEL_URL=http://$(curl -s ifconfig.me):${PORT} TOKEN=${TOKEN} bash agent.sh --install${NC}"
echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"

# ذخیره token
echo "MASTER_TOKEN=${TOKEN}" > "${PANEL_DIR}/.env"
echo "PANEL_PORT=${PORT}" >> "${PANEL_DIR}/.env"
chmod 600 "${PANEL_DIR}/.env"
ok "Token saved to ${PANEL_DIR}/.env"

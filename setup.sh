#!/bin/bash

# ====================================================================
# Ultimate MTProto Infrastructure Agent (Auto-Sync & Auto-Register)
# ====================================================================

# ⚠️ اینجا آی‌پی سرور مرکزی خود را وارد کنید ⚠️
CENTRAL_PANEL_IP="YOUR_CENTRAL_SERVER_IP"
MASTER_TOKEN="SUPER_SECRET_TOKEN_1234"

echo "==================================================="
echo "🚀 Universal Node Installer 🚀"
echo "  1) Load Balancer (HAProxy) - Entry Point"
echo "  2) Core Server (MTProxy Node) - Processing Node"
echo "==================================================="
read -p "Select Role [1 or 2]: " SERVER_ROLE

if [ "$SERVER_ROLE" == "1" ]; then
    ROLE_NAME="Load Balancer (LB)"
elif [ "$SERVER_ROLE" == "2" ]; then
    ROLE_NAME="Core Server (Node)"
else
    exit 1
fi

echo "🟢 Setup: $ROLE_NAME"

# 1. Kernel Tuning & Limits
apt-get update -y && apt-get install -y curl bc procps wget nano

cat <<EOF > /etc/sysctl.d/99-tuning.conf
fs.file-max = 3000000
net.ipv4.ip_local_port_range = 1024 65535
net.ipv4.tcp_tw_reuse = 1
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 100000
net.ipv4.tcp_rmem = 4096 87380 16777216
net.ipv4.tcp_wmem = 4096 65536 16777216
net.core.default_qdisc = fq
net.ipv4.tcp_congestion_control = bbr
EOF
sysctl -p /etc/sysctl.d/99-tuning.conf

cat <<EOF > /etc/security/limits.d/limits.conf
* soft nofile 2000000
* hard nofile 2000000
root soft nofile 2000000
root hard nofile 2000000
EOF

# 2. Role Specific Installation
if [ "$SERVER_ROLE" == "1" ]; then
    apt-get install -y haproxy
    echo "haproxy soft nofile 2000000" >> /etc/security/limits.d/limits.conf
    echo "haproxy hard nofile 2000000" >> /etc/security/limits.d/limits.conf
    CPU_CORES=$(nproc)

cat <<EOF > /etc/haproxy/haproxy.cfg
global
    maxconn 1000000
    nbthread ${CPU_CORES}
    user haproxy
    group haproxy

defaults
    mode tcp
    timeout connect 5s
    timeout client  300s
    timeout server  300s
    option tcpka

frontend mtproto_front
    bind *:443
    maxconn 500000
    default_backend mtproto_cores

# Core servers will be injected here automatically by the Daemon
backend mtproto_cores
    balance leastconn
EOF
    systemctl restart haproxy
elif [ "$SERVER_ROLE" == "2" ]; then
    wget -qO mtproxymax.sh https://raw.githubusercontent.com/SamNet-dev/MTProxyMax/main/mtproxy.sh
    chmod +x mtproxymax.sh
fi

# 3. Smart Daemon Setup (Reporter & Auto-Configurator)
cat <<EOF > /usr/local/bin/agent-daemon.sh
#!/bin/bash
ROLE_NAME="${ROLE_NAME}"
PANEL_API="http://${CENTRAL_PANEL_IP}:8080"
AUTH_TOKEN="${MASTER_TOKEN}"
HAPROXY_CFG="/etc/haproxy/haproxy.cfg"
HASH_FILE="/tmp/haproxy_cores.md5"
IFACE=\$(ip route | grep default | awk '{print \$5}' | head -1)

get_ip() { curl -4 -s icanhazip.com || curl -4 -s api4.ipify.org ; }
get_rx() { cat /proc/net/dev | grep "\$IFACE" | awk '{print \$2}' ; }
get_tx() { cat /proc/net/dev | grep "\$IFACE" | awk '{print \$10}' ; }

CURRENT_IP=\$(get_ip)
LAST_RX=\$(get_rx)
LAST_TX=\$(get_tx)
START_RX=\$LAST_RX
START_TX=\$LAST_TX

touch \$HASH_FILE

while true; do
    CUR_RX=\$(get_rx)
    CUR_TX=\$(get_tx)
    
    MIN_RX=\$((CUR_RX - LAST_RX))
    MIN_TX=\$((CUR_TX - LAST_TX))
    [ \$MIN_RX -lt 0 ] && MIN_RX=0
    [ \$MIN_TX -lt 0 ] && MIN_TX=0
    
    TOT_RX=\$((CUR_RX - START_RX))
    TOT_TX=\$((CUR_TX - START_TX))
    
    RAM_T=\$(free -m | awk '/Mem:/ {print \$2}')
    RAM_U=\$(free -m | awk '/Mem:/ {print \$3}')
    RAM_P=\$(echo "scale=1; \$RAM_U * 100 / \$RAM_T" | bc 2>/dev/null || echo "0")
    CPU_I=\$(top -bn1 | grep "Cpu(s)" | sed "s/.*, *\([0-9.]*\)%* id.*/\1/" | awk '{print \$1}')
    CPU_P=\$(echo "scale=1; 100 - \$CPU_I" | bc 2>/dev/null || echo "0")

    # 1. Report Live Stats
    PAYLOAD="{\"ip\":\"\$CURRENT_IP\",\"role\":\"\$ROLE_NAME\",\"cpu\":\$CPU_P,\"ram\":\$RAM_P,\"live_rx\":\$MIN_RX,\"live_tx\":\$MIN_TX,\"total_rx\":\$TOT_RX,\"total_tx\":\$TOT_TX}"
    curl -s -X POST -H "Authorization: \$AUTH_TOKEN" -H "Content-Type: application/json" -d "\$PAYLOAD" "\$PANEL_API/api/report" > /dev/null &

    # 2. Auto-Update HAProxy Config (If Role is Load Balancer)
    if [[ "\$ROLE_NAME" == *"Load Balancer"* ]]; then
        NEW_BACKENDS=\$(curl -s -f -H "Authorization: \$AUTH_TOKEN" "\$PANEL_API/api/config/haproxy")
        if [ -n "\$NEW_BACKENDS" ]; then
            NEW_HASH=\$(echo "\$NEW_BACKENDS" | md5sum | awk '{print \$1}')
            OLD_HASH=\$(cat \$HASH_FILE)
            if [ "\$NEW_HASH" != "\$OLD_HASH" ]; then
                sed -i '/^backend mtproto_cores/q' \$HAPROXY_CFG
                echo "    balance leastconn" >> \$HAPROXY_CFG
                echo "\$NEW_BACKENDS" >> \$HAPROXY_CFG
                if haproxy -c -f \$HAPROXY_CFG >/dev/null 2>&1; then
                    systemctl reload haproxy
                    echo "\$NEW_HASH" > \$HASH_FILE
                fi
            fi
        fi
    fi

    LAST_RX=\$CUR_RX
    LAST_TX=\$CUR_TX
    sleep 15
done
EOF

chmod +x /usr/local/bin/agent-daemon.sh

cat << 'EOF' > /etc/systemd/system/agent-daemon.service
[Unit]
Description=Smart Infrastructure Agent
After=network.target

[Service]
ExecStart=/usr/local/bin/agent-daemon.sh
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable agent-daemon
systemctl restart agent-daemon

echo "✅ Node Setup Complete!"
if [ "$SERVER_ROLE" == "2" ]; then echo "👉 Run ./mtproxymax.sh to complete MTProto setup."; fi

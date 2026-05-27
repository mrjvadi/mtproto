# MTProto Control Plane Panel

پنل مدیریت زیرساخت MTProto Proxy با رابط تاریک حرفه‌ای.

## ساختار پروژه

```
mtproto-panel/
├── main.go              ← سرور Go (REST API + وب‌سرور)
├── go.mod
├── templates/
│   └── index.html       ← رابط کاربری پنل
├── agent.sh             ← agent نصب‌شده روی هر نود
├── install.sh           ← نصب یک‌خطی پنل
├── Dockerfile
└── docker-compose.yml
```

## نصب سریع (روی سرور مرکزی)

```bash
git clone <repo> mtproto-panel
cd mtproto-panel
sudo bash install.sh
```

یا با Docker:

```bash
MASTER_TOKEN=your-secret docker-compose up -d
```

## نصب Agent روی هر نود

```bash
PANEL_URL=http://PANEL_IP:8080 \
TOKEN=your-secret \
bash agent.sh --install
```

Agent هر ۱۵ ثانیه یک‌بار این اطلاعات را ارسال می‌کند:
- CPU / RAM
- تعداد اتصالات فعال
- بایت‌های دریافتی / ارسالی

## API Endpoints

| Method | Path | توضیح |
|--------|------|-------|
| GET | `/api/nodes` | لیست همه نودها |
| POST | `/api/nodes` | افزودن نود |
| DELETE | `/api/nodes/{id}` | حذف نود |
| POST | `/api/heartbeat` | ارسال آمار از نود |
| GET | `/api/stats` | آمار کلی |
| GET | `/api/traffic` | تاریخچه ترافیک |
| GET | `/api/haproxy/config` | دریافت کانفیگ HAProxy |
| PUT | `/api/haproxy/config` | ذخیره تنظیمات HAProxy |

همه endpoint‌ها به هدر `X-Panel-Token` نیاز دارند.

## متغیرهای محیطی

| متغیر | پیش‌فرض | توضیح |
|-------|---------|-------|
| `MASTER_TOKEN` | `change-this-...` | توکن احراز هویت |
| `LISTEN_ADDR` | `:8080` | آدرس و پورت سرور |

## ویژگی‌های پنل

- **Overview**: Gauge سلامت شبکه، نقشه توزیع نودها، چارت‌های RX/TX/Connections، توزیع بار
- **Nodes**: مدیریت Load Balancer‌ها و Core Node‌ها با حذف/اضافه
- **HAProxy**: تولید خودکار `haproxy.cfg` بر اساس نودهای آنلاین

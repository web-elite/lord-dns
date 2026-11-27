# Lord DNS

پنل مدیریت سبک Lord DNS؛ نوشته‌شده با Go، HTML templates و bbolt. بدون Laravel، MySQL، Redis، Docker یا Node.js.

## نصب یک‌خطی روی Ubuntu 24.04

این دستور را روی سرور ایران اجرا کنید؛ نصب‌کننده تنظیمات ادمین را می‌پرسد، کلیدهای امضا و Node Token را می‌سازد، باینری را نصب می‌کند و سرویس systemd را فعال و اجرا می‌کند:

```bash
curl -fsSL https://raw.githubusercontent.com/web-elite/lord-dns/main/install.sh | sudo bash
```

بعد از نصب پنل روی `127.0.0.1:8787` گوش می‌دهد. برای دسترسی عمومی، یک Reverse Proxy مثل Nginx یا Caddy با HTTPS روی دامنه خود تنظیم کنید. مقدار `LORD_COOKIE_SECURE=true` برای HTTPS است.

نصب‌کننده در پایان `LORD_DNS_NODE_TOKEN` و `LORD_DNS_PUBLIC_KEY` را نمایش می‌دهد؛ این دو مقدار را برای نصب Core ایران نگه دارید. کلید خصوصی فقط در `/etc/lord-dns/panel.env` باقی می‌ماند.

## مدیریت سرویس

```bash
sudo systemctl status lord-dns-panel
sudo journalctl -u lord-dns-panel -f
sudo systemctl restart lord-dns-panel
```

سرویس با `Restart=always` اجرا می‌شود و پس از reboot به‌صورت خودکار بالا می‌آید.

## نصب دستی / توسعه

```bash
go test ./...
go run ./cmd/keygen
go run ./cmd/panel
```

پنل از bbolt در یک فایل محلی استفاده می‌کند. API پیکربندی با Bearer token محافظت شده و Snapshot را با Ed25519 امضا می‌کند.

## Core

مخزن موتور DNS و Relay: https://github.com/web-elite/lord-dns-core

License: MIT

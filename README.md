# Lord DNS

پنل مدیریت سبک Lord DNS؛ Go + SQLite + HTML templates. بدون Laravel، Node.js، Redis یا MySQL.

> وضعیت: اسکلت اجرایی اولیه. برای نصب و معماری به `docs/` مراجعه کنید.

## Quick start

```bash
go run ./cmd/panel
```

برای اجرا به متغیرهای محیطی نمونه در `.env.example` نیاز دارید. در Production از systemd و HTTPS reverse proxy استفاده کنید.

## Repositories

- Core DNS engine: https://github.com/web-elite/lord-dns-core
- Control panel: https://github.com/web-elite/lord-dns

## License

MIT

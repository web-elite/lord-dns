# Lord DNS

پنل مدیریت ساده و کم‌مصرف برای پروژه Lord DNS؛ Go، HTML templates و bbolt. بدون Laravel، Filament، MySQL، Redis، Docker یا Node.js.

## امکانات نسخه اولیه

- ورود ادمین با رمز عبور bcrypt و نشست امن
- مدیریت بازی‌ها و دامنه‌ها
- تعریف Rule عمومی و Rule اختصاصی برای IP ثبت‌شده
- ثبت خودکار IP فعلی کاربران در مسیر `/register-ip` و امکان وارد کردن IP دستی
- فعال/غیرفعال‌سازی و حذف Ruleها
- API امن `GET /api/v1/config` با Bearer token و امضای Ed25519 برای DNS Core
- ذخیره‌سازی در یک فایل bbolt؛ بدون دیتابیس جداگانه

## توسعه محلی

```bash
go run ./cmd/keygen
export LORD_ADMIN_PASSWORD='use-a-strong-password-here'
export LORD_NODE_TOKEN="$(openssl rand -hex 32)"
export LORD_SIGNING_PRIVATE_KEY='paste-private-key-from-keygen'
export LORD_DB_PATH='./data/lord-dns.db'
export LORD_COOKIE_SECURE=false
go run ./cmd/panel
```

پنل روی `http://127.0.0.1:8787` اجرا می‌شود. برای ثبت IP فعلی، صفحه `/register-ip` را باز کنید.

## نصب روی سرور ایران

راهنما: [`docs/INSTALL-IRAN.md`](docs/INSTALL-IRAN.md)

```bash
sudo apt-get update && sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns.git
cd lord-dns
sudo bash deploy/install.sh
```

## DNS Core

مخزن موتور DNS و Relay: https://github.com/web-elite/lord-dns-core

> این نسخه حساب وب مستقل برای هر مشتری، پرداخت و اپلیکیشن ویندوز ندارد. Ruleهای registered بر اساس IP عمومی مبدأ اعمال می‌شوند؛ CGNAT ممکن است چند کاربر را پشت یک IP قرار دهد.

## License

MIT

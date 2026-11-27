# Lord DNS

پنل مدیریت ساده و کم‌مصرف برای پروژه Lord DNS. ساخته‌شده با Go، HTML templates و bbolt؛ بدون Laravel، Filament، MySQL، Redis، Docker یا Node.js.

## اجزای پروژه

- Go `net/http` و `html/template` برای پنل
- bbolt برای ذخیره‌سازی در یک فایل محلی
- bcrypt برای رمز عبور ادمین
- Ed25519 برای امضای تنظیمات DNS
- API امن `GET /api/v1/config` برای DNS Core
- پشتیبانی از بازی‌ها، دامنه‌ها، Ruleهای عمومی و Ruleهای مختص IP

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

پنل روی `http://127.0.0.1:8787` اجرا می‌شود.

## نصب روی سرور ایران

راهنمای کامل: [`docs/INSTALL-IRAN.md`](docs/INSTALL-IRAN.md)

```bash
sudo apt-get update && sudo apt-get install -y git
 git clone https://github.com/web-elite/lord-dns.git
cd lord-dns
sudo bash deploy/install.sh
```

## مخزن موتور DNS

https://github.com/web-elite/lord-dns-core

> این مخزن در فاز اولیه پنل ادمین را ارائه می‌کند. ایجاد حساب کاربری مشتری، پرداخت و اپلیکیشن ویندوز در محدوده نسخه اول نیست.

## License

MIT

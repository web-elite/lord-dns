# معماری پنل

- Go stdlib net/http و html/template؛ بدون Frontend framework یا Node.js.
- bbolt: دیتابیس key/value توکار در یک فایل؛ بدون سرویس دیتابیس جداگانه.
- bcrypt برای هش رمز عبور ادمین.
- Ed25519 برای امضای Snapshot تنظیمات DNS.
- صفحات HTML و CSS ساده، بدون JavaScript dependency.

## Bucketها

admins، sessions، games، rules و meta. هیچ ORM یا SQL daemon اجرا نمی‌شود.

## API Core

GET /api/v1/config

- Authorization: Bearer <node-token>
- خروجی: JSON از Version، GeneratedAt و Rules.
- امضا در Header با نام X-Lord-Signature و Base64 استاندارد.
- امضا روی بایت‌های دقیق بدنه JSON انجام می‌شود.

## محدودیت فاز اول

یک حساب ادمین ایجاد می‌شود؛ کاربران نهایی در این نسخه حساب وب ندارند. Ruleهای registered بر اساس IP عمومی مبدأ اعمال می‌شوند. ثبت‌نام و مدیریت حساب‌های مشتری بعداً قابل اضافه شدن است بدون اضافه کردن framework.

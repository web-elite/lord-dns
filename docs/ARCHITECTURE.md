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

## ثبت IP و حالت Hybrid

بازدیدکننده می‌تواند از مسیر عمومی `/register-ip` IP مبدأ اتصالش را ثبت کند. این IPها در Bucket جداگانه bbolt ذخیره می‌شوند و ادمین می‌تواند آن‌ها را در Ruleهای registered انتخاب کند. IP دستی نیز همچنان قابل وارد کردن است. برای تشخیص IP پشت Reverse Proxy فقط Header `X-Real-IP` از اتصال loopback پذیرفته می‌شود؛ به همین دلیل پنل باید روی `127.0.0.1` باقی بماند و Proxy مقدار Header را خودش بازنویسی کند.

## محدودیت فاز اول

یک حساب ادمین ایجاد می‌شود؛ کاربران نهایی در این نسخه حساب وب ندارند. Ruleهای registered بر اساس IP عمومی مبدأ اعمال می‌شوند. ثبت‌نام و مدیریت حساب‌های مشتری بعداً قابل اضافه شدن است بدون اضافه کردن framework.

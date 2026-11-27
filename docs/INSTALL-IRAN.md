# راه‌اندازی پنل روی سرور ایران (Ubuntu 24.04)

پنل روی 127.0.0.1:8787 گوش می‌کند؛ برای دسترسی عمومی آن را پشت Nginx یا Caddy با HTTPS قرار دهید. API تنظیمات DNS نیز از همین دامنه قابل دسترس است.

## 1. نصب

```bash
sudo apt-get update
sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns.git
cd lord-dns
sudo bash deploy/install.sh
```

Installer کامپایلر Go را موقتاً دانلود می‌کند، باینری مستقل می‌سازد و toolchain و cache را پاک می‌کند. کتابخانه‌ها در باینری لینک می‌شوند.

## 2. ساخت کلید امضا

روی کامپیوتر توسعه با Go اجرا کنید:

```bash
go run ./cmd/keygen
```

مقدار LORD_SIGNING_PRIVATE_KEY را فقط در فایل env پنل روی سرور ایران قرار دهید. مقدار LORD_DNS_PUBLIC_KEY خروجی را در سرور Core ایران قرار دهید. کلید خصوصی را در Git یا سرور خارج قرار ندهید.

یک توکن تصادفی بسازید:

```bash
openssl rand -hex 32
```

همین مقدار را در LORD_NODE_TOKEN پنل و LORD_DNS_NODE_TOKEN در Core وارد کنید.

## 3. تنظیم و اجرای پنل

```bash
sudo nano /etc/lord-dns/panel.env
sudo systemctl start lord-dns-panel
sudo systemctl status lord-dns-panel --no-pager
```

در اولین اجرا LORD_ADMIN_PASSWORD باید رمز حداقل 12 کاراکتری باشد. پس از ساخت ادمین، تغییر این متغیر رمز موجود را تغییر نمی‌دهد.

## 4. Reverse Proxy

Nginx را طوری تنظیم کنید که فقط localhost:8787 را upstream کند. HTTPS برای ورود و API الزامی است. از انتشار پورت 8787 به اینترنت خودداری کنید.

نمونه حداقلی Nginx (مسیر گواهی را با گواهی معتبر خودتان جایگزین کنید):

```nginx
server {
    listen 443 ssl;
    server_name panel.lorddns.ir;
    ssl_certificate /etc/letsencrypt/live/panel.lorddns.ir/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/panel.lorddns.ir/privkey.pem;
    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

قبل از reload با nginx -t بررسی کنید.

## 5. تست

```bash
curl -fsS http://127.0.0.1:8787/healthz
curl -i -H "Authorization: Bearer YOUR_NODE_TOKEN" https://panel.lorddns.ir/api/v1/config
```

پاسخ API باید JSON و Header به نام X-Lord-Signature داشته باشد.

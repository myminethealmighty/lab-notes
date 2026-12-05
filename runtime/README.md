# Local PHP server configs

`php/nginx.conf` and `php/php-fpm.conf` use `{{LAB_ROOT}}` placeholders.

Before starting nginx/php-fpm, substitute your checkout path:

```bash
LAB_ROOT="$PWD"  # from repo root
sed "s|{{LAB_ROOT}}|$LAB_ROOT|g" runtime/php/nginx.conf > /tmp/lab-nginx.conf
sed "s|{{LAB_ROOT}}|$LAB_ROOT|g" runtime/php/php-fpm.conf > /tmp/lab-php-fpm.conf
# adjust listen.owner to your local user if needed
```

These files are for optional fair local PHP runs (nginx + php-fpm). They are not required to explore the app code.

# RemoteVIX Cloud для Linux

Сервер хранит один зашифрованный каталог на аккаунт. Чтобы синхронизировать два компьютера, настройте один и тот же аккаунт сервера и один и тот же пароль шифрования на обоих клиентах. Пароль аккаунта нужен для входа, пароль шифрования используется клиентом для открытия каталога.

## Установка на Linux с systemd

Распакуйте архив на целевом сервере и перейдите в каталог с файлами. Выберите бинарник по выводу `uname -m`: `x86_64` означает `amd64`, `aarch64` означает `arm64`.

~~~bash
sha256sum -c SHA256SUMS
sudo install -m 0755 remotevix-cloud-linux-amd64 /usr/local/bin/remotevix-cloud
getent passwd remotevix-cloud >/dev/null || sudo useradd --system --user-group --no-create-home --home-dir /var/lib/remotevix-cloud --shell /usr/sbin/nologin remotevix-cloud
sudo install -m 0644 remotevix-cloud.service /etc/systemd/system/remotevix-cloud.service
sudo systemctl daemon-reload
sudo systemctl enable --now remotevix-cloud
curl -fsS -o /dev/null -w 'HTTP %{http_code}\n' http://127.0.0.1:8787/healthz
~~~

Для `arm64` замените имя бинарника в команде `install`. Проверка здоровья возвращает HTTP 204. Служба работает под отдельным системным пользователем и сохраняет базу в `/var/lib/remotevix-cloud/catalog.db`.

Создайте аккаунт. Команда спросит пароль, не показывая его в терминале:

~~~bash
sudo -u remotevix-cloud /usr/local/bin/remotevix-cloud -db /var/lib/remotevix-cloud/catalog.db -add-user mylogin
~~~

Для проверки службы используйте `sudo systemctl status remotevix-cloud` и `sudo journalctl -u remotevix-cloud -n 50 --no-pager`.

## HTTPS для подключения с других компьютеров

Служба по умолчанию слушает только `127.0.0.1:8787`. Укажите в существующем HTTPS reverse proxy отдельный домен, например `cloud.example.ru`, и передавайте запросы на `http://127.0.0.1:8787`. Для Nginx внутри HTTPS-блока:

~~~nginx
location / {
    client_max_body_size 32m;
    proxy_pass http://127.0.0.1:8787;
    proxy_set_header Host $host;
}
~~~

Проверка с компьютера, где будет работать RemoteVIX:

~~~bash
curl -fsS -o /dev/null -w 'HTTP %{http_code}\n' https://cloud.example.ru/healthz
~~~

В клиенте выберите «Облачное хранилище» → «Сервер RemoteVIX». Укажите базовый URL `https://cloud.example.ru`, логин созданного аккаунта, пароль аккаунта и отдельный пароль шифрования каталога. Используйте тот же URL и пароль шифрования на втором ПК. Настройте его с пустым локальным каталогом, чтобы он автоматически получил облачную версию.

Для резервной копии базы используйте SQLite Backup API (например, `sqlite3 ... ".backup ..."`) или копируйте файл при остановленной службе. Храните пароль шифрования отдельно. На Linux для сборки из исходников нужен Go, команда `CGO_ENABLED=0 go build -o remotevix-cloud ./cmd/remotevix-cloud`.

# RemoteVIX

RemoteVIX — менеджер SSH- и RDP-подключений для Windows. Папки, профили, значки и настройки хранятся локально. При подключении облака основной каталог синхронизируется между компьютерами. RemoteVIX Cloud — отдельный сервер для хранения зашифрованных каталогов.

## Windows

Скачайте `RemoteVIX-Setup.exe` из [релизов](https://github.com/dblack-adminix/RemoteVIX/releases/latest). Откройте «Справка» в приложении, чтобы посмотреть версию, запустить проверку обновлений или открыть руководство. Для обновления выберите «Обновить». Программа проверит SHA-256, запустит мастер установки и закроет текущие сеансы. Установка доступна для текущего пользователя Windows. При удалении приложения локальный каталог сохраняется. `RemoteVIX.exe` остаётся доступен для запуска без установки.

## RemoteVIX Cloud на Linux

Скачайте установщик из нужного релиза GitHub. Пример для актуального релиза:

~~~bash
curl -fLO https://github.com/dblack-adminix/RemoteVIX/releases/latest/download/install-remotevix-cloud.sh
sudo bash install-remotevix-cloud.sh
~~~

Для определённого релиза укажите его тег аргументом скрипта. После установки создайте аккаунт и настройте HTTPS по [руководству для Linux](deploy/linux/README.md).

## Сборка

Для Windows нужны Go, Node.js и Wails v2.11.0. На чистом клоне выполните `npm ci` и `npm run build` в папке `frontend`, затем `wails build` из корня репозитория. Для Windows-установщика установите NSIS и выполните `wails build -nsis`. Для Linux-сервера выполните `bash scripts/package-cloud.sh`. Выходные файлы сервера появятся в `release/`.

[Настройка облака в клиенте](CLOUD.md)


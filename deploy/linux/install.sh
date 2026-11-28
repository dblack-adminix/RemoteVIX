#!/usr/bin/env bash
set -euo pipefail

repo=dblack-adminix/RemoteVIX
version="${1:-latest}"
if [[ $# -gt 1 || ( "$version" != latest && ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ) ]]; then
    echo 'Использование: bash install.sh [vX.Y.Z]' >&2
    exit 2
fi
if [[ $EUID -ne 0 ]]; then
    echo 'Запустите установщик через sudo.' >&2
    exit 1
fi
case "$(uname -s)/$(uname -m)" in
    Linux/x86_64) arch=amd64 ;;
    Linux/aarch64|Linux/arm64) arch=arm64 ;;
    *) echo 'Поддерживаются Linux amd64 и arm64.' >&2; exit 1 ;;
esac
for command in curl sha256sum tar systemctl useradd; do
    command -v "$command" >/dev/null || { echo "Не найдена команда $command" >&2; exit 1; }
done
archive=RemoteVIX-Cloud-Linux.tar.gz
if [[ "$version" == latest ]]; then
    url="https://github.com/$repo/releases/latest/download"
else
    url="https://github.com/$repo/releases/download/$version"
fi
stage="$(mktemp -d)"
target=/usr/local/bin/remotevix-cloud
unit=/etc/systemd/system/remotevix-cloud.service
pending=
cleanup() {
    if [[ -n "$pending" ]]; then rm -f -- "$pending"; fi
    rm -r -- "$stage"
}
trap cleanup EXIT
cd "$stage"
for file in "$archive" "$archive.sha256"; do
    curl --proto '=https' --proto-redir '=https' --fail --location --silent --show-error --retry 3 \
        --output "$file" "$url/$file"
done
read -r expected _ < "$archive.sha256"
[[ "$expected" =~ ^[0-9a-fA-F]{64}$ ]]
printf '%s  %s\n' "$expected" "$archive" | sha256sum --check --strict
tar --extract --gzip --file "$archive" --no-same-owner --no-same-permissions \
    RemoteVIX-Cloud-Linux/remotevix-cloud.service "RemoteVIX-Cloud-Linux/remotevix-cloud-linux-$arch"

getent passwd remotevix-cloud >/dev/null ||
    useradd --system --user-group --no-create-home --home-dir /var/lib/remotevix-cloud --shell /usr/sbin/nologin remotevix-cloud

if [[ -e "$target" ]]; then cp -p -- "$target" "$stage/previous"; fi
pending="$(mktemp "$target.new.XXXXXX")"
install -m 0755 "RemoteVIX-Cloud-Linux/remotevix-cloud-linux-$arch" "$pending"
mv -f -- "$pending" "$target"
pending=
if [[ ! -e "$unit" ]]; then install -m 0644 RemoteVIX-Cloud-Linux/remotevix-cloud.service "$unit"; fi
systemctl daemon-reload
if ! systemctl restart remotevix-cloud || ! systemctl is-active --quiet remotevix-cloud; then
    if [[ -f "$stage/previous" ]]; then
        pending="$(mktemp "$target.restore.XXXXXX")"
        install -m 0755 "$stage/previous" "$pending"
        mv -f -- "$pending" "$target"
        pending=
        systemctl restart remotevix-cloud || true
    fi
    echo 'Не удалось запустить службу. Проверьте journalctl -u remotevix-cloud.' >&2
    exit 1
fi
systemctl enable remotevix-cloud
echo 'RemoteVIX Cloud установлен. Проверьте: curl -fsS http://127.0.0.1:8787/healthz'


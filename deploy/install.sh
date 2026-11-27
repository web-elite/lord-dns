#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run as root."; exit 1; }
. /etc/os-release
[[ "$ID" == ubuntu ]] || { echo "Ubuntu is required."; exit 1; }
GO_VERSION="${GO_VERSION:-1.27.4}"
ARCH=$(dpkg --print-architecture)
case "$ARCH" in amd64) GO_ARCH=amd64 ;; arm64) GO_ARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH"; exit 1 ;; esac
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar
if ! id -u lorddns >/dev/null 2>&1; then useradd --system --home /var/lib/lord-dns --shell /usr/sbin/nologin lorddns; fi
install -d -o lorddns -g lorddns -m 0750 /var/lib/lord-dns
install -d -o root -g lorddns -m 0750 /etc/lord-dns
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -o "$tmp/go.tgz"
tar -C "$tmp" -xzf "$tmp/go.tgz"
export GOROOT="$tmp/go" PATH="$tmp/go/bin:$PATH" GOMODCACHE="$tmp/modcache" GOCACHE="$tmp/buildcache" GOMAXPROCS=1 GOFLAGS=-p=1
go mod download
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lord-dns-panel ./cmd/panel
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lord-dns-keygen ./cmd/keygen
install -o root -g root -m 0755 bin/lord-dns-panel /usr/local/bin/lord-dns-panel
install -o root -g root -m 0755 bin/lord-dns-keygen /usr/local/bin/lord-dns-keygen
if [[ ! -f /etc/lord-dns/panel.env ]]; then
  echo "=== Lord DNS Panel setup ==="
  read -r -p "Admin username [admin]: " ADMIN_USER; ADMIN_USER=${ADMIN_USER:-admin}
  read -r -s -p "Admin password (min 12 chars): " ADMIN_PASS; echo
  [[ ${#ADMIN_PASS} -ge 12 ]] || { echo "Password must be at least 12 characters."; exit 1; }
  NODE_TOKEN=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
  KEY_OUTPUT=$(/usr/local/bin/lord-dns-keygen)
  PRIVATE_KEY=$(printf '%s\n' "$KEY_OUTPUT" | sed -n 's/^LORD_SIGNING_PRIVATE_KEY=//p')
  PUBLIC_KEY=$(printf '%s\n' "$KEY_OUTPUT" | sed -n 's/^LORD_DNS_PUBLIC_KEY=//p')
  umask 077
  cat > /etc/lord-dns/panel.env <<EOF
LORD_PANEL_LISTEN=127.0.0.1:8787
LORD_DB_PATH=/var/lib/lord-dns/panel.db
LORD_ADMIN_USER=$ADMIN_USER
LORD_ADMIN_PASSWORD=$ADMIN_PASS
LORD_NODE_TOKEN=$NODE_TOKEN
LORD_SIGNING_PRIVATE_KEY=$PRIVATE_KEY
LORD_COOKIE_SECURE=true
EOF
  chown root:lorddns /etc/lord-dns/panel.env; chmod 0640 /etc/lord-dns/panel.env
  unset ADMIN_PASS PRIVATE_KEY KEY_OUTPUT
  echo
  echo "SAVE THESE VALUES. They are needed by the Iran DNS Core installer:"
  echo "LORD_DNS_NODE_TOKEN=$NODE_TOKEN"
  echo "LORD_DNS_PUBLIC_KEY=$PUBLIC_KEY"
  echo "Panel URL example: https://panel.example.com"
else
  echo "Keeping existing /etc/lord-dns/panel.env"
fi
install -o root -g root -m 0644 deploy/panel.service /etc/systemd/system/lord-dns-panel.service
systemctl daemon-reload
systemctl enable --now lord-dns-panel
echo "Panel service is enabled and running."
systemctl --no-pager --full status lord-dns-panel || true

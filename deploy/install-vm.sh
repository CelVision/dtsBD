#!/usr/bin/env bash
set -euo pipefail

DOMAIN=""
BARE_HTTP=0
KEEP_DATA=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --domain)
      DOMAIN="${2:-}"
      if [[ -z "$DOMAIN" ]]; then
        echo "Error: --domain requires a domain name" >&2
        exit 1
      fi
      shift 2
      ;;
    --bare-http)
      BARE_HTTP=1
      shift
      ;;
    --keep-data)
      KEEP_DATA=1
      shift
      ;;
    -h|--help)
      cat <<'USAGE'
Usage: sudo bash install-vm.sh [options]
  --domain <host>   Install/configure Caddy with automatic HTTPS/WSS for <host>
  --bare-http       Serve directly on :80 without Caddy (for zero-domain IP testing)
  --keep-data       Preserve existing /opt/dts2d/data during upgrade
USAGE
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      exit 1
      ;;
  esac
done

if [[ "$EUID" -ne 0 ]]; then
  echo "Please run as root (e.g. sudo bash install-vm.sh ...)" >&2
  exit 1
fi

if [[ -n "$DOMAIN" && "$BARE_HTTP" -eq 1 ]]; then
  echo "Error: --domain and --bare-http are mutually exclusive" >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="/opt/dts2d"
ENV_FILE="${APP_DIR}/dts2d.env"

for required in "dts2d-server" "dts2d.service" "data" "web"; do
  if [[ ! -e "${SCRIPT_DIR}/${required}" ]]; then
    echo "Missing required release artifact: ${SCRIPT_DIR}/${required}" >&2
    exit 1
  fi
done

if ! id -u dts2d >/dev/null 2>&1; then
  useradd --system --home-dir "${APP_DIR}" --shell /usr/sbin/nologin dts2d
fi

mkdir -p "${APP_DIR}" "${APP_DIR}/backups"

# Stop service cleanly before replacing binary/assets so SQLite WAL flushes safely
if systemctl is-active --quiet dts2d 2>/dev/null; then
  systemctl stop dts2d
fi

install -m 0755 "${SCRIPT_DIR}/dts2d-server" "${APP_DIR}/dts2d-server"

rm -rf "${APP_DIR}/web.new"
cp -a "${SCRIPT_DIR}/web" "${APP_DIR}/web.new"
rm -rf "${APP_DIR}/web.old"
if [[ -d "${APP_DIR}/web" ]]; then
  mv "${APP_DIR}/web" "${APP_DIR}/web.old"
fi
mv "${APP_DIR}/web.new" "${APP_DIR}/web"
rm -rf "${APP_DIR}/web.old"

if [[ -d "${APP_DIR}/data" ]]; then
  TS="$(date +%Y%m%d-%H%M%S)"
  cp -a "${APP_DIR}/data" "${APP_DIR}/backups/data-${TS}"
  if [[ "$KEEP_DATA" -eq 0 ]]; then
    rm -rf "${APP_DIR}/data.new"
    cp -a "${SCRIPT_DIR}/data" "${APP_DIR}/data.new"
    rm -rf "${APP_DIR}/data"
    mv "${APP_DIR}/data.new" "${APP_DIR}/data"
  else
    echo "Keeping existing ${APP_DIR}/data (--keep-data)"
  fi
else
  cp -a "${SCRIPT_DIR}/data" "${APP_DIR}/data"
fi

if [[ ! -f "$ENV_FILE" ]]; then
  if command -v openssl >/dev/null 2>&1; then
    AUTH_SECRET="$(openssl rand -hex 32)"
  else
    AUTH_SECRET="$(od -An -tx1 -N32 /dev/urandom | tr -d ' \n')"
  fi

  LISTEN_ADDR="127.0.0.1:8080"
  WS_ORIGINS="same-origin"
  if [[ "$BARE_HTTP" -eq 1 ]]; then
    LISTEN_ADDR=":80"
    WS_ORIGINS=""
  fi

  cat >"$ENV_FILE" <<EOF
DTS2D_ADDR=${LISTEN_ADDR}
DTS2D_AUTH_SECRET=${AUTH_SECRET}
DTS2D_WS_COMPRESSION=context
DTS2D_WS_ORIGINS=${WS_ORIGINS}
DTS2D_WS_WRITE_TIMEOUT_MS=5000
EOF
  chmod 0640 "$ENV_FILE"
  echo "Initialized ${ENV_FILE} with generated DTS2D_AUTH_SECRET"
else
  echo "Preserving existing ${ENV_FILE}"
  if [[ "$BARE_HTTP" -eq 1 ]] && grep -q '^DTS2D_ADDR=127\.0\.0\.1:8080' "$ENV_FILE"; then
    sed -i 's/^DTS2D_ADDR=.*/DTS2D_ADDR=:80/' "$ENV_FILE"
    sed -i 's/^DTS2D_WS_ORIGINS=.*/DTS2D_WS_ORIGINS=/' "$ENV_FILE"
  elif [[ -n "$DOMAIN" ]] && grep -q '^DTS2D_ADDR=:80' "$ENV_FILE"; then
    sed -i 's/^DTS2D_ADDR=.*/DTS2D_ADDR=127.0.0.1:8080/' "$ENV_FILE"
    sed -i 's/^DTS2D_WS_ORIGINS=.*/DTS2D_WS_ORIGINS=same-origin/' "$ENV_FILE"
  fi
fi

chown -R dts2d:dts2d "${APP_DIR}"

install -m 0644 "${SCRIPT_DIR}/dts2d.service" /etc/systemd/system/dts2d.service
systemctl daemon-reload
systemctl enable dts2d
systemctl restart dts2d

if [[ -n "$DOMAIN" ]]; then
  if ! command -v caddy >/dev/null 2>&1; then
    echo "Installing Caddy for automatic HTTPS/WSS..."
    apt-get update -qq
    apt-get install -y -qq debian-keyring debian-archive-keyring apt-transport-https curl gnupg
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
    curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' > /etc/apt/sources.list.d/caddy-stable.list
    apt-get update -qq
    apt-get install -y -qq caddy
  fi

  cat > /etc/caddy/Caddyfile <<EOF
${DOMAIN} {
	encode zstd gzip
	reverse_proxy 127.0.0.1:8080
}
EOF
  systemctl enable caddy
  systemctl restart caddy
fi

HEALTH_URL="http://127.0.0.1:8080/healthz"
if grep -q '^DTS2D_ADDR=:80$' "$ENV_FILE"; then
  HEALTH_URL="http://127.0.0.1:80/healthz"
fi

sleep 1
echo "Checking server health at ${HEALTH_URL}..."
curl -fsS "$HEALTH_URL"
echo ""
echo "Deployment complete!"

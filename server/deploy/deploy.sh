#!/usr/bin/env bash
# Build the API image on the Mac for the Pi's architecture, ship it over SSH,
# and restart the container.
#
# Usage:
#   Copy deploy.env.example to deploy.env and set PI_SSH there,
#   or pass variables in the environment:
#   PI_SSH=<user>@<pi-ip> ./deploy.sh
#
# Assumes:
#   - The Pi is 64-bit (aarch64) and runs Docker with the compose plugin
#   - The current user can SSH into the Pi without a password prompt
#   - Passwordless sudo on the Pi sets up avahi discovery; without it the
#     script prints the manual steps instead
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# deploy.env is gitignored; it holds the Pi-specific defaults
[ -e "$SCRIPT_DIR/deploy.env" ] && source "$SCRIPT_DIR/deploy.env"

PI_SSH="${PI_SSH:?PI_SSH not set — put it in server/deploy/deploy.env or the environment}"
PI_DIR="${PI_DIR:-pi-alarm}"   # home-relative directory on the Pi
PLATFORM="${PLATFORM:-linux/arm64}"
IMAGE="pi-alarm-api:latest"

TAR_FILE="$(mktemp -t pi-alarm-api)"

# Reuse a single SSH connection for all steps, so a password
# prompt (before key auth is set up) happens at most once per deploy.
# %C is a short hash of the connection parameters, keeping the socket
# path within macOS's ~104-char Unix domain socket limit.
SSH_CONTROL="/tmp/ssh-pi-alarm-%C"
SSH_OPTS=(-o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m)

cleanup() { rm -f "$TAR_FILE"; ssh "${SSH_OPTS[@]}" -O exit "$PI_SSH" 2>/dev/null || true; }
trap cleanup EXIT

echo "==> Building $IMAGE for $PLATFORM"
docker buildx build \
    --platform "$PLATFORM" \
    -t "$IMAGE" \
    --load \
    "$SERVER_DIR"

echo "==> Saving image"
docker save "$IMAGE" -o "$TAR_FILE"

echo "==> Copying image and config to $PI_SSH"
ssh "${SSH_OPTS[@]}" "$PI_SSH" "mkdir -p ~/$PI_DIR/data"
scp -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
    "$TAR_FILE" "$PI_SSH:~/$PI_DIR/pi-alarm-api.tar"
scp -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
    "$SCRIPT_DIR/docker-compose.yml" "$PI_SSH:~/$PI_DIR/docker-compose.yml"
[ -e "$SERVER_DIR/.env" ] && \
    scp -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
    "$SERVER_DIR/.env" "$PI_SSH:~/$PI_DIR/.env"

# Calendar config (gitignored data dir) and advent images ship alongside
# the image: the container mounts ./data as /data, and the calendar service
# resolves media/images/advent_calendar relative to it.
if [ -e "$SERVER_DIR/data/calendar/calendar.yml" ]; then
    echo "==> Copying calendar config"
    ssh "${SSH_OPTS[@]}" "$PI_SSH" "mkdir -p ~/$PI_DIR/data/calendar"
    scp -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
        "$SERVER_DIR/data/calendar/calendar.yml" "$PI_SSH:~/$PI_DIR/data/calendar/calendar.yml"
else
    echo "==> No server/data/calendar/calendar.yml found; skipping calendar config"
fi

if [ -d "$SERVER_DIR/media/images/advent_calendar" ]; then
    echo "==> Copying advent images"
    ssh "${SSH_OPTS[@]}" "$PI_SSH" "mkdir -p ~/$PI_DIR/data/media/images/advent_calendar"
    scp -r -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
        "$SERVER_DIR/media/images/advent_calendar/." \
        "$PI_SSH:~/$PI_DIR/data/media/images/advent_calendar/"
else
    echo "==> No server/media/images/advent_calendar found; skipping advent images"
fi

# The phone app connects to the Pi by its mDNS-advertised hostname, and the
# TLS certificate must carry that hostname as a SAN. Inside the container
# os.Hostname() is the container ID, so the Pi's hostname is injected here
# as SERVER_HOSTNAME; the compose env_file passes it through to the API.
# Runs after the .env copy above so a fresh scp'd .env still gets the line,
# and always rewrites it so a renamed Pi does not leave a stale SAN.
echo "==> Setting SERVER_HOSTNAME on $PI_SSH"
PI_HOSTNAME=$(ssh "${SSH_OPTS[@]}" "$PI_SSH" hostname)
ssh "${SSH_OPTS[@]}" "$PI_SSH" "touch ~/$PI_DIR/.env \
    && sed -i '/^SERVER_HOSTNAME=/d' ~/$PI_DIR/.env \
    && echo 'SERVER_HOSTNAME=$PI_HOSTNAME' >> ~/$PI_DIR/.env"

echo "==> Loading image and restarting container"
ssh "${SSH_OPTS[@]}" "$PI_SSH" "cd ~/$PI_DIR \
    && docker load -i pi-alarm-api.tar \
    && rm pi-alarm-api.tar \
    && docker compose up -d --force-recreate"

echo "==> Setting up DNS-SD discovery (avahi)"
# The phone app finds the Pi by browsing _pialarmclock._tcp, which avahi
# on the Pi advertises from /etc/avahi/services/. The advertised port
# follows the API's HTTP_PORT so discovery never points at a port the
# API is not listening on.
HTTP_PORT=8080
if [ -e "$SERVER_DIR/.env" ]; then
    HTTP_PORT=$(grep -E '^HTTP_PORT=[0-9]+$' "$SERVER_DIR/.env" | head -1 | cut -d= -f2 || true)
    HTTP_PORT="${HTTP_PORT:-8080}"
fi
AVAHI_FILE="$(mktemp -t pialarmclock-avahi)"
sed "s|<port>[0-9]*</port>|<port>$HTTP_PORT</port>|" \
    "$SCRIPT_DIR/pialarmclock.service" > "$AVAHI_FILE"
scp -o ControlMaster=auto -o ControlPath="$SSH_CONTROL" -o ControlPersist=1m \
    "$AVAHI_FILE" "$PI_SSH:~/$PI_DIR/pialarmclock.service"
rm -f "$AVAHI_FILE"

# Installing the service file needs root; sudo -n fails fast instead of
# hanging on a password prompt over the non-interactive SSH connection.
# A failure here must not fail the deploy — the API is already running —
# so the manual steps are printed instead.
if ssh "${SSH_OPTS[@]}" "$PI_SSH" "sudo -n true" 2>/dev/null; then
    if ! ssh "${SSH_OPTS[@]}" "$PI_SSH" "
        set -e
        if ! dpkg -s avahi-daemon >/dev/null 2>&1; then
            sudo -n apt-get update -qq
            sudo -n apt-get install -y -qq avahi-daemon
        fi
        sudo -n cp ~/$PI_DIR/pialarmclock.service /etc/avahi/services/pialarmclock.service
        # avahi reads the file as its own user after dropping root; a
        # restrictive mode carried over from the scp'd copy would make
        # the load fail with "Permission denied".
        sudo -n chmod 644 /etc/avahi/services/pialarmclock.service
        sudo -n systemctl enable --now avahi-daemon
        sudo -n systemctl restart avahi-daemon
    "; then
        echo "    WARNING: avahi setup failed; the phone app may not discover the Pi."
        echo "    Check on the Pi: sudo systemctl status avahi-daemon"
    else
        echo "    Avahi is advertising _pialarmclock._tcp on port $HTTP_PORT"
    fi
else
    echo "    WARNING: passwordless sudo is not available, so avahi was not"
    echo "    configured. The phone app will not discover the Pi until you"
    echo "    run once on the Pi:"
    echo "      sudo cp ~/$PI_DIR/pialarmclock.service /etc/avahi/services/"
    echo "      sudo chmod 644 /etc/avahi/services/pialarmclock.service"
    echo "      sudo systemctl enable --now avahi-daemon"
    echo "      sudo systemctl restart avahi-daemon"
fi

echo "==> Deployed. Recent logs:"
ssh "${SSH_OPTS[@]}" "$PI_SSH" "cd ~/$PI_DIR && docker compose logs --tail 20 api"

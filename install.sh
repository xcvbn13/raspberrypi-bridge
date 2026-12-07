#!/usr/bin/env bash
# RaspBerryPi-Bridge one-shot installer for Raspberry Pi OS.
#
# Detects the desktop, configures a VNC server bound to loopback only,
# enrolls this device and installs the agent as a systemd service. After this
# the Pi just needs to reach the dashboard; no manual config.
#
# Usage:
#   sudo ./install.sh --server https://bridge.example.com --token <JOIN_TOKEN>
#
# Options:
#   --server URL      dashboard URL
#   --token TOKEN     join token from the dashboard
#   --mode MODE       auto (default) | wayland | x11 | none
#   --binary PATH     use a local rpibridge binary instead of downloading
#   --dry-run         print what would happen, change nothing
set -euo pipefail

SERVER="${BRIDGE_SERVER:-}"
TOKEN="${BRIDGE_TOKEN:-}"
MODE="auto"
BINARY=""
DRY=0
RELEASE_BASE="${RELEASE_BASE:-}" # defaults to the --server itself (self-hosted)
CONFIG=/etc/rpibridge/agent.json

usage() {
	sed -n '2,17p' "$0" | sed 's/^# \{0,1\}//'
	exit "${1:-2}"
}

while [ $# -gt 0 ]; do
	case "$1" in
	--server) SERVER="$2"; shift 2 ;;
	--token) TOKEN="$2"; shift 2 ;;
	--mode) MODE="$2"; shift 2 ;;
	--binary) BINARY="$2"; shift 2 ;;
	--dry-run) DRY=1; shift ;;
	-h | --help) usage 0 ;;
	*) echo "unknown option: $1" >&2; usage ;;
	esac
done

log() { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m[!]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[1;31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

# run executes, or just prints under --dry-run.
run() {
	if [ "$DRY" = 1 ]; then
		printf '+ '; printf '%q ' "$@"; printf '\n'
	else
		"$@"
	fi
}
have() { command -v "$1" >/dev/null 2>&1; }

# Go's pure-Go resolver reads /etc/resolv.conf directly and can hit a blocked
# nameserver even when curl works via systemd-resolved. Pinning the server IP in
# /etc/hosts makes both enroll and the agent resolve reliably.
ensure_hosts() {
	[ -n "$SERVER" ] || return 0
	local host ip
	host=$(printf '%s' "$SERVER" | sed -E 's#^[a-z]+://##; s#/.*$##; s#:[0-9]+$##')
	[ -n "$host" ] || return 0
	case "$host" in *[!0-9.]*) ;; *) return 0 ;; esac
	if grep -qE "[[:space:]]${host}([[:space:]]|$)" /etc/hosts 2>/dev/null; then
		return 0
	fi
	ip=$(getent ahostsv4 "$host" 2>/dev/null | awk 'NR==1{print $1}')
	if [ -z "$ip" ]; then
		warn "could not resolve $host; fix DNS on this Pi (e.g. use your router as nameserver)"
		return 0
	fi
	log "pinning $host -> $ip in /etc/hosts"
	if [ "$DRY" = 0 ]; then
		printf '\n# rpibridge: %s\n%s %s\n' "$host" "$ip" "$host" >>/etc/hosts
	fi
}

if [ "$DRY" = 0 ] && [ "$(id -u)" -ne 0 ]; then
	die "run as root (sudo $0 ...)"
fi

if [ ! -f "$CONFIG" ] && { [ -z "$SERVER" ] || [ -z "$TOKEN" ]; }; then
	die "--server and --token are required for first install"
fi

# Download binaries from the same server by default; override with RELEASE_BASE
# to use GitHub releases instead.
if [ -z "$RELEASE_BASE" ] && [ -n "$SERVER" ]; then
	RELEASE_BASE="${SERVER%/}/download"
elif [ -z "$RELEASE_BASE" ]; then
	RELEASE_BASE="https://github.com/xcvbn13/raspberrypi-bridge/releases/latest/download"
fi

ensure_hosts

# --- detect the desktop -----------------------------------------------------
comp=0
x11=0
pgrep -x labwc >/dev/null 2>&1 && comp=1
pgrep -x wayfire >/dev/null 2>&1 && comp=1
pgrep -x weston >/dev/null 2>&1 && comp=1
pgrep -x Xorg >/dev/null 2>&1 && x11=1

if [ "$MODE" = auto ]; then
	if [ "$comp" = 1 ]; then
		MODE=wayland
	elif [ "$x11" = 1 ]; then
		MODE=x11
	else
		MODE=none
	fi
fi

log "mode: $MODE (wayland=$comp x11=$x11)"

if [ "$MODE" = none ]; then
	warn "no running desktop found — skipping VNC setup."
	warn "To share the screen, boot to Desktop (raspi-config → System Options → Boot → Desktop Autologin),"
	warn "reboot, then re-run this installer. The agent will still be installed."
fi

# --- install the binary -----------------------------------------------------
case "$(uname -m)" in
aarch64 | arm64) ARCH=arm64 ;;
armv7l) ARCH=armv7 ;;
x86_64) ARCH=amd64 ;;
*) die "unsupported architecture: $(uname -m)" ;;
esac

SRC=""
if [ -n "$BINARY" ]; then
	SRC="$BINARY"
elif [ -x ./rpibridge ]; then
	SRC=./rpibridge
elif [ -x "$(dirname "$0")/rpibridge" ]; then
	SRC="$(dirname "$0")/rpibridge"
else
	SRC="$(mktemp)"
	log "downloading rpibridge ($ARCH)"
	run curl -fsSL "$RELEASE_BASE/rpibridge-linux-$ARCH" -o "$SRC"
fi
[ "$DRY" = 1 ] || [ -f "$SRC" ] || die "binary not found: $SRC"
log "installing rpibridge to /usr/local/bin"
# `install` fails when source and destination are the same file (previous run
# already put the binary there).
[ "$SRC" -ef /usr/local/bin/rpibridge ] || run install -m 0755 "$SRC" /usr/local/bin/rpibridge

# --- VNC server -------------------------------------------------------------
APT_DONE=0
apt_get() {
	if [ "$APT_DONE" = 0 ]; then
		run env DEBIAN_FRONTEND=noninteractive apt-get update -qq
		APT_DONE=1
	fi
	run env DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "$@"
}

set_key() {
	local file=$1 key=$2 val=$3
	if [ "$DRY" = 1 ]; then
		echo "+ set $key=$val in $file"
		return
	fi
	touch "$file"
	if grep -qE "^[# ]*${key}=" "$file"; then
		sed -i -E "s|^[# ]*${key}=.*|${key}=${val}|" "$file"
	else
		printf '%s=%s\n' "$key" "$val" >>"$file"
	fi
}

setup_wayland() {
	log "configuring wayvnc on 127.0.0.1:5900"
	# RealVNC would fight wayvnc for 5900; make sure it is off.
	run systemctl disable --now vncserver-x11-serviced.service 2>/dev/null || true
	if have raspi-config; then
		run raspi-config nonint do_vnc 0 || warn "raspi-config do_vnc failed; continuing"
	fi
	have wayvnc || apt_get wayvnc
	run install -d -m 0755 /etc/wayvnc
	# loopback only; the agent authenticates the tunnel, so no VNC auth.
	set_key /etc/wayvnc/config address 127.0.0.1
	set_key /etc/wayvnc/config port 5900
	set_key /etc/wayvnc/config enable_auth false
	run systemctl enable wayvnc.service
	run systemctl restart wayvnc.service
}

setup_x11() {
	log "installing x11vnc on 127.0.0.1:5900"
	apt_get x11vnc
	if [ "$DRY" = 1 ]; then
		echo "+ write /etc/systemd/system/rpibridge-x11vnc.service"
	else
		cat >/etc/systemd/system/rpibridge-x11vnc.service <<'UNIT'
[Unit]
Description=RaspBerryPi-Bridge x11vnc
After=graphical.target

[Service]
ExecStart=/usr/bin/x11vnc -display :0 -auth guess -localhost -rfbport 5900 -nopw -forever -shared -repeat -noxdamage -wait 20
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT
	fi
	run systemctl daemon-reload
	run systemctl enable --now rpibridge-x11vnc.service
}

case "$MODE" in
wayland) setup_wayland ;;
x11) setup_x11 ;;
none) ;;
esac

# --- enroll + agent service -------------------------------------------------
if [ -n "$SERVER" ] && [ -n "$TOKEN" ]; then
	log "enrolling this device"
	run install -d -m 0700 /etc/rpibridge
	if [ "$DRY" = 1 ]; then
		run /usr/local/bin/rpibridge agent --server "$SERVER" --token "$TOKEN" --config "$CONFIG"
	else
		ok=0
		for i in 1 2 3; do
			if /usr/local/bin/rpibridge agent --server "$SERVER" --token "$TOKEN" --config "$CONFIG"; then
				ok=1
				break
			fi
			warn "enroll attempt $i failed; retrying in 3s"
			sleep 3
		done
		[ "$ok" = 1 ] || die "enrollment failed. Check that $SERVER is reachable from this Pi (DNS, firewall, proxy)."
	fi
else
	log "device already enrolled; keeping $CONFIG"
fi

if [ "$DRY" = 1 ]; then
	echo "+ write /etc/systemd/system/rpibridge-agent.service"
else
	# The unit (not just the enroll config) carries the terminal user so
	# re-running the installer fixes devices enrolled before this existed.
	terminal_user="${SUDO_USER:-}"
	[ "$terminal_user" = root ] && terminal_user=""
	exec_args="--config /etc/rpibridge/agent.json"
	[ -n "$terminal_user" ] && exec_args="$exec_args --shell-user $terminal_user"
	cat >/etc/systemd/system/rpibridge-agent.service <<UNIT
[Unit]
Description=RaspBerryPi-Bridge agent
After=network-online.target
Wants=network-online.target

[Service]
ExecStart=/usr/local/bin/rpibridge agent $exec_args
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
UNIT
fi
run systemctl daemon-reload
run systemctl enable rpibridge-agent.service
run systemctl restart rpibridge-agent.service

if [ "$DRY" = 0 ] && [ "$MODE" != none ]; then
	if ss -tln 2>/dev/null | grep -q '127.0.0.1:5900'; then
		log "VNC listening on 127.0.0.1:5900"
	else
		warn "VNC not listening yet; check: systemctl status wayvnc (or rpibridge-x11vnc)"
	fi
fi

log "done. The device should appear online in the dashboard."

#!/usr/bin/env bash
set -euo pipefail

APP_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd -- "$APP_DIR/.." && pwd)"
COMPOSE_FILE="$APP_DIR/docker-compose.yml"
ENV_FILE="$APP_DIR/.env"

say() { printf '%s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

SUDO=""
if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
  command -v sudo >/dev/null 2>&1 || die "sudo is required (or run as root)"
  SUDO="sudo"
fi

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "missing command: $1"
}

read_default() {
  # Usage: read_default VAR "prompt" "default"
  local __var="$1" prompt="$2" def="$3" val
  read -r -p "$prompt [$def]: " val || true
  if [[ -z "${val:-}" ]]; then
    printf -v "$__var" '%s' "$def"
  else
    printf -v "$__var" '%s' "$val"
  fi
}

confirm() {
  local prompt="$1" ans
  read -r -p "$prompt [y/N]: " ans || true
  [[ "${ans:-}" == "y" || "${ans:-}" == "Y" ]]
}

is_ubuntu_like() {
  [[ -r /etc/os-release ]] || return 1
  # shellcheck disable=SC1091
  . /etc/os-release
  [[ "${ID:-}" == "ubuntu" || "${ID_LIKE:-}" == *"ubuntu"* || "${ID_LIKE:-}" == *"debian"* ]]
}

install_docker_ubuntu() {
  need_cmd apt-get
  say "Installing Docker (docker.io) and docker compose plugin via apt..."
  if [[ -n "$SUDO" ]]; then
    sudo -n true 2>/dev/null || say "Note: sudo may ask for your password."
  fi
  $SUDO apt-get update -y
  $SUDO apt-get install -y docker.io docker-compose-plugin ca-certificates curl
  $SUDO systemctl enable --now docker

  if ! groups "$USER" 2>/dev/null | tr ' ' '\n' | grep -q '^docker$'; then
    say "Adding user '$USER' to docker group (requires re-login to take effect)..."
    $SUDO usermod -aG docker "$USER" || true
  fi
}

pick_docker() {
  # Decide whether we need sudo for docker.
  if docker info >/dev/null 2>&1; then
    DOCKER="docker"
    return 0
  fi
  if sudo -n docker info >/dev/null 2>&1; then
    DOCKER="sudo docker"
    return 0
  fi
  DOCKER=""
  return 1
}

run_compose() {
  # Always set project dir to ensure `.env` and relative paths resolve.
  $DOCKER compose --project-directory "$APP_DIR" -f "$COMPOSE_FILE" "$@"
}

main() {
  [[ -f "$COMPOSE_FILE" ]] || die "docker-compose.yml not found: $COMPOSE_FILE"
  say "BDR Quick Deploy (Ubuntu)"
  say "- Repo root: $REPO_ROOT"
  say "- App dir:   $APP_DIR"
  say ""

  if ! is_ubuntu_like; then
    say "Warning: This script is tested for Ubuntu/Debian-like systems (apt)."
    if ! confirm "Continue anyway?"; then
      exit 1
    fi
  fi

  # Dependency checks
  if ! command -v docker >/dev/null 2>&1; then
    say "Docker is not installed."
    if confirm "Install Docker now via apt (recommended)?"; then
      install_docker_ubuntu
    else
      die "Docker is required. Install it and re-run."
    fi
  fi

  if ! pick_docker; then
    say "Docker daemon is not accessible for current user."
    say "Try: sudo systemctl start docker && sudo usermod -aG docker $USER (then re-login)"
    die "Cannot run docker commands."
  fi

  # Interactive config
  say "Deployment options (press Enter to accept defaults)."

  read_default HOST_BIND "Bind API port on host" "127.0.0.1"
  case "$HOST_BIND" in
    127.0.0.1|0.0.0.0) ;;
    *) die "HOST_BIND must be 127.0.0.1 or 0.0.0.0" ;;
  esac

  read_default DATA_DIR_HOST "Host data dir (persist configs/tokens/logs)" "/srv/bdr"
  if [[ "$DATA_DIR_HOST" != /* ]]; then
    # Relative path -> resolve under app dir to keep compose behavior predictable.
    DATA_DIR_HOST="$APP_DIR/$DATA_DIR_HOST"
  fi

  read_default WORKER_DRY_RUN "Worker dry-run (1=no Bilibili connect, good for smoke)" "1"
  case "$WORKER_DRY_RUN" in
    0|1) ;;
    *) die "BDR_WORKER_DRY_RUN must be 0 or 1" ;;
  esac

  say ""
  say "About BDR_API_TOKEN:"
  say "- Enabling it is safer when exposing :9876 publicly."
  say "- BUT: the web console (frontend-v2) does NOT automatically attach this header."
  say "  If you enable it, you must use a reverse proxy to inject the header, or keep it local-only."
  if confirm "Enable BDR_API_TOKEN now?"; then
    read_default API_TOKEN "Enter BDR_API_TOKEN" "change-me"
  else
    API_TOKEN=""
  fi

  say ""
  say "Summary:"
  say "- Host bind:         $HOST_BIND:9876"
  say "- Host data dir:     $DATA_DIR_HOST"
  say "- Worker dry-run:    $WORKER_DRY_RUN"
  say "- BDR_API_TOKEN set: $([[ -n "$API_TOKEN" ]] && echo yes || echo no)"
  say ""
  if ! confirm "Apply and deploy now?"; then
    exit 0
  fi

  # Write env file
  if [[ -f "$ENV_FILE" ]]; then
    if confirm "Existing $ENV_FILE found. Overwrite?"; then
      cp -a "$ENV_FILE" "$ENV_FILE.bak.$(date +%Y%m%d%H%M%S)" || true
    else
      say "Keeping existing .env; deployment will use current values."
    fi
  fi

  WRITE_ENV="yes"
  if [[ -f "$ENV_FILE" ]]; then
    if ! confirm "Write .env with chosen values now?"; then
      WRITE_ENV="no"
    fi
  fi

  if [[ "$WRITE_ENV" == "yes" ]]; then
    umask 077
    {
      printf 'BDR_HOST_BIND=%s\n' "$HOST_BIND"
      printf 'BDR_DATA_DIR_HOST=%s\n' "$DATA_DIR_HOST"
      printf 'BDR_WORKER_DRY_RUN=%s\n' "$WORKER_DRY_RUN"
      if [[ -n "$API_TOKEN" ]]; then
        printf 'BDR_API_TOKEN=%s\n' "$API_TOKEN"
      fi
    } >"$ENV_FILE"
  fi

  # Ensure data dir exists
  if [[ ! -d "$DATA_DIR_HOST" ]]; then
    say "Creating data dir: $DATA_DIR_HOST"
    $SUDO mkdir -p "$DATA_DIR_HOST" || mkdir -p "$DATA_DIR_HOST"
  fi

  # Deploy
  say "\nBringing up services (docker compose up -d --build)..."
  run_compose up -d --build
  say "\nDone."
  say "- Web console: http://<server-ip>:9876/"
  say "- API:         http://<server-ip>:9876/api/*"
  say ""
  say "Next steps:"
  say "1) Put Bilibili cookies into: $DATA_DIR_HOST/token/ (bili_token.txt + bili_token.json)"
  say "2) If you used dry-run=1, set BDR_WORKER_DRY_RUN=0 in $ENV_FILE and re-run this script"
  say ""

  if confirm "Run smoke test now (local curl to 127.0.0.1:9876)?"; then
    if [[ -n "$API_TOKEN" ]]; then
      bash "$APP_DIR/smoke.sh" --addr http://127.0.0.1:9876 --token "$API_TOKEN"
    else
      bash "$APP_DIR/smoke.sh" --addr http://127.0.0.1:9876
    fi
  fi
}

main "$@"

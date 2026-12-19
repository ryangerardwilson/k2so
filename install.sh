#!/usr/bin/env bash
set -euo pipefail

# k2so is installed from this checkout, never from a GitHub release.

APP=k2so
INSTALL_DIR="${K2SO_INSTALL_DIR:-$HOME/.local/bin}"
MODULE_PATH="github.com/ryangerardwilson/k2so"
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"

usage() {
  cat <<EOF
${APP} installer

Usage:
  install.sh                 Install from this checkout
  install.sh from <path>     Install from a source checkout
  install.sh help            Show this help

Installs to \$K2SO_INSTALL_DIR or ~/.local/bin.
EOF
}

die() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

install_from_source() {
  local source_path=$1
  [[ -d "$source_path" ]] || die "source path does not exist: $source_path"
  command -v go >/dev/null 2>&1 || die "'go' is required"
  mkdir -p "$INSTALL_DIR"
  local version commit source_hash build_time pkg ldflags
  commit="$(git -C "$source_path" rev-parse --short HEAD 2>/dev/null || echo unknown)"
  if [[ -n "$(git -C "$source_path" status --porcelain --untracked-files=normal -- . 2>/dev/null)" ]]; then
    commit="${commit}-dirty"
  fi
  version="$(sed -n 's/^[[:space:]]*Version[[:space:]]*= *"\([^"]*\)".*/\1/p' "$source_path/internal/version/version.go" | head -1)"
  source_hash="$(
    find "$source_path" -type f -name '*.go' -not -path '*/.git/*' -print0 |
      sort -z |
      xargs -0 sha256sum |
      sha256sum |
      awk '{print substr($1, 1, 16)}'
  )"
  build_time="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  pkg="${MODULE_PATH}/internal/version"
  ldflags="-s -w -X ${pkg}.Version=${version} -X ${pkg}.Commit=${commit} -X ${pkg}.SourceHash=${source_hash} -X ${pkg}.BuildTime=${build_time}"
  (cd "$source_path" && GOWORK=off CGO_ENABLED=0 go build -ldflags "$ldflags" -o "$INSTALL_DIR/$APP" ./cmd/k2so)
  chmod 755 "$INSTALL_DIR/$APP"
  "$INSTALL_DIR/$APP" version
}

case "${1:-install}" in
  install)
    install_from_source "$SCRIPT_DIR"
    ;;
  from)
    [[ -n "${2:-}" ]] || die "from requires a path"
    install_from_source "$2"
    ;;
  help|-h|--help)
    usage
    ;;
  *)
    die "unknown argument: $1"
    ;;
esac

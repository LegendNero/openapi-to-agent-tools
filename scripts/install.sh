#!/usr/bin/env bash
# install o2t binary for the current OS/CPU (including macOS Intel + Apple Silicon)
set -euo pipefail

REPO="${O2T_REPO:-LegendNero/openapi-to-agent-tools}"
BIN_DIR="${O2T_BIN_DIR:-$HOME/.local/bin}"
VERSION="${O2T_VERSION:-}"

usage() {
  cat <<'EOF'
Usage: install.sh [-b BIN_DIR] [-v VERSION]

  -b  install directory (default: ~/.local/bin, or $O2T_BIN_DIR)
  -v  version tag without 'v', e.g. 0.1.0 (default: latest release)

Env:
  O2T_REPO      GitHub owner/repo (default LegendNero/openapi-to-agent-tools)
  O2T_VERSION   same as -v
  O2T_BIN_DIR   same as -b

macOS:
  uname -m arm64  → darwin_arm64  (Apple Silicon)
  uname -m x86_64 → darwin_amd64  (Intel)
EOF
}

while getopts "b:v:h" opt; do
  case "$opt" in
    b) BIN_DIR="$OPTARG" ;;
    v) VERSION="$OPTARG" ;;
    h) usage; exit 0 ;;
    *) usage; exit 1 ;;
  esac
done

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "error: required command not found: $1" >&2
    exit 1
  }
}

need_cmd curl
need_cmd tar
need_cmd uname
need_cmd mktemp

os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
  darwin) goos="darwin" ;;
  linux) goos="linux" ;;
  msys*|mingw*|cygwin*) goos="windows" ;;
  *)
    echo "error: unsupported OS: $os" >&2
    exit 1
    ;;
esac

case "$arch" in
  x86_64|amd64) goarch="amd64" ;;
  aarch64|arm64) goarch="arm64" ;;
  *)
    echo "error: unsupported CPU arch: $arch" >&2
    echo "hint: macOS Intel → x86_64; Apple Silicon → arm64" >&2
    exit 1
    ;;
esac

if [[ "$goos" == "windows" && "$goarch" == "arm64" ]]; then
  echo "error: windows/arm64 binary is not published in v0.1" >&2
  exit 1
fi

if [[ -z "$VERSION" ]]; then
  VERSION="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name": *"v\([^"]*\)".*/\1/p' | head -n1)"
fi
if [[ -z "$VERSION" ]]; then
  echo "error: could not resolve latest version; pass -v 0.1.0" >&2
  exit 1
fi

ext="tar.gz"
asset="o2t_${VERSION}_${goos}_${goarch}.${ext}"
if [[ "$goos" == "windows" ]]; then
  ext="zip"
  asset="o2t_${VERSION}_${goos}_${goarch}.${ext}"
  need_cmd unzip
fi

url="https://github.com/${REPO}/releases/download/v${VERSION}/${asset}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

echo "Installing o2t v${VERSION} for ${goos}/${goarch} (host: $(uname -s)/$(uname -m))"
echo "  from ${url}"
curl -fsSL -o "${tmp}/${asset}" "$url"

mkdir -p "$BIN_DIR"
if [[ "$ext" == "zip" ]]; then
  unzip -qo "${tmp}/${asset}" -d "$tmp/out"
else
  mkdir -p "$tmp/out"
  tar -xzf "${tmp}/${asset}" -C "$tmp/out"
fi

bin_src="$(find "$tmp/out" -type f \( -name o2t -o -name o2t.exe \) | head -n1)"
if [[ -z "$bin_src" ]]; then
  echo "error: o2t binary not found in archive" >&2
  exit 1
fi

bin_name="o2t"
[[ "$goos" == "windows" ]] && bin_name="o2t.exe"
install -m 755 "$bin_src" "${BIN_DIR}/${bin_name}"

echo "Installed: ${BIN_DIR}/${bin_name}"
if ! command -v o2t >/dev/null 2>&1; then
  echo "Note: add to PATH, e.g.  export PATH=\"${BIN_DIR}:\$PATH\""
fi
if command -v o2t >/dev/null 2>&1; then
  o2t version || true
elif [[ -x "${BIN_DIR}/${bin_name}" ]]; then
  "${BIN_DIR}/${bin_name}" version || true
fi

if [[ "$goos" == "darwin" ]]; then
  echo "macOS chip map: arm64=Apple Silicon, x86_64=Intel — you got ${goarch}."
fi

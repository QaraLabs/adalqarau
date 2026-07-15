#!/usr/bin/env bash
set -euo pipefail

if [[ ! -r /etc/os-release ]]; then
  exit 0
fi

# shellcheck source=/dev/null
source /etc/os-release
if [[ "${ID:-}" != "fedora" ]]; then
  exit 0
fi

for command in dnf rpm2cpio cpio ldd; do
  if ! command -v "$command" >/dev/null; then
    echo "Missing command required for rootless Playwright setup: $command" >&2
    exit 1
  fi
done

frontend_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cache_dir="$frontend_dir/.cache/playwright-fedora-libs"
rpm_dir="$cache_dir/rpms"
root_dir="$cache_dir/root-${VERSION_ID:-unknown}"
ready_file="$cache_dir/.ready-${VERSION_ID:-unknown}"

browser_path=$(find "$HOME/.cache/ms-playwright" -path '*/chrome-linux64/chrome' -type f 2>/dev/null | sort | tail -n 1 || true)
if [[ -n "$browser_path" && -f "$ready_file" ]]; then
  if ! LD_LIBRARY_PATH="$root_dir/usr/lib64${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" ldd "$browser_path" | grep -q 'not found'; then
    ln -sfn "$(basename "$root_dir")" "$cache_dir/current"
    exit 0
  fi
fi

packages=(
  alsa-lib
  at-spi2-atk
  atk
  cairo
  cups-libs
  fontconfig
  fribidi
  libdatrie
  libthai
  libXcomposite
  libXdamage
  libXfixes
  libXrandr
  libXrender
  mesa-libgbm
  pango
  pixman
)

rm -rf "$rpm_dir" "$root_dir"
mkdir -p "$rpm_dir" "$root_dir"
dnf -y download --arch x86_64 --destdir "$rpm_dir" "${packages[@]}"

for rpm in "$rpm_dir"/*.rpm; do
  (
    cd "$root_dir"
    rpm2cpio "$rpm" | cpio -idm --quiet
  )
done

ln -sfn "$(basename "$root_dir")" "$cache_dir/current"
touch "$ready_file"

if [[ -n "$browser_path" ]] && LD_LIBRARY_PATH="$root_dir/usr/lib64${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" ldd "$browser_path" | grep -q 'not found'; then
  echo "Chromium still has missing shared libraries:" >&2
  LD_LIBRARY_PATH="$root_dir/usr/lib64${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" ldd "$browser_path" | grep 'not found' >&2
  exit 1
fi

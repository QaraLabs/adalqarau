#!/usr/bin/env bash
set -Eeuo pipefail

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
source_dir="$repo_root/infra/production"

install_on_host() {
  install -o root -g root -m 0755 \
    "$source_dir/adalqarau-docker-cleanup" \
    /usr/local/sbin/adalqarau-docker-cleanup
  install -o root -g root -m 0644 \
    "$source_dir/adalqarau-docker-cleanup.service" \
    /etc/systemd/system/adalqarau-docker-cleanup.service
  install -o root -g root -m 0644 \
    "$source_dir/adalqarau-docker-cleanup.timer" \
    /etc/systemd/system/adalqarau-docker-cleanup.timer
  if [[ ! -e /etc/adalqarau-docker-cleanup.keep ]]; then
    install -o root -g root -m 0644 \
      "$source_dir/adalqarau-docker-cleanup.keep" \
      /etc/adalqarau-docker-cleanup.keep
  fi
  systemd-analyze verify \
    /etc/systemd/system/adalqarau-docker-cleanup.service \
    /etc/systemd/system/adalqarau-docker-cleanup.timer
  systemctl daemon-reload
  systemctl enable --now adalqarau-docker-cleanup.timer
}

if (( EUID == 0 )); then
  install_on_host
elif sudo -n true >/dev/null 2>&1; then
  sudo -n env SOURCE_DIR="$source_dir" bash -ceu '
    install -o root -g root -m 0755 "$SOURCE_DIR/adalqarau-docker-cleanup" /usr/local/sbin/adalqarau-docker-cleanup
    install -o root -g root -m 0644 "$SOURCE_DIR/adalqarau-docker-cleanup.service" /etc/systemd/system/adalqarau-docker-cleanup.service
    install -o root -g root -m 0644 "$SOURCE_DIR/adalqarau-docker-cleanup.timer" /etc/systemd/system/adalqarau-docker-cleanup.timer
    if [[ ! -e /etc/adalqarau-docker-cleanup.keep ]]; then
      install -o root -g root -m 0644 "$SOURCE_DIR/adalqarau-docker-cleanup.keep" /etc/adalqarau-docker-cleanup.keep
    fi
    systemd-analyze verify /etc/systemd/system/adalqarau-docker-cleanup.service /etc/systemd/system/adalqarau-docker-cleanup.timer
    systemctl daemon-reload
    systemctl enable --now adalqarau-docker-cleanup.timer
  '
else
  docker image inspect postgres:latest >/dev/null
  docker run --rm --privileged --pid=host \
    -v /:/host \
    -v "$source_dir":/payload:ro \
    postgres:latest bash -ceu '
      install -o 0 -g 0 -m 0755 /payload/adalqarau-docker-cleanup /host/usr/local/sbin/adalqarau-docker-cleanup
      install -o 0 -g 0 -m 0644 /payload/adalqarau-docker-cleanup.service /host/etc/systemd/system/adalqarau-docker-cleanup.service
      install -o 0 -g 0 -m 0644 /payload/adalqarau-docker-cleanup.timer /host/etc/systemd/system/adalqarau-docker-cleanup.timer
      if [ ! -e /host/etc/adalqarau-docker-cleanup.keep ]; then
        install -o 0 -g 0 -m 0644 /payload/adalqarau-docker-cleanup.keep /host/etc/adalqarau-docker-cleanup.keep
      fi
      chroot /host systemd-analyze verify /etc/systemd/system/adalqarau-docker-cleanup.service /etc/systemd/system/adalqarau-docker-cleanup.timer
      chroot /host systemctl daemon-reload
      chroot /host systemctl enable --now adalqarau-docker-cleanup.timer
    '
fi

/usr/local/sbin/adalqarau-docker-cleanup --dry-run
printf '%s\n' \
  "Docker cleanup timer installed." \
  "Automatic deletion stays fail-closed until a lock-aware deploy creates:" \
  "  /home/vm/adalqarau/.adalqarau-docker-cleanup-ready"

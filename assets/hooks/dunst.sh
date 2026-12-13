#!/bin/sh
# kwall-hook: name=dunst os=linux requires=dunstctl
# Asks dunst to reload its configuration after kwall has rendered
# dunstrc, so notification colours take effect live. The render
# itself is done by kwall before this leaf runs; this leaf only
# triggers the re-read.
#
# Built-in leaf: enable "dunst" under [integrations.linux] enabled
# in ~/.config/kwall/config.toml, and point dunst at the rendered
# file with a drop-in symlink:
#   mkdir -p ~/.config/dunst/dunstrc.d
#   ln -s ~/.cache/wal/dunstrc ~/.config/dunst/dunstrc.d/99-kwall.conf
# To customise, copy this file to ~/.config/kwall/hooks/dunst.sh,
# chmod +x it — the local copy wins.
#
# Never signal dunst directly to reload: SIGUSR1/SIGUSR2 toggle its
# paused state, they do not reload the configuration.

set -u

if [ "${KWALL_PALETTE_READY:-0}" != "1" ]; then
  echo "kwall-hooks: dunst: skipped (palette not ready)" >&2
  exit 0
fi

wal_dir="${KWALL_WAL_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/wal}"

warn_rendered() {
  echo "kwall-hooks: dunst: colours rendered at $wal_dir/dunstrc but not applied ($1); they apply on next dunst start" >&2
}

if ! command -v dunstctl >/dev/null 2>&1; then
  warn_rendered "dunstctl not found"
  exit 0
fi

if ! dunstctl reload >/dev/null 2>&1; then
  # Older dunst without the reload subcommand, or no daemon running:
  # the rendered file is in place either way.
  warn_rendered "dunstctl reload failed"
  exit 0
fi

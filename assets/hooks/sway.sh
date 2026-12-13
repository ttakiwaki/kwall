#!/bin/sh
# kwall-hook: name=sway os=linux requires=swaymsg,pgrep
# Reloads the Sway configuration after kwall has rendered
# colors-sway, so variables included from the rendered file
# (bar colours, borders, gaps — whatever your config derives
# from them) take effect live. The render itself is done by
# kwall before this leaf runs; this leaf only asks Sway to
# re-read its config.
#
# Built-in leaf: enable "sway" under [integrations.linux] enabled
# in ~/.config/kwall/config.toml, and include the rendered file
# near the top of the Sway config:
#   include ~/.cache/wal/colors-sway
# To customise, copy this file to ~/.config/kwall/hooks/sway.sh,
# chmod +x it — the local copy wins.

set -u

if [ "${KWALL_PALETTE_READY:-0}" != "1" ]; then
  echo "kwall-hooks: sway: skipped (palette not ready)" >&2
  exit 0
fi

if ! command -v swaymsg >/dev/null 2>&1; then
  echo "kwall-hooks: sway: skipped (swaymsg not found)" >&2
  exit 0
fi

swaymsg reload >/dev/null 2>&1
status=$?
if [ "$status" -ne 0 ]; then
  # kwall run outside a Sway session (no daemon behind swaymsg):
  # nothing to reload, and the rendered file applies at next login.
  if ! pgrep -x sway >/dev/null 2>&1; then
    echo "kwall-hooks: sway: skipped (Sway not running)" >&2
    exit 0
  fi
  echo "kwall-hooks: sway: swaymsg reload failed (exit $status)" >&2
  exit "$status"
fi

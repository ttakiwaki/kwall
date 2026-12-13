#!/bin/sh
# kwall-hook: name=hyprland os=linux requires=hyprctl,pgrep
# Reloads the Hyprland configuration after kwall has rendered
# colors-hyprland.conf, so variables sourced from the rendered file
# (borders, gaps, colours — whatever your config derives from them)
# take effect live. The render itself is done by kwall before this
# leaf runs; this leaf only asks Hyprland to re-read its config.
#
# Built-in leaf: enable "hyprland" under [integrations.linux] enabled
# in ~/.config/kwall/config.toml, and source the rendered file near
# the top of hyprland.conf:
#   source = ~/.cache/wal/colors-hyprland.conf
# Lua configs (hyprland.lua): enable "hyprland-lua" instead — it
# renders kwall-hypr.lua for dofile() and runs this same leaf.
# To customise, copy this file to ~/.config/kwall/hooks/hyprland.sh,
# chmod +x it — the local copy wins.

set -u

if [ "${KWALL_PALETTE_READY:-0}" != "1" ]; then
  echo "kwall-hooks: hyprland: skipped (palette not ready)" >&2
  exit 0
fi

if ! command -v hyprctl >/dev/null 2>&1; then
  echo "kwall-hooks: hyprland: skipped (hyprctl not found)" >&2
  exit 0
fi

hyprctl reload >/dev/null 2>&1
status=$?
if [ "$status" -ne 0 ]; then
  # kwall run outside a Hyprland session (no daemon behind hyprctl):
  # nothing to reload, and the rendered file applies at next login.
  if ! pgrep -x Hyprland >/dev/null 2>&1; then
    echo "kwall-hooks: hyprland: skipped (Hyprland not running)" >&2
    exit 0
  fi
  echo "kwall-hooks: hyprland: hyprctl reload failed (exit $status)" >&2
  exit "$status"
fi

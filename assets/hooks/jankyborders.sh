#!/bin/sh
# kwall-hook: name=jankyborders os=darwin requires=borders,pgrep
# Sets JankyBorders colours from kwall's palette: lighter of color4/color5
# top-left, darker bottom-right, color0 inactive.
#
# Built-in leaf: enable "jankyborders" under [integrations.darwin] enabled
# in ~/.config/kwall/config.toml. To customise, copy this file to
# ~/.config/kwall/hooks/jankyborders.sh, chmod +x it — the local copy wins.
# Requires the JankyBorders daemon to be running; skips quickly if it is not
# (the borders client can otherwise block).

set -u

if [ "${KWALL_PALETTE_READY:-0}" != "1" ]; then
  echo "kwall-hooks: jankyborders: skipped (palette not ready)" >&2
  exit 0
fi

wal_dir="${KWALL_WAL_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/wal}"
colors_file="$wal_dir/colors.sh"
if [ ! -f "$colors_file" ]; then
  echo "kwall-hooks: jankyborders: skipped (no $colors_file)" >&2
  exit 0
fi

if ! command -v borders >/dev/null 2>&1; then
  echo "kwall-hooks: jankyborders: skipped (borders command not found)" >&2
  exit 0
fi

if ! pgrep -x borders >/dev/null 2>&1; then
  echo "kwall-hooks: jankyborders: skipped (borders daemon not running)" >&2
  exit 0
fi

# Source with nounset temporarily off: generated colors.sh may reference
# optional environment variables (e.g. $FZF_DEFAULT_OPTS) a caller may not set.
set +u
. "$colors_file"
set -u

a=${color4#\#}
b=${color5#\#}
inactive=${color0#\#}

if [ -z "$a" ] || [ -z "$b" ] || [ -z "$inactive" ]; then
  echo "kwall-hooks: jankyborders: skipped (empty colour in $colors_file)" >&2
  exit 0
fi

# Rough brightness of a hex color (0-255)
lum() {
  r=$(printf '%d' "0x$(echo "$1" | cut -c1-2)")
  g=$(printf '%d' "0x$(echo "$1" | cut -c3-4)")
  bl=$(printf '%d' "0x$(echo "$1" | cut -c5-6)")
  echo $(( (299 * r + 587 * g + 114 * bl) / 1000 ))
}

if [ "$(lum "$a")" -ge "$(lum "$b")" ]; then light=$a; dark=$b; else light=$b; dark=$a; fi

# Layout options must be passed here: borders only reads ~/.config/borders/bordersrc
# when it is launched with no arguments, and the default order is "below", which
# hides the border behind translucent windows like kitty (background_opacity).
borders "active_color=gradient(top_left=0xff${light},bottom_right=0xff${dark})" \
        "inactive_color=0xff${inactive}" \
        order=above \
        style=round \
        width=5.5 \
        hidpi=on >/dev/null 2>&1
status=$?
if [ "$status" -ne 0 ]; then
  echo "kwall-hooks: jankyborders: borders failed (exit $status)" >&2
  exit "$status"
fi

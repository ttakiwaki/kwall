#!/bin/sh
# kwall-hook: name=rex os=darwin requires=python3,rex
# Copy the active kwall palette (the one kitty uses) into Rex as a custom
# Ghostty theme named "kitty-wal", then ask Rex to import/select it.
#
# Rex cannot read kitty.conf directly: its terminal is Ghostty-based and it
# imports Ghostty theme files or iTerm .itermcolors files. This script writes
# a Ghostty theme and re-imports it in place (same theme name, so it updates
# instead of piling up duplicates).
#
# Automatic import needs Rex's Settings > General > Remote Control turned on.
# Without it (or without a running Rex client) the theme file is still
# refreshed, and this script warns instead of failing silently.
#
# Built-in leaf: enable "rex" under [integrations.darwin] enabled in
# ~/.config/kwall/config.toml. To customise, copy this file to
# ~/.config/kwall/hooks/rex.sh, chmod +x it — the local copy wins.

set -u

if [ "${KWALL_PALETTE_READY:-0}" != "1" ]; then
  echo "kwall-hooks: rex: skipped (palette not ready)" >&2
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "kwall-hooks: rex: skipped (python3 not found)" >&2
  exit 0
fi

wal_dir="${KWALL_WAL_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/wal}"
WAL_JSON="$wal_dir/colors.json"
KITTY_WAL="$wal_dir/colors-kitty.conf"
THEME_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/rex/themes"
THEME_FILE="$THEME_DIR/kitty-wal"
REX_CLI="$HOME/Library/Application Support/com.superlogical.rex/RexServer/Versions/Current/Rex Server.app/Contents/MacOS/rex"

[ -x "$REX_CLI" ] || REX_CLI="$(command -v rex 2>/dev/null || true)"

mkdir -p "$THEME_DIR"

warn_refreshed() {
  echo "kwall-hooks: rex: theme refreshed at $THEME_FILE but not applied ($1); import it manually from Rex Settings > Theme > Import" >&2
}

if [ -f "$WAL_JSON" ]; then
  if ! python3 - "$WAL_JSON" "$THEME_FILE" <<'PY'
import json, pathlib, sys

wal = json.load(open(sys.argv[1]))
out = pathlib.Path(sys.argv[2])
bg = wal["special"]["background"]
fg = wal["special"]["foreground"]
cursor = wal["special"].get("cursor", fg)
cols = [wal["colors"][f"color{i}"] for i in range(16)]
# pywal has no selection colors; use bright black for the selection.
lines = [
    f"background = {bg}",
    f"foreground = {fg}",
    f"cursor-color = {cursor}",
    f"cursor-text = {bg}",
    f"selection-background = {cols[8]}",
    f"selection-foreground = {fg}",
]
lines += [f"palette = {i}={c}" for i, c in enumerate(cols)]
out.write_text("\n".join(lines) + "\n")
PY
  then
    echo "kwall-hooks: rex: failed to convert $WAL_JSON into a Ghostty theme" >&2
    exit 1
  fi
elif [ -f "$KITTY_WAL" ]; then
  if ! python3 - "$KITTY_WAL" "$THEME_FILE" <<'PY'
import pathlib, sys

src, dst = map(pathlib.Path, sys.argv[1:3])
values = {}
for line in src.read_text().splitlines():
    line = line.strip()
    if not line or line.startswith("#"):
        continue
    parts = line.split(None, 1)
    if len(parts) == 2:
        values[parts[0]] = parts[1].strip()

bg = values.get("background", "#000000")
fg = values.get("foreground", "#ffffff")
cursor = values.get("cursor", fg)
lines = [
    f"background = {bg}",
    f"foreground = {fg}",
    f"cursor-color = {cursor}",
    f"selection-background = {values.get('color8', '#444444')}",
    f"selection-foreground = {fg}",
]
lines += [f"palette = {i}={values.get(f'color{i}', fg)}" for i in range(16)]
dst.write_text("\n".join(lines) + "\n")
PY
  then
    echo "kwall-hooks: rex: failed to convert $KITTY_WAL into a Ghostty theme" >&2
    exit 1
  fi
else
  echo "kwall-hooks: rex: skipped (no palette found under $wal_dir)" >&2
  exit 0
fi

# No Rex CLI or no running Rex app: leave the file ready for a manual import.
if [ -z "$REX_CLI" ]; then
  warn_refreshed "Rex CLI not found"
  exit 0
fi

CLIENTS="$("$REX_CLI" --autostart=false client ls --json 2>/dev/null | python3 -c '
import json, sys
try:
    clients = json.load(sys.stdin)["clients"]
except Exception:
    raise SystemExit(0)
for c in clients:
    if c.get("info", {}).get("kind") == "app":
        print(c["client_id"])
' 2>/dev/null)" || true

if [ -z "$CLIENTS" ]; then
  warn_refreshed "no running Rex client found (is Remote Control on?)"
  exit 0
fi

# Try each app client (there can be stale/duplicate registrations), with one
# retry pass: a freshly started Rex may reject the import transiently.
applied=0
import_error=""
for attempt in 1 2; do
  for CLIENT in $CLIENTS; do
    if import_error=$("$REX_CLI" --autostart=false -C "$CLIENT" do client.theme.import path="$THEME_FILE" 2>&1 >/dev/null); then
      applied=1
      break
    fi
    sleep 1
  done
  [ "$applied" -eq 1 ] && break
done

if [ "$applied" -ne 1 ]; then
  warn_refreshed "theme import failed${import_error:+: $import_error}"
  exit 0
fi

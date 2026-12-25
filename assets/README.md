# assets — built-in integrations

The hook leaves and app templates are **built into the kwall binary**
(embedded from the `hooks/` and `templates/` directories here). You
activate them by name in `~/.config/kwall/config.toml` under
`[integrations] enabled` — run `kwall hooks` to list what's available.
Nothing needs copying, and local files are only needed to *override* a
built-in or add your own.

```text
assets/
├── hooks/                built-in hook leaves (<name>.sh)
├── templates/            built-in app templates
├── integrations.go       registry: bundle name → template(s) + hook
├── config.example.toml   uncommented starter config — copy to ~/.config/kwall/config.toml
└── README.md             this file
```

## Adding a new leaf or template

1. Drop the file in: `assets/hooks/<name>.sh` for a hook leaf, or
   `assets/templates/<filename>` for a template. Leaves are POSIX `sh`
   with a `# kwall-hook: name=… os=… requires=…` header, a
   `$KWALL_PALETTE_READY` guard, and exit `0` when a prerequisite is
   missing. Templates are plain text with `{color0}`-style placeholders
   (see the table below).
2. Register the bundle in `integrations.go` — one entry naming the
   template file(s) and/or the hook, e.g.
   `"waybar": {Templates: []string{"colors-waybar.css"}, Hook: "waybar", OS: "linux"}`.
   This entry is also what makes the name show up in `kwall hooks`;
   `go test ./...` fails if a shipped file has no bundle or a bundle
   references a missing file.
3. Add the file(s) and integration to the tables below, plus any
   app-config snippet the user must add themselves.

Rebuild (and publish, if shipping it) — embedded files are compiled in
at build time. For a purely personal leaf/template, skip all this:
drop it in `~/.config/kwall/hooks/` (with `chmod +x`) or
`~/.config/wal/templates/` and list its name — no code change needed.

To customise a built-in, copy it into your config dir
(`~/.config/kwall/hooks/<name>.sh` with `chmod +x`, or
`~/.config/wal/templates/<filename>`); the local copy wins over the
built-in. Keep personal edits there — upstream updates to the built-in
will not overwrite them (and will not reach you either).

## Config template

`config.example.toml` is a complete, uncommented starter config with safe
defaults (empty template/hook lists, so copying it as-is produces no
missing-file warnings). Copy and edit it instead of starting from a blank
file:

```sh
cp assets/config.example.toml ~/.config/kwall/config.toml
```

This template is the *safe* starting point (empty lists). The main README
shows a populated example with integrations already listed.

Then list the integrations you want under `[integrations.*] enabled`
(built-ins need no files copied in). Only copy a leaf/template into your
config dirs if you want to override the built-in version.

## Enabling a hook leaf

Built-in leaves need no installation — list the integration name:

```toml
# ~/.config/kwall/config.toml
[integrations.darwin]
enabled = ["<name>"]   # bundle name; order of hooks = list order
```

To override a built-in leaf (or add your own), copy/customise it locally:

```sh
mkdir -p ~/.config/kwall/hooks
cp assets/hooks/<name>.sh ~/.config/kwall/hooks/
chmod +x ~/.config/kwall/hooks/<name>.sh
```

Leaves are executed directly (shebang + executable bit for local files;
built-ins are extracted executable), in listed order, after each wallpaper
change. They receive the wallpaper path as `$1`, an optional thumbnail as
`$2`, and the environment variables in the hook leaf contract below.
Palette-dependent leaves must skip cleanly (exit 0) when
`$KWALL_PALETTE_READY` is `0`.

## Enabling a template

Built-in templates need no installation — enable the integration that
bundles them (or the exact filename for a template-only enable):

```toml
# ~/.config/kwall/config.toml
[integrations.linux]
enabled = ["waybar"]               # bundle: renders colors-waybar.css
# enabled = ["colors-waybar.css"]  # equivalent, template only
```

To override a built-in template, copy/customise it locally:

```sh
mkdir -p ~/.config/wal/templates
cp assets/templates/<filename> ~/.config/wal/templates/
```

Only enabled templates are rendered (to `~/.cache/wal/<filename>` on each
colour run); a local file of the same name overrides the built-in. An
enabled name with no local or built-in file warns and is skipped; files
present but not enabled are ignored. Rendering alone does nothing — your
app config still has to include/import the rendered file from
`~/.cache/wal/`. Disabling a template stops it updating; kwall never deletes
cached outputs, so remove stale files from `~/.cache/wal/` yourself.

## Hook leaves

macOS ships `rex` and `jankyborders`; Linux ships reload leaves for
Hyprland, Sway, and Dunst. The remaining Linux apps that need a live
reload (Waybar, Mako) are template-only bundles for now — write your
own leaf under `~/.config/kwall/hooks/` and list its name under
`[integrations.linux]`, or wait for them to ship. A leaf reads the
palette from `$KWALL_WAL_DIR/colors.sh`, `colors.json`, or the plain
`colors` file like the leaves below.

| Leaf | OS | What it does | Requires |
|---|---|---|---|
| `rex.sh` | macOS | Converts the kwall palette to a Ghostty theme (`kitty-wal`) and imports it into Rex | Rex app; `python3`; Rex **Remote Control** enabled for automatic import |
| `jankyborders.sh` | macOS | Recolours JankyBorders: gradient from `color4`/`color5` (light→dark), `color0` inactive, `order=above`, rounded, width 5.5 | `borders` on PATH with its daemon running |
| `hyprland.sh` | Linux | Runs `hyprctl reload` so variables sourced from the rendered `colors-hyprland.conf` (or `kwall-hypr.lua` via `dofile`) take effect live | `hyprctl` on PATH; `source = ~/.cache/wal/colors-hyprland.conf` in `hyprland.conf`, or the Lua `dofile` snippet |
| `sway.sh` | Linux | Runs `swaymsg reload` so variables included from the rendered `colors-sway` take effect live | `swaymsg` on PATH; `include ~/.cache/wal/colors-sway` near the top of the Sway config |
| `dunst.sh` | Linux | Runs `dunstctl reload` so notification colours take effect live; degrades to exit-0-with-warning when `dunstctl` is missing/failing (rendered file applies at next start) | `dunstctl` on PATH; drop-in symlink (see Dunst below) |

### rex

0. Prerequisites: the Rex app installed, and `python3` available
   (`command -v python3`; on a fresh Mac run `xcode-select --install` if
   it's missing).
1. Add `"rex"` to `[integrations.darwin] enabled` (built-in — nothing to copy; copy `assets/hooks/rex.sh` into `~/.config/kwall/hooks/` + `chmod +x` only to customise it).
2. In Rex, enable **Settings > General > Remote Control** and keep Rex running.
3. Change wallpaper with kwall. Success is silent. If the theme file at
   `~/.config/rex/themes/kitty-wal` refreshes but Rex's palette doesn't
   change, the hook warns — that means the CLI/client was unavailable or
   Remote Control is off. You can always import the theme file manually
   from Rex's Theme settings.

### jankyborders

0. Prerequisites: JankyBorders installed so `borders` is on your `PATH`
   (Homebrew: the `borders` formula from the `FelixKratz/formulae` tap),
   and its daemon running. To start it now and at login, e.g. from your
   shell profile:

   ```sh
   pgrep -x borders >/dev/null || nohup borders >/dev/null 2>&1 &
   ```

1. Add `"jankyborders"` to `[integrations.darwin] enabled` (built-in — nothing to copy; copy `assets/hooks/jankyborders.sh` into `~/.config/kwall/hooks/` + `chmod +x` only to customise it). Order matters if you
   combine it with other hooks: list slower/fallible leaves (e.g. `rex`)
   before it.
2. Make sure the JankyBorders daemon is running (e.g. started from your
   shell config or a launch agent; layout lives in
   `~/.config/borders/bordersrc`). If the daemon is down the hook warns and
   skips immediately instead of hanging on the `borders` client.
3. Colours come from `color4`/`color5`/`color0` in `$KWALL_WAL_DIR/colors.sh`.
   Edit your local copy of the leaf (see step 1) if you want different source colours or layout
   options — the shipped values are: gradient top-left→bottom-right,
   `order=above`, `style=round`, `width=5.5`, `hidpi=on`.

### hyprland

0. Prerequisites: Hyprland running, `hyprctl` on your `PATH` in the
   environment kwall is launched from.
1. Add `"hyprland"` to `[integrations.linux] enabled` (built-in).
   This renders `colors-hyprland.conf` and runs the reload leaf.
2. Near the top of `hyprland.conf` (hyprlang configs only), add
   `source = ~/.cache/wal/colors-hyprland.conf` so your variables
   (`$color0`…, `general { col.active_border = $color4 }`, …) read the
   rendered file. Minimal working structure:

   ```conf
   source = ~/.cache/wal/colors-hyprland.conf

   general {
       border_size = 2
       col.active_border   = $color4 $color5 45deg
       col.inactive_border = $color0
   }
   ```

   Order and overrides matter: `source=` must come **before** the
   `general {}` block that uses the variables (hyprlang is
   sequential), `border_size` must be `> 0`, and a later hard-coded
   `col.active_border` elsewhere in the config silently wins over
   the kwall one — keep exactly one definition.
3. Change wallpaper with kwall. Success is silent. If the leaf warns
   "skipped (Hyprland not running)", kwall was launched outside the
   Hyprland session — the rendered file still applies at next login.

   **Lua users (`hyprland.lua`):** hyprlang `source=` and `$variables`
   don't exist there. Enable `hyprland-lua` instead — it renders
   `kwall-hypr.lua` (a `{ active = {...}, inactive = ... }` table) to
   `~/.cache/wal/` and runs the same reload leaf; `hyprctl reload`
   re-executes your Lua config, which re-reads the fresh file. Merge
   the border colours into your existing `hl.config` call:

   ```lua
   local ok, wal = pcall(dofile, os.getenv("HOME") .. "/.cache/wal/kwall-hypr.lua")
   local active   = ok and wal.active   or { "rgba(157, 206, 223, 1)", "rgba(35, 95, 168, 1)" }
   local inactive = ok and wal.inactive or "rgba(595959aa)"

   hl.config({
       general = {
           col = {
               active_border   = { colors = active, angle = 45 },
               inactive_border = inactive,
           },
       },
   })
   ```

   The shipped template maps the gradient to `color4`/`color5` and
   inactive to `color0`; override it via
   `~/.config/wal/templates/kwall-hypr.lua` to pick other slots.

   Structure rules for Lua: the `dofile` lines must **execute before**
   the `hl.config` call that uses `active`/`inactive` — in split
   configs, before the `require()` of any file that sets borders.
   Merge `col` into your one effective `general` table (a later
   `hl.config({ general = { col = {…} } })` with hard-coded colours
   overrides these), and keep `border_size > 0` in that same table.

### sway

0. Prerequisites: Sway running, `swaymsg` on your `PATH` in the
   environment kwall is launched from (i.e. `SWAYSOCK` reachable).
1. Add `"sway"` to `[integrations.linux] enabled` (built-in).
   This renders `colors-sway` and runs the reload leaf.
2. Near the top of your Sway config (so the `$color*` variables are
   set before any use):

   ```
   include ~/.cache/wal/colors-sway
   ```

3. Change wallpaper with kwall. Success is silent. If the leaf warns
   "skipped (Sway not running)", kwall was launched outside the Sway
   session — the rendered file still applies at next login.

### dunst

0. Prerequisites: dunst running, `dunstctl` on your `PATH` (the
   `reload` subcommand needs a reasonably modern dunst).
1. Add `"dunst"` to `[integrations.linux] enabled` (built-in).
2. Point dunst at the rendered file with a drop-in symlink — dunst
   reads `dunstrc.d/*.conf` drop-ins on top of `~/.config/dunst/dunstrc`:

   ```sh
   mkdir -p ~/.config/dunst/dunstrc.d
   ln -s ~/.cache/wal/dunstrc ~/.config/dunst/dunstrc.d/99-kwall.conf
   ```

   Note: do **not** `include` the rendered file from your `dunstrc` —
   the shipped `dunstrc` template is a set of `[urgency_*]` sections,
   meant to be loaded as a drop-in like this.
3. Change wallpaper with kwall. The leaf runs `dunstctl reload`;
   success is silent. If `dunstctl` is missing or the reload fails,
   the leaf warns but exits 0 — the rendered colours apply at next
   dunst start. (Never signal dunst to reload: `SIGUSR1`/`SIGUSR2`
   toggle its paused state.)

## Templates

Built-in app templates (in `assets/templates/`). Enable the integration
named in the middle column — for paired variants (dark/light, toml/yml)
enable the one your config actually uses. These render on any OS the
integration is listed for — an unused rendered file is harmless. The exact
filename also works as a direct (template-only) entry.

| File | Integration | App | Notes |
|---|---|---|---|
| `colors-alacritty.toml`, `colors-alacritty.yml` | `alacritty-toml`, `alacritty-yml` | Alacritty | Enable whichever format your Alacritty config imports |
| `colors-foot-dark.ini`, `colors-foot-light.ini` | `foot-dark`, `foot-light` | foot | Enable the variant matching your foot theme |
| `colors-fuzzel.ini` | `fuzzel` | Fuzzel | |
| `colors-hyprland.conf` | `hyprland` | Hyprland (hyprlang) | Source it from your Hyprland config for the variables; the bundle's leaf runs `hyprctl reload` for live effect |
| `kwall-hypr.lua` | `hyprland-lua` | Hyprland (Lua) | Rendered Lua table `{ active = {...}, inactive = ... }` for `dofile` from `hyprland.lua`; same reload leaf as `hyprland` |
| `colors-mako` | `mako` | Mako | |
| `colors-polybar` | `polybar` | Polybar | |
| `colors-rofi-dark.rasi`, `colors-rofi-light.rasi` | `rofi-dark`, `rofi-light` | Rofi | Enable the variant your rofi config includes |
| `colors-sway` | `sway` | Sway | `include` it in your Sway config to get the `$color*` variables; the bundle's leaf runs `swaymsg reload` for live effect |
| `colors-waybar.css` | `waybar` | Waybar | Import it from your Waybar stylesheet |
| `dunstrc` | `dunst` | Dunst | |

Placeholders available in these files: `{wallpaper}`, `{wallpaper_json}`,
`{checksum}`, `{alpha}`, `{alpha_dec}`, `{alpha_hex}`, and for
`background`, `foreground`, `cursor`, `color0`…`color15` the forms
`{name}`, `{name.strip}`, `{name.rgb}`, `{name.rgba}`, `{name.xrgba}`,
`{name.alpha_dec}`, `{name.alpha_hex}`. If a rendered file still contains a
placeholder after substitution (usually a typo), kwall warns and skips
writing it.

### Include snippets

Rendering only produces the file under `~/.cache/wal/`; these are the lines
to add to each app's own config so it actually reads that file (check your
app version supports include directives):

- **Alacritty** (`alacritty.toml`, top level):
  ```toml
  import = ["~/.cache/wal/colors-alacritty.toml"]
  ```
  (YAML config: `import:` list with `~/.cache/wal/colors-alacritty.yml` instead.)
- **foot** (`foot.ini`, top of file):
  ```ini
  include=~/.cache/wal/colors-foot-dark.ini
  ```
- **Fuzzel** (`fuzzel.ini`, top of file):
  ```ini
  include=~/.cache/wal/colors-fuzzel.ini
  ```
- **Hyprland** (`hyprland.conf`, before any use of the `$color*` variables;
  hyprlang configs only):
  ```conf
  source = ~/.cache/wal/colors-hyprland.conf
  ```
  **Hyprland Lua** (`hyprland.lua`): enable `hyprland-lua` and `dofile`
  the rendered table as above (see the `hyprland` leaf section) —
  `~/.cache/wal/kwall-hypr.lua`.
- **Mako** (`~/.config/mako/config`, top of file):
  ```ini
  include=~/.cache/wal/colors-mako
  ```
- **Polybar** (inside the `[colors]` section of your polybar config):
  ```ini
  include-file = ~/.cache/wal/colors-polybar
  ```
- **Rofi**: use the rendered file as the theme, e.g.
  ```sh
  rofi -theme ~/.cache/wal/colors-rofi-dark.rasi <your rofi args>
  ```
  or `@import "~/.cache/wal/colors-rofi-dark.rasi"` at the top of your own
  theme file (replace `~` with your absolute home path if your rofi build
  doesn't expand it).
- **Sway** (`~/.config/sway/config`, near the top so the variables are set
  before use):
  ```conf
  include ~/.cache/wal/colors-sway
  ```
- **Waybar** (first line of `style.css`; CSS `@import` does not expand `~`,
  so use your absolute home path):
  ```css
  @import "/home/you/.cache/wal/colors-waybar.css";
  ```
- **Dunst**: symlink the rendered file in as a drop-in (see the
  `dunst` leaf section above for why not `include`):
  ```sh
  mkdir -p ~/.config/dunst/dunstrc.d
  ln -s ~/.cache/wal/dunstrc ~/.config/dunst/dunstrc.d/99-kwall.conf
  ```

### Quickshell (no hook needed)

Quickshell needs neither a template nor a leaf: watch kwall's core
`colors.json` (always written) with a `FileView` and re-read it on
change. The plain core `colors` file (16 hex lines, `color0`…`color15`)
also works if you prefer line indices:

```qml
import Quickshell
import Quickshell.Io

ShellRoot {
    FileView {
        id: walFile
        path: Quickshell.env("HOME") + "/.cache/wal/colors"
        watchChanges: true
        onFileChanged: reload()
    }

    property var walColors: {
        let raw = walFile.text();
        if (!raw) return [];
        return raw.trim().split("\n");
    }
    property color cBg:     walColors.length > 0 ? walColors[0] : "#121212"
    property color cAccent: walColors.length > 4 ? walColors[4] : "#FFFFFF"
}
```

There is deliberately no `quickshell` integration bundle: the watcher
lives in the user's own config, and an empty bundle in `kwall hooks`
would imply kwall does something it doesn't. Verify live reload by
changing the wallpaper twice — kwall rewrites outputs atomically.

## Adding a new integration (checklist)

For a future hook leaf (especially Linux ones), an integration is only
complete when all of these are covered here:

1. **Template** (if the app reads a wal file): file in `assets/templates/`,
   listed in the table above.
2. **Hook leaf** (if the app needs a live reload): file in `assets/hooks/`
   with a `# kwall-hook: name=… os=… requires=…` header, palette/dependency
   guards, and an entry in the hooks table above. (An unintegrated local
   leaf also works via a direct name entry — see "Enabling a hook leaf".)
3. **Registry entry**: one bundle in `assets/integrations.go` naming the
   template file(s) and/or hook, so a single config name enables both.
4. **App-config snippet**: the exact lines the user adds to the app's own
   config (include/import of the rendered file, daemon/setting prerequisites).
5. **Config entry**: the integration name, with the correct OS section.
6. **Verified**: wallpaper change observed to apply in the app; missing
   prerequisite (daemon down, colours disabled) observed to skip cleanly.

Compositor/app selection is always the user's explicit config list — leaves
must never probe the session (no `SWAYSOCK`, `HYPRLAND_INSTANCE_SIGNATURE`,
`XDG_CURRENT_DESKTOP`, …) to decide whether to run.

---

# Reference (the nitty-gritty)

Everything here is the detailed companion to the short main `README.md`.

## Configuration reference

Optional file: `~/.config/kwall/config.toml`. On the first run that loads
configuration, kwall creates the config directory layout if missing:
`~/.config/kwall/`, `~/.config/kwall/hooks/`, `~/.config/wal/templates/`,
and a commented starter `config.toml`. Existing files are never
overwritten; failures here (e.g. a read-only declarative config) only
warn — kwall runs on built-in defaults without them.

Precedence: CLI flags > env vars > config file > defaults.
`XDG_CONFIG_HOME`, `XDG_CACHE_HOME`, and `XDG_STATE_HOME` are honoured
if set to absolute paths.

| Path | Default |
|---|---|
| Config file | `~/.config/kwall/config.toml` |
| Local hook overrides | `~/.config/kwall/hooks/<name>.sh` |
| Local template overrides | `~/.config/wal/templates/<filename>` |
| Colour cache (`wal` outputs) | `~/.cache/wal/` |
| Extracted built-in hooks | `~/.cache/kwall/hooks/<name>.sh` |
| Thumbnail cache | `~/.cache/kwall/thumbs/` |
| Last wallpaper | `~/.local/state/kwall/current` |

### Keys

- `[wallpaper] dir` — wallpaper directory (default `~/Pictures/Wallpapers`).
- `[wallpaper] backend` — `auto` (default), `plist`/`macos` (macOS 14+),
  `osascript` (macOS ≤13), `wallpaper` (active Space only), `awww`/`swww` (Linux).
- `[wallpaper] allow_gifs` (default `false`) enables GIFs for the picker,
  `set`, `random` and `cache` with awww/swww (including Linux `auto`).
  Thumbnails and colours use the first frame. The backend receives the
  original GIF for playback. MP4 files remain unsupported.
- `[colors] enabled` (default `true`), `mode` (`dark` default | `light` |
  `auto`), `saturation` / `contrast` (multipliers ≥ 0, default `1.0`),
  `alpha` (background opacity 0..100, default `100`), `kitty_reload`
  (default `true`: push palette live to open Kitty windows).
- `[integrations] enabled` — base integration/leaf/template names (see
  `kwall hooks`). `[cache] thumb_size` (default `1000`), `auto_prune`
  (default `true`).

Per-OS list semantics, for `integrations.enabled`:

- If the OS-specific key (`[integrations.darwin]` / `[integrations.linux]`)
  is **present** (even as an empty list), it fully overrides the base
  list on that OS.
- If absent, the base list applies.
- Unknown OS sections (e.g. `[integrations.macos]`) warn at startup and
  are ignored — sections must be spelled `darwin` or `linux`.

Deprecated keys: `[templates] enabled`, `[reload] hooks`, and
`reload.post_hook` warn once and are ignored — merge those names into
`[integrations] enabled` (template filenames and hook names both work
as direct entries). Legacy `[reload] kitty` still applies when
`colors.kitty_reload` is absent, with a deprecation warning.

### Environment variables

| Variable | Effect |
|---|---|
| `WALLPAPER_DIR` | wallpaper directory |
| `KWALL_ALLOW_GIFS` | override `wallpaper.allow_gifs` (1/0) |
| `KWALL_BACKEND` | `auto`, `plist`/`macos`, `osascript`, `wallpaper`, `awww`/`swww` |
| `KWALL_AWWW_ARGS` | extra flags for `awww img`, e.g. `--resize fit --outputs DP-1` |
| `KWALL_COLORS=1/0` | enable/disable palette extraction (default on; `KWALL_PYWAL` is a legacy alias) |
| `KWALL_COLOR_MODE` | `dark`, `light`, or `auto` |
| `KWALL_ALPHA` | background opacity percentage 0..100 |
| `KWALL_RELOAD_KITTY=1/0` | live-push palette to open Kitty windows (default on) |
| `KWALL_THUMB_SIZE` | thumbnail longest edge in px (default `1000`) |
| `KWALL_PREVIEW_PROTOCOL` | preview renderer: `auto` (default), `kitty`, `sixel` (uses `chafa`), or `none` |
| `KWALL_UNICODE_PLACEHOLDER=0` | disable Kitty unicode placeholders in previews if they misrender |

`awww` also reads its own variables (`AWWW_TRANSITION`, etc.) as usual.

## Colours reference

On every change (when colours are enabled), kwall extracts a palette in
pure Go and always writes the core outputs to `~/.cache/wal/`:

- `colors.sh` — shell variables (`color0`…`color15`, `background`, …)
- `colors.json` — the same palette as JSON, for tools that prefer data
- `colors-kitty.conf` — Kitty colours (also carries `background_opacity`,
  controlled by `KWALL_ALPHA`), also pushed live to open windows when
  launched inside Kitty with `allow_remote_control yes` and
  `kitty_reload` enabled
- `colors` — plain pywal-style file: 16 lines (`color0`…`color15`), one
  `#rrggbb` hex per line, for line-index consumers (e.g. Quickshell
  `FileView` snippets written against pywal)
- `sequences` — pywal-compatible OSC escape sequences

For new Kitty windows to start with palette colours, add below your
other colour includes in `kitty.conf`:

```conf
include ~/.cache/wal/colors-kitty.conf
```

Template rendering semantics:

- Only enabled templates render. A local file wins over the built-in of
  the same filename; direct exact-filename entries render template-only
  (no bundle hook).
- Reserved core names (`colors.sh`, `colors.json`, `colors-kitty.conf`,
  `colors`, `sequences`) are refused with a warning — a manual template
  must never overwrite a core output.
- A rendered file still containing a placeholder (usually a typo such
  as `{color1.strp}`) is skipped with a warning. Placeholder catalogue:
  see "Templates" above.
- Kwall never deletes cached outputs: disabling an integration stops
  updates and leaves the last render in place — remove stale files from
  `~/.cache/wal/` yourself.
- Listed only for the other OS → dormant (no render, no warning).

### No built-in integration? Use the core outputs directly

If `kwall hooks` has no bundle for an app, don't stop there — and
don't invent a template. The core outputs above are always written
(whenever colours are enabled) and most apps can consume one of them
directly from their own config. Pick by how the app's config works:

- **Shell-script configs** (a bash/zsh rc or launcher that builds the
  app's settings at startup): `source ~/.cache/wal/colors.sh` and use
  `$background`, `$foreground`, `$cursor`, `$color0`…`$color15`.
  Values are `#rrggbb`; convert to the app's expected format at the
  use site (e.g. ARGB `0xff${color4#\#}` for SketchyBar-style
  `color=` arguments).
- **Apps that read structured data:** parse `colors.json`
  (`special.background`/`foreground`/`cursor`, `colors.color0`…,
  plus `alpha`, `checksum`, `wallpaper`) — e.g. `jq`, Python, or an
  in-app JSON reader.
- **Apps that watch a file:** point the watcher at `colors.json` or
  the plain `colors` file (16 `#rrggbb` lines, index = colour slot)
  and re-read on change — see the Quickshell pattern above.
- **Terminals:** `include ~/.cache/wal/colors-kitty.conf` (Kitty), or
  emit `sequences` (OSC) into the tty.

Then handle the "re-read" half explicitly, whichever the app offers:

1. **Built-in watcher** (the app notices the file change itself —
   Quickshell `FileView`, per-event plugin scripts that re-source
   `colors.sh` each run): nothing else needed.
2. **Reload command/IPC** (e.g. `--reload`, `appctl reload`): write a
   small *local* leaf at `~/.config/kwall/hooks/<name>.sh`
   (`chmod +x`, palette-ready guard, exit 0 when the app/command is
   absent) that runs it, and list `<name>` under
   `[integrations.*] enabled`. No kwall code change required.
3. **Next launch only:** if the app has no watcher or reload path,
   reading a core output at startup is still correct — colours apply
   next time it starts. Document that limitation rather than faking
   a live update (never restart/kill the app from a leaf to force one).

Never edit files in `~/.cache/wal/` (overwritten atomically on every
change, and stale copies are never pruned). If none of the core
formats fit, *then* add a template under `~/.config/wal/templates/`
(a local file overrides a built-in of the same name), enable its
filename, and follow "Adding a new integration" above to upstream it
as a bundle.

## Hook leaf contract

After the wallpaper is set and colours rendered, kwall runs each hook
leaf from the enabled integrations (per-OS resolution as above), in
listed order, sequentially:

- **Resolution:** `~/.config/kwall/hooks/<name>.sh` when that file
  exists (executed directly; shebang + executable bit required),
  otherwise the built-in leaf embedded in the binary, extracted to
  `~/.cache/kwall/hooks/<name>.sh` (rewritten only when the embedded
  copy changes) and executed the same way.
- **Arguments:** `$1` = wallpaper path; `$2` = cached thumbnail, only
  when one was generated.
- **Environment:** `$KWALL_WALLPAPER`, `$KWALL_OS` (`darwin`/`linux`),
  `$KWALL_HOOK`, `$KWALL_WAL_DIR` (the wal cache dir), and
  `$KWALL_PALETTE_READY` — `1` only when this run successfully rendered
  the core palette. `$KWALL_THUMBNAIL` mirrors `$2` (set only when a
  thumbnail was generated). Palette-dependent leaves must check
  `$KWALL_PALETTE_READY` and skip cleanly (exit 0 with a note) when it
  is `0`, rather than applying stale colours.
- **Limits:** 15-second timeout per leaf; on expiry its whole process
  group is killed. Missing, non-executable, failing, or timed-out
  leaves warn by name and never stop later hooks or fail the wallpaper
  change.

Writing your own leaf: keep it POSIX `sh`, working-directory
independent (use `$KWALL_WAL_DIR` and the `XDG_*` variables, not
relative paths), quick and idempotent, and redirect stdio if you
background anything. Exit `0` for "done" and for "prerequisite missing,
skipped"; non-zero only when the action was attempted and failed.
Don't call `kwall set`/`random` from a leaf (that recurses into the
hook list), and never probe the session to decide whether to run.

## Troubleshooting

| Symptom | Likely cause & fix |
|---|---|
| `no images found` / wallpaper directory does not exist | The directory doesn't exist or is empty, or an env var (`WALLPAPER_DIR`) points elsewhere and overrides `wallpaper.dir` — env wins. Create/populate the dir kwall actually sees (`kwall current` prints the *file* it resolved). |
| Picker previews blank, garbled, or very slow | Run inside Kitty (previews use `kitten icat`); install a thumbnailer (`sips` is built in on macOS; ImageMagick/`magick` or `ffmpeg` on Linux) and run `kwall cache`; try `KWALL_UNICODE_PLACEHOLDER=0` if previews misrender. |
| `kwall cache` fails on Linux | No thumbnailer found — install ImageMagick or ffmpeg, or skip caching (picker falls back to full-size previews). |
| Colours don't change in Kitty | The `include ~/.cache/wal/colors-kitty.conf` line is missing or another theme include comes *after* it; colours are disabled (`KWALL_COLORS=0` / `colors.enabled=false`); live push is disabled (`colors.kitty_reload=false` / `KWALL_RELOAD_KITTY=0` — new windows still pick colours up via the include); or kwall was run outside Kitty with remote control off (new windows still pick colours up via the include once you run `kwall set` once). Only the window you ran kwall from changes: separately launched kitty processes are separate instances with separate listen sockets — kwall broadcasts `set-colors` to every discovered socket (`$KITTY_LISTEN_ON`, `*kitty*` sockets in `$TMPDIR`/`$XDG_RUNTIME_DIR`, Linux abstract sockets in `/proc/net/unix`); `kitty --single-instance` avoids multiple instances entirely. |
| App colours stale after disabling an integration | By design kwall never deletes `~/.cache/wal/` files — the app keeps reading the last rendered copy. Delete the cached file (and/or its include line) yourself. |
| `integration "<name>": unknown … (skipped)` | The name matches no built-in integration and no local template/hook file. Run `kwall hooks` for built-in names, fix the typo, or remove the name. |
| `hook "<name>": … not executable … (skipped)` | `chmod +x ~/.config/kwall/hooks/<name>.sh` (only local override leaves need this; built-ins are extracted executable). |
| Hook skipped: palette not ready | Colours are disabled or palette rendering failed earlier in the same run — look for the `kwall: warning: colors: …` line above it. Palette-dependent leaves intentionally do nothing rather than apply stale colours. |
| `rex` theme file refreshes but Rex palette doesn't change | Remote Control is off or no Rex client is running — enable **Settings > General > Remote Control**, keep Rex open, or import `~/.config/rex/themes/kitty-wal` manually. |
| `jankyborders` skipped (daemon/command) | The `borders` daemon isn't running or `borders` isn't on `PATH` for the launching environment (shell profiles don't apply to GUI/cron launches). Start the daemon and ensure `which borders` succeeds in the same context you run kwall from. |
| Config changes seem ignored | Env vars override the file (`WALLPAPER_DIR`, `KWALL_COLORS`, …); OS sections must be spelled `darwin`/`linux` (not `macos`); a GUI/cron launch may see a different `XDG_CONFIG_HOME` than your shell. |
| Old `[templates]`/`[reload] hooks`/`post-hook.sh` stopped working | Removed by design: merge those names into `[integrations] enabled`; built-in leaves/templates need no local copies anymore. |

## Platform notes

- **macOS:** on macOS 14+, the default `plist` backend updates the
  wallpaper across every Space and display without Automation
  permission. With `KWALL_BACKEND=osascript` (or macOS 13 and earlier)
  macOS asks your terminal for System Events control and only the
  active Space updates.
- **Linux:** `awww` applies the wallpaper to all monitors by default;
  use `KWALL_AWWW_ARGS="--outputs DP-1"` to target one. kwall starts
  `awww-daemon` if it isn't running (add `exec-once = awww-daemon` to
  your compositor config to have it up from login); an older `swww`
  install is used automatically if `awww` isn't found. HEIC needs an
  ImageMagick build with libheif.
- Run `kwall cache` once so the first scroll through the picker is
  instant.

## Repository layout

```text
main.go                      CLI dispatch, picker rows
assets/                      built-in hook leaves + app templates (embedded), integration registry, config.example.toml, this file
internal/config/             env vars, XDG paths, per-OS config resolution, image discovery
internal/fzf/                fzf picker spawning (folder navigation, preview hookup)
internal/preview/            kitten icat previews + thumbnail cache
internal/wallpaper/          wallpaper backends, state file, hook-leaf execution
internal/colors/             palette extraction, core + integration templates, Kitty reload
```

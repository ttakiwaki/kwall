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
`$2`, and the environment variables documented in the main README
(`$KWALL_WALLPAPER`, `$KWALL_THUMBNAIL`, `$KWALL_OS`, `$KWALL_HOOK`,
`$KWALL_WAL_DIR`, `$KWALL_PALETTE_READY`). Palette-dependent leaves must
skip cleanly (exit 0) when `$KWALL_PALETTE_READY` is `0`.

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

v1 ships macOS leaves only. Linux leaves are planned later; until then,
write your own leaf under `~/.config/kwall/hooks/` and list its name under
`[integrations.linux]` — it reads the palette from `$KWALL_WAL_DIR/colors.sh`
or `$KWALL_WAL_DIR/colors.json` like the leaves below.

| Leaf | OS | What it does | Requires |
|---|---|---|---|
| `rex.sh` | macOS | Converts the kwall palette to a Ghostty theme (`kitty-wal`) and imports it into Rex | Rex app; `python3`; Rex **Remote Control** enabled for automatic import |
| `jankyborders.sh` | macOS | Recolours JankyBorders: gradient from `color4`/`color5` (light→dark), `color0` inactive, `order=above`, rounded, width 5.5 | `borders` on PATH with its daemon running |

### rex

0. Prerequisites: the Rex app installed, and `python3` available
   (`command -v python3`; on a fresh Mac run `xcode-select --install` if
   it's missing).
1. Add `"rex"` to `[integrations.darwin] enabled` (built-in — nothing to copy; copy `assets/hooks/rex.sh` into `~/.config/kwall/hooks/` + `chmod +x` only to customise it).
3. In Rex, enable **Settings > General > Remote Control** and keep Rex running.
4. Change wallpaper with kwall. Success is silent. If the theme file at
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
| `colors-hyprland.conf` | `hyprland` | Hyprland | Source it from your Hyprland config for the variables; live border changes need your own hook leaf (not shipped yet) |
| `colors-mako` | `mako` | Mako | |
| `colors-polybar` | `polybar` | Polybar | |
| `colors-rofi-dark.rasi`, `colors-rofi-light.rasi` | `rofi-dark`, `rofi-light` | Rofi | Enable the variant your rofi config includes |
| `colors-sway` | `sway` | Sway | `include` it in your Sway config to get the `$color*` variables |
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
  hyprlang configs only — Lua configs need their own conversion):
  ```conf
  source = ~/.cache/wal/colors-hyprland.conf
  ```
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
- **Dunst** (in `dunstrc`):
  ```ini
  include = ~/.cache/wal/dunstrc
  ```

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

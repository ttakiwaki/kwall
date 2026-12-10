# contrib — copyable hooks and templates

Everything in this directory is **source material, not installed
automatically**. The kwall binary does not embed these files and does not
search for them at runtime. You copy the individual leaves and templates you
want into your config directories, make hooks executable, and activate them
by name in `~/.config/kwall/config.toml`.

```text
contrib/
├── config.example.toml   uncommented starter config — copy to ~/.config/kwall/config.toml
├── hooks/                shell leaves, often copied to ~/.config/kwall/hooks/
├── templates/            app colour templates, copied to ~/.config/wal/templates/
└── README.md             this file
```

`contrib/` is the canonical source. Copies in your config dirs are snapshots:
to update one, re-copy from here (that overwrites local edits — keep personal
changes in your own fork of the file if you need them to survive).

## Config template

`config.example.toml` is a complete, uncommented starter config with safe
defaults (empty template/hook lists, so copying it as-is produces no
missing-file warnings). Copy and edit it instead of starting from a blank
file:

```sh
cp contrib/config.example.toml ~/.config/kwall/config.toml
```

This template is the *safe* starting point (empty lists). The main README
shows a populated example with hooks/templates already listed — only use
that shape after you've copied the corresponding leaves/templates into
place, or you'll get missing-file warnings.

Then copy in the hook leaves and/or templates you want (below) and list them
under `[reload.*] hooks` / `[templates.*] enabled`.

## Installing a hook leaf

```sh
mkdir -p ~/.config/kwall/hooks
cp contrib/hooks/<name>.sh ~/.config/kwall/hooks/
chmod +x ~/.config/kwall/hooks/<name>.sh
```

```toml
# ~/.config/kwall/config.toml
[reload.darwin]
hooks = ["<name>"]   # name only, no .sh extension; order = run order
```

Leaves are executed directly (shebang + executable bit), in listed order,
after each wallpaper change. They receive the wallpaper path as `$1`, an
optional thumbnail as `$2`, and the environment variables documented in the
main README (`$KWALL_WALLPAPER`, `$KWALL_THUMBNAIL`, `$KWALL_OS`,
`$KWALL_HOOK`, `$KWALL_WAL_DIR`, `$KWALL_PALETTE_READY`). Palette-dependent
leaves must skip cleanly (exit 0) when `$KWALL_PALETTE_READY` is `0`.

## Installing a template

```sh
mkdir -p ~/.config/wal/templates
cp contrib/templates/<filename> ~/.config/wal/templates/
```

```toml
# ~/.config/kwall/config.toml — exact filename, in the base list or the
# section for the OS the file belongs to
[templates.linux]
enabled = ["colors-waybar.css"]
```

Only listed templates are rendered (to `~/.cache/wal/<filename>` on each
colour run). A listed-but-missing file warns and is skipped; unlisted files
in the templates dir are ignored. Rendering alone does nothing — your app
config still has to include/import the rendered file from
`~/.cache/wal/`. Unlisting a template stops it updating; kwall never deletes
cached outputs, so remove stale files from `~/.cache/wal/` yourself.

## Hook leaves

v1 ships macOS leaves only. Linux leaves are planned later; until then,
write your own leaf under `~/.config/kwall/hooks/` and list it under
`[reload.linux]` — it reads the palette from `$KWALL_WAL_DIR/colors.sh` or
`$KWALL_WAL_DIR/colors.json` like the leaves below.

| Leaf | OS | What it does | Requires |
|---|---|---|---|
| `rex.sh` | macOS | Converts the kwall palette to a Ghostty theme (`kitty-wal`) and imports it into Rex | Rex app; `python3`; Rex **Remote Control** enabled for automatic import |
| `jankyborders.sh` | macOS | Recolours JankyBorders: gradient from `color4`/`color5` (light→dark), `color0` inactive, `order=above`, rounded, width 5.5 | `borders` on PATH with its daemon running |

### rex

0. Prerequisites: the Rex app installed, and `python3` available
   (`command -v python3`; on a fresh Mac run `xcode-select --install` if
   it's missing).
1. Copy `rex.sh` to `~/.config/kwall/hooks/`, `chmod +x` it.
2. Add `"rex"` to `[reload.darwin] hooks`.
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

1. Copy `jankyborders.sh` to `~/.config/kwall/hooks/`, `chmod +x` it.
2. Add `"jankyborders"` to `[reload.darwin] hooks`. Order matters if you
   combine it with other hooks: list slower/fallible leaves (e.g. `rex`)
   before it.
3. Make sure the JankyBorders daemon is running (e.g. started from your
   shell config or a launch agent; layout lives in
   `~/.config/borders/bordersrc`). If the daemon is down the hook warns and
   skips immediately instead of hanging on the `borders` client.
4. Colours come from `color4`/`color5`/`color0` in `$KWALL_WAL_DIR/colors.sh`.
   Edit your copy of the leaf if you want different source colours or layout
   options — the shipped values are: gradient top-left→bottom-right,
   `order=above`, `style=round`, `width=5.5`, `hidpi=on`.

## Templates

Copyable app templates. List the exact filenames your apps include; for
paired variants (dark/light, toml/yml) list the one your config actually
uses. These render on any OS the file is listed for — an unused rendered
file is harmless.

| File | App | Notes |
|---|---|---|
| `colors-alacritty.toml`, `colors-alacritty.yml` | Alacritty | List whichever format your Alacritty config imports |
| `colors-foot-dark.ini`, `colors-foot-light.ini` | foot | List the variant matching your foot theme |
| `colors-fuzzel.ini` | Fuzzel | |
| `colors-hyprland.conf` | Hyprland | Source it from your Hyprland config for the variables; live border changes need your own hook leaf (not shipped yet) |
| `colors-mako` | Mako | |
| `colors-polybar` | Polybar | |
| `colors-rofi-dark.rasi`, `colors-rofi-light.rasi` | Rofi | List the variant your rofi config includes |
| `colors-sway` | Sway | `include` it in your Sway config to get the `$color*` variables |
| `colors-waybar.css` | Waybar | Import it from your Waybar stylesheet |
| `dunstrc` | Dunst | |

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

1. **Template** (if the app reads a wal file): file in `contrib/templates/`,
   listed in the table above.
2. **Hook leaf** (if the app needs a live reload): file in `contrib/hooks/`
   with a `# kwall-hook: name=… os=… requires=…` header, palette/dependency
   guards, and an entry in the hooks table above.
3. **App-config snippet**: the exact lines the user adds to the app's own
   config (include/import of the rendered file, daemon/setting prerequisites).
4. **Config entries**: template filename(s) and hook name, with the correct
   OS section.
5. **Verified**: wallpaper change observed to apply in the app; missing
   prerequisite (daemon down, colours disabled) observed to skip cleanly.

Compositor/app selection is always the user's explicit config list — leaves
must never probe the session (no `SWAYSOCK`, `HYPRLAND_INSTANCE_SIGNATURE`,
`XDG_CURRENT_DESKTOP`, …) to decide whether to run.

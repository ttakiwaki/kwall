# kwall

Kitty Wallpaper Switcher: pick a wallpaper from the terminal with `fzf` and a
live, high-resolution image preview rendered by `kitten icat`. Works on
**macOS** and on **Linux (Wayland / Hyprland)**, with built-in **colour extraction**
so your terminal colours follow the wallpaper with no external dependencies.

## Requirements

Both platforms: [Kitty](https://sw.kovidgoyal.net/kitty/), `fzf`, Go 1.22+ to build.

| | macOS | Linux (Hyprland / Wayland) |
|---|---|---|
| Sets the wallpaper with | `plutil` + `osascript` (built in) | [`awww`](https://codeberg.org/LGFae/awww) (formerly `swww`) |
| Thumbnails with | `sips` (built in) | ImageMagick (`magick` / `convert`) or `ffmpeg` |
| Install | `brew install fzf` | e.g. `pacman -S awww fzf kitty imagemagick` |

On Linux kwall starts `awww-daemon` for you if it isn't running. To have it up
from login, add `exec-once = awww-daemon` to `hyprland.conf`. An older `swww`
install is used automatically if `awww` isn't found.

Without a thumbnail tool kwall still works, but previews use the full-size
originals, so scrolling through big images is slower.

## Install

```sh
make install          # builds and copies kwall to ~/.local/bin
```

Cross-build with `make build-mac` or `make build-linux` (outputs to `dist/`).

## First-time setup

**1. Put `~/.local/bin` on your PATH.** If `kwall` gives "command not found"
after installing, that folder isn't on your PATH yet. In zsh:

```zsh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

On Hyprland, also put that `export` line in `~/.zprofile` so programs launched
outside a shell see it too.

**2. Point kwall at your wallpapers.** The default is `~/Pictures/Wallpapers`.
For another folder, set `WALLPAPER_DIR` (example path):

```zsh
echo 'export WALLPAPER_DIR="$HOME/Downloads/Wallpapers"' >> ~/.zshrc
source ~/.zshrc
```

On Hyprland, add this to `~/.config/hypr/hyprland.conf` and reload Hyprland (or
log out and in), so keybinds and other launchers get it too:

```
env = WALLPAPER_DIR,/home/you/Downloads/Wallpapers
```

**3. Check the tools are installed:**

```sh
which awww fzf kitten magick      # Linux
which fzf kitten                  # macOS
```

Then run `kwall cache` once, and `kwall` to pick a wallpaper.

## Usage

| Command | What it does |
|---|---|
| `kwall` | fzf picker with folder browsing and a 65% right-hand image preview; Enter applies the wallpaper |
| `kwall set <path>` | set a specific image (absolute, relative to cwd, or relative to the wallpaper dir) |
| `kwall random` | set a random wallpaper (avoids the current one when possible) |
| `kwall current` | print the current wallpaper path, with an inline preview in Kitty |
| `kwall cache` | pre-generate thumbnails for every image using 8 workers |
| `kwall preview <rel-path>` | internal, called by fzf for the preview pane |

Supported formats: `.jpg .jpeg .png .webp .heic`. Hidden files and folders are skipped.
The root shows its images first and folders below them; opening a folder (`Enter`
or `l`) lists its images and subfolders without flattening them into the parent
view. Use `../` or `h` to go up. Nerd Font icons mark images and folders, and
both the icons and header use ANSI colours from your terminal palette.

Picker keys: `j`/`k` move, `g`/`G` jump to the top/bottom, `Enter`/`l` open,
`h` go up, `/` start a search (typing alone does not), `q` or `Esc` quit.
(HEIC on Linux needs an ImageMagick build with libheif.)

## Configuration

| Setting | Default |
|---|---|
| `WALLPAPER_DIR` | `~/Pictures/Wallpapers` |
| Config file | `~/.config/kwall/config.toml` (optional) |
| Thumbnail cache | `~/.cache/kwall/thumbs/` |
| Colour cache | `~/.cache/wal/` |
| Last wallpaper | `~/.local/state/kwall/current` |
| Post-hook | `~/.config/kwall/post-hook.sh` |

`XDG_CONFIG_HOME`, `XDG_CACHE_HOME` and `XDG_STATE_HOME` are honoured if set.

| Environment variable | Effect |
|---|---|
| `KWALL_BACKEND` | `plist` (macOS 14+ default, updates every Space), `osascript` (macOS 13 and earlier, active Space only), `awww` (Linux default) or `wallpaper` (the macOS `wallpaper` CLI, active Space only) |
| `KWALL_AWWW_ARGS` | extra flags for `awww img`, e.g. `--resize fit --outputs DP-1` |
| `KWALL_COLORS=1/0` | enable/disable built-in colour extraction after every change (default on) |
| `KWALL_COLOR_MODE` | `dark` (default), `light`, or `auto` |
| `KWALL_ALPHA` | background opacity percentage `0..100` (default `100`) |
| `KWALL_RELOAD_KITTY=1/0` | push colours to open Kitty windows via `kitten @ set-colors` (default on) |
| `KWALL_THUMB_SIZE` | thumbnail longest edge in px (default `1000`) |
| `KWALL_UNICODE_PLACEHOLDER=0` | disable Kitty's Unicode placeholder mode in previews if they misrender |

awww also reads its own variables, so transitions can be set the usual way:
`AWWW_TRANSITION=fade`, `AWWW_TRANSITION_DURATION=1`, `AWWW_TRANSITION_FPS=60`.

## Colours

`kwall` extracts a 16-colour palette from the cached thumbnail in pure Go (no
external tools required) and writes `colors.sh`, `colors.json`, and
`colors-kitty.conf` to `~/.cache/wal/` (plus any user templates in
`~/.config/wal/templates/`). If you launch `kwall` inside Kitty with
`allow_remote_control yes`, the colours are also pushed into every open Kitty
window.

For new Kitty windows to start with the wallpaper colours, add this **below**
your other colour/theme includes in `kitty.conf`:

```
include ~/.cache/wal/colors-kitty.conf
```

The generated Kitty file includes `background_opacity` (controlled by
`KWALL_ALPHA`, default `100`), so keep your own opacity setting afterwards or
set `KWALL_ALPHA=85`.

To turn colour extraction off, set `KWALL_COLORS=0` (or `colors.enabled = false`
in `~/.config/kwall/config.toml`).

## Post-hook

If an executable `post-hook.sh` exists in the config dir, it runs after each
change (after colour extraction, if enabled) with the wallpaper path as `$1`
(also in `$KWALL_WALLPAPER`) and a small cached JPEG thumbnail as `$2` (also in
`$KWALL_THUMBNAIL`). Handy for reloading a bar or notifying other tools:

```sh
#!/bin/sh
# ~/.config/kwall/post-hook.sh  (chmod +x)
pkill -SIGUSR2 waybar      # Hyprland example: reload waybar with the new colours
```

## Hyprland window border colours

`kwall` writes its extracted colours to `~/.cache/wal/colors.sh`; the post-hook
below reads them and gives them to Hyprland. Not tested on every setup, so check
the notes at the end if the borders don't change.

**1. Create the hook** (merge it into your existing hook if you have one):

```sh
#!/bin/sh
# ~/.config/kwall/post-hook.sh  (chmod +x)
. "$HOME/.cache/wal/colors.sh"

a1=${color4#\#}        # active border, first colour
a2=${color5#\#}        # active border, second colour
inactive=${color0#\#}

# Saved so the colours survive a Hyprland restart (read by your Hyprland config)
cat > "$HOME/.cache/wal/kwall-hypr.lua" <<EOT
return {
  active = { "rgba(${a1}ee)", "rgba(${a2}ee)" },
  inactive = "rgba(${inactive}aa)",
}
EOT

# Applies them to the running session immediately (Lua config: use eval, not keyword)
hyprctl eval "hl.config({ general = { col = { active_border = { colors = { \"rgba(${a1}ee)\", \"rgba(${a2}ee)\" }, angle = 45 }, inactive_border = \"rgba(${inactive}aa)\" } } })" >/dev/null
```

**2. Load the saved colours in your Hyprland config.**

*Lua config (`hyprland.lua`).* Put this above your `general` settings:

```lua
-- Colours from kwall; falls back to these if the file doesn't exist yet
local ok, wal = pcall(dofile, os.getenv("HOME") .. "/.cache/wal/kwall-hypr.lua")
local active   = ok and wal.active   or { "rgba(157, 206, 223, 1)", "rgba(35, 95, 168, 1)" }
local inactive = ok and wal.inactive or "rgba(595959aa)"
```

then use them in the `general` block:

```lua
col = {
    active_border   = { colors = active, angle = 45 },
    inactive_border = inactive,
},
```

*Classic hyprlang config (`hyprland.conf`).* `hyprctl eval` only exists for Lua
configs, so replace the last command in the hook with these two lines, make the
hook write `general { col.active_border = ... col.inactive_border = ... }` to
`~/.cache/wal/kwall-hypr.conf` instead of the `.lua` file, and `source` it
after your `general` block:

```sh
hyprctl keyword general:col.active_border "rgba(${a1}ee) rgba(${a2}ee) 45deg" >/dev/null
hyprctl keyword general:col.inactive_border "rgba(${inactive}aa)" >/dev/null
```

```
source = ~/.cache/wal/kwall-hypr.conf
```

Run `kwall` once before reloading Hyprland so the file exists.

**Notes**

- `color4` / `color5` are two of the 16 extracted colours (`color0`..`color15`); change
  the numbers to taste.
- If `dofile` is unavailable in Hyprland's Lua environment, the `pcall` falls
  back to the default colours: live changes still work, but reset when
  Hyprland restarts.
- To test the live part by hand:
  `hyprctl eval 'hl.config({ general = { col = { inactive_border = "rgba(ff0000ff)" } } })'`
  should give you a red inactive border.

## Platform notes

- **macOS:** on macOS 14+, the default `plist` backend updates
  `~/Library/Application Support/com.apple.wallpaper/Store/Index.plist` and
  restarts `WallpaperAgent` so the wallpaper changes across **every macOS Space**
  and display without needing System Events Automation permission. If you use
  `KWALL_BACKEND=osascript` (or macOS 13 and earlier), macOS will ask whether
  your terminal may control **System Events** (System Settings > Privacy &
  Security > Automation) and only updates the active Space.
- **Linux:** `awww` applies the wallpaper to all monitors by default. Use
  `KWALL_AWWW_ARGS="--outputs DP-1"` to target one.
- Run `kwall cache` once so the first scroll through the picker is instant.

## Layout

```
main.go                     CLI dispatch
internal/config/            env vars, XDG paths, image + folder discovery
internal/fzf/               spawns fzf with folder navigation, vim keys and --preview="kwall preview {}"
internal/preview/           kitten icat + thumbnail cache (sips / ImageMagick / ffmpeg)
internal/wallpaper/         backends (plist, osascript, awww), state file, post-hook
internal/colors/            Go palette extraction, template rendering, Kitty reload
```

# kwall

Kitty wallpaper switcher for macOS and Linux (Wayland). Browse wallpapers
in the terminal with `fzf`, preview them live with `kitten icat`, and let
your terminal colours follow the wallpaper — palette extraction is built
in, pure Go, no external colour tools.

App integrations (colour templates and live-reload hooks) are built into
the binary. You enable them by name — run `kwall hooks` to see what's
available. Kwall never auto-detects your compositor: the integrations you
list are the integrations that run.

## Install

Needs Kitty and `fzf`. Linux also needs `awww` and a thumbnailer
(ImageMagick or `ffmpeg`); macOS uses built-in `sips`/`plutil`. Building
from source needs Go 1.22+.

```nix
# flake input, then e.g. in Home Manager:
inputs.kwall.url = "github:ttakiwaki/kwall";
home.packages = [ inputs.kwall.packages.${pkgs.stdenv.hostPlatform.system}.default ];
```

```sh
make install   # manual install to ~/.local/bin (keep it on your PATH)
```

## Quick start

```sh
mkdir -p ~/Pictures/Wallpapers   # put some images in there
kwall                            # browse and pick one
kwall set ~/Pictures/Wallpapers/photo.jpg
kwall random                     # or let it choose
```

## Commands

| Command | What it does |
|---|---|
| `kwall` | fzf picker with live preview |
| `kwall set <path>` | set a specific image |
| `kwall random` | set a random wallpaper |
| `kwall current` | show the current wallpaper |
| `kwall hooks` | list built-in integrations and local overrides |
| `kwall cache [--prune]` | pre-generate thumbnails |
| `kwall version` | print the version |

Formats: `.jpg .jpeg .png .webp .heic`. On Linux, set `allow_gifs = true`
under `[wallpaper]` to include animated GIFs with awww or swww. Previews
use the first frame. MP4s stay hidden.

Picker keys: `j`/`k` move,
`Enter`/`l` open, `h` up, `/` search, `q` quit.

## Configuration

Optional file: `~/.config/kwall/config.toml` (env vars override it).
Copy the starter config to get started:

```sh
cp assets/config.example.toml ~/.config/kwall/config.toml
```

```toml
[wallpaper]
dir = "~/Pictures/Wallpapers"
allow_gifs = false

[colors]
enabled = true
mode = "dark"        # dark | light | auto
alpha = 100          # background opacity 0..100
kitty_reload = true  # push colours to open Kitty windows live

[integrations]
enabled = []         # see 'kwall hooks'

[integrations.darwin]
enabled = ["rex", "jankyborders"]

[integrations.linux]
enabled = ["waybar", "sway"]
```

Per-OS lists: if `[integrations.darwin]` exists on a Mac it *replaces*
the base list (even if empty); otherwise the base list applies. Same
idea on Linux.

Useful env vars: `WALLPAPER_DIR`, `KWALL_BACKEND`, `KWALL_COLORS=0`,
`KWALL_COLOR_MODE`, `KWALL_ALPHA`, `KWALL_RELOAD_KITTY=0`,
`KWALL_THUMB_SIZE`, `KWALL_AWWW_ARGS`. Full details:
[`assets/README.md`](assets/README.md#configuration-reference).

## Colours and integrations

Every wallpaper change writes the core palette to `~/.cache/wal/`
(`colors.sh`, `colors.json`, `colors-kitty.conf`, `colors`, `sequences`).
For new Kitty windows to start with those colours, add this to
`kitty.conf`:

```conf
include ~/.cache/wal/colors-kitty.conf
```

Each name in `[integrations]` enables a built-in bundle — its template
renders into `~/.cache/wal/` and its hook, if any, runs after the change
(for example `waybar` renders its CSS; `rex` recolours the Rex app).
A same-named file in `~/.config/kwall/hooks/` or
`~/.config/wal/templates/` overrides the built-in copy, and you can also
list your own leaf/template names directly. Per-app setup (what to add
to Waybar, Hyprland, foot, …) is in
[`assets/README.md`](assets/README.md).

> Migrating: the old `[templates]` / `[reload] hooks` sections are gone
> (they warn and are ignored). Merge those names into `[integrations]`
> and delete any copied built-in leaves/templates — the binary has them.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `no images found` | The wallpaper dir is missing/empty, or `WALLPAPER_DIR` points elsewhere (env wins over config). |
| Previews blank or slow | Run inside Kitty; install a thumbnailer and run `kwall cache`; try `KWALL_UNICODE_PLACEHOLDER=0`. |
| Colours don't change in Kitty | Check the `include` line above, `colors.enabled`, `colors.kitty_reload`, and Kitty remote control. |
| App colours stale after disabling | Kwall never deletes `~/.cache/wal/` files — remove the stale one yourself. |
| `integration "<name>": unknown` | Typo, or no such built-in/local file — `kwall hooks` lists the names. |
| Config changes ignored | Env vars override the file; OS sections must be spelled `darwin`/`linux`. |

More: [`assets/README.md`](assets/README.md#troubleshooting).

## Platform notes

- **macOS:** `plist` backend (default, macOS 14+) updates every Space;
  `KWALL_BACKEND=osascript` works on macOS ≤13 but only the active Space.
- **Linux:** `awww` applies to all monitors unless
  `KWALL_AWWW_ARGS="--outputs DP-1"` narrows it; kwall starts
  `awww-daemon` if needed. HEIC needs ImageMagick with libheif.

Code layout: `main.go` (CLI), `internal/` (config, picker, preview,
wallpaper, colours), `assets/` (built-in leaves/templates, registry,
docs). See `LICENSE`.

Full reference — every config key, env var, hook contract, placeholder,
and troubleshooting row: [`assets/README.md`](assets/README.md).

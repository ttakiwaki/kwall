# kwall

Kitty wallpaper switcher for macOS and Linux (Wayland): browse wallpapers in
the terminal with `fzf`, preview them live at full resolution with
`kitten icat`, and let your terminal colours follow the wallpaper via
built-in palette extraction — no external colour tools required.

The binary itself stays small and focused: it sets the wallpaper, extracts a
16-colour palette, and always writes the core palette outputs. App-specific
integrations (an app's colour template and/or a live-reload hook leaf) are
**built into the binary** and selected by name in
`~/.config/kwall/config.toml` — run `kwall hooks` to list them. A same-named
file you place in `~/.config/kwall/hooks/` or `~/.config/wal/templates/`
overrides the built-in copy. Kwall never auto-detects your compositor or
desktop session: the integrations you list are the integrations that run.

## Requirements

Both platforms: [Kitty](https://sw.kovidgoyal.net/kitty/) and `fzf`.
Building from source needs Go 1.22+.

| | macOS | Linux (Wayland) |
|---|---|---|
| Sets the wallpaper with | `plutil` + `osascript` (built in) | [`awww`](https://codeberg.org/LGFae/awww) (formerly `swww`) |
| Thumbnails with | `sips` (built in) | ImageMagick (`magick` / `convert`) or `ffmpeg` |
| Install the tools with | `brew install fzf` | e.g. `pacman -S awww fzf kitty imagemagick` |

On Linux kwall starts `awww-daemon` for you if it isn't running; to have it up
from login, add `exec-once = awww-daemon` to your compositor config. An older
`swww` install is used automatically if `awww` isn't found. Without a
thumbnail tool kwall still works, but previews use full-size originals and
scrolling through large images is slower.

## Install

```sh
make install          # builds and copies kwall to ~/.local/bin
make build-mac        # cross-build macOS binaries into dist/
make build-linux      # cross-build Linux binaries into dist/
```

A Nix flake package is also provided (`packages.<system>.default` in
`flake.nix`). As a flake input:

```nix
inputs.kwall.url = "github:ttakiwaki/kwall";
# then e.g. in a Home Manager config:
# home.packages = [ inputs.kwall.packages.${pkgs.stdenv.hostPlatform.system}.default ];
```

## First-time setup

**1. Put `~/.local/bin` on your PATH** (skip if you installed via Nix):

```zsh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

**2. Create your wallpaper directory and point kwall at it.** The default is
`~/Pictures/Wallpapers` — create it (or your chosen folder) and put at least
one supported image in it:

```zsh
mkdir -p ~/Pictures/Wallpapers   # or your preferred folder
```

Then either export `WALLPAPER_DIR` in your shell profile or set
`wallpaper.dir` in `~/.config/kwall/config.toml` (see
[Configuration](#configuration); remember env vars override the config file):

```zsh
echo 'export WALLPAPER_DIR="$HOME/Downloads/Wallpapers"' >> ~/.zshrc
source ~/.zshrc
```

**3. Check the tools are installed:**

```sh
which fzf kitten                          # macOS
which awww fzf kitten magick              # Linux (or ffmpeg instead of magick)
```

**4. Verify with a specific image** (non-interactive smoke test):

```sh
kwall set ~/Pictures/Wallpapers/<some-image>.jpg
kwall current        # prints that path
ls ~/.cache/wal/colors.sh   # palette was rendered
```

**5. Warm the thumbnail cache** (optional; needs `sips` on macOS or
ImageMagick/ffmpeg on Linux — without a thumbnailer the picker still works,
just slower):

```sh
kwall cache
kwall                # interactive picker
```

## Usage

| Command | What it does |
|---|---|
| `kwall` | fzf picker with folder browsing and a 65% right-hand image preview; Enter applies the wallpaper |
| `kwall set <path>` | set a specific image (absolute, relative to cwd, or relative to the wallpaper dir) |
| `kwall random` | set a random wallpaper (avoids the current one when possible) |
| `kwall current` | print the current wallpaper path, with an inline preview in Kitty |
| `kwall hooks` | list built-in integrations and any local override files |
| `kwall cache [--prune]` | pre-generate thumbnails (`--prune` also removes stale cache entries) |
| `kwall version` | print the version |
| `kwall preview <rel-path>` | internal, called by fzf for the preview pane |

Supported formats: `.jpg .jpeg .png .webp .heic`. Hidden files and folders
are skipped. The root shows its images first and folders below them; opening
a folder (`Enter` or `l`) lists its images and subfolders without flattening
them into the parent view. Use `../` or `h` to go up; Nerd Font icons mark
images and folders.

Picker keys: `j`/`k` move, `g`/`G` jump to top/bottom, `Enter`/`l` open,
`h` go up, `/` start a search (typing alone does not), `q` or `Esc` quit.

## Configuration

Optional file: `~/.config/kwall/config.toml`. On the first run that loads
configuration, kwall creates the config directory layout for you if missing:
`~/.config/kwall/`, `~/.config/kwall/hooks/`, `~/.config/wal/templates/`, and
a commented starter `config.toml`. Existing files are never overwritten, and
failures here (e.g. a read-only declarative config) only warn — kwall runs on
defaults without them. Precedence is
env vars > config file > defaults. `XDG_CONFIG_HOME`, `XDG_CACHE_HOME`, and
`XDG_STATE_HOME` are honoured if set.

| Path | Default |
|---|---|
| Config file | `~/.config/kwall/config.toml` |
| Local hook overrides | `~/.config/kwall/hooks/<name>.sh` (optional; built-ins embedded) |
| Local template overrides | `~/.config/wal/templates/<filename>` (optional; built-ins embedded) |
| Colour cache (`wal` outputs) | `~/.cache/wal/` |
| Thumbnail cache | `~/.cache/kwall/thumbs/` |
| Last wallpaper | `~/.local/state/kwall/current` |

A full example — note the per-OS sections (`darwin` = macOS, `linux`), which
let one config file carry both machine builds. A copyable version of this
file lives at [`assets/config.example.toml`](assets/config.example.toml):

```toml
[wallpaper]
dir = "~/Pictures/Wallpapers"
backend = "auto"

[colors]
enabled = true
mode = "dark"          # dark | light | auto
saturation = 1.0       # colour saturation multiplier (>= 0)
contrast = 1.0         # contrast multiplier (>= 0)
alpha = 100            # background opacity 0..100
kitty_reload = true    # push palette to open Kitty windows live

[integrations]
enabled = []           # base integration names (see 'kwall hooks')

[integrations.darwin]
enabled = ["rex", "jankyborders"]

[integrations.linux]
enabled = ["waybar", "sway"]

[cache]
thumb_size = 1000
auto_prune = true
```

> Built-in integrations (`rex`, `jankyborders`, `waybar`, …) need no files
> copied anywhere — listing the name is the whole install (run
> `kwall hooks` for the full list). For a no-warning starting point, copy
> `assets/config.example.toml` instead (empty lists) and add names as you
> enable each piece.

Per-OS list semantics, for `integrations.enabled`:

- If the OS-specific key is **present** (even as an empty list), it fully
  overrides the base list on that OS.
- If absent, the base list applies.
- Unknown OS sections (e.g. `[integrations.macos]`) warn at startup and are
  ignored — sections must be spelled `darwin` or `linux`.

Environment variables:

| Variable | Effect |
|---|---|
| `WALLPAPER_DIR` | wallpaper directory |
| `KWALL_BACKEND` | `auto`, `plist`/`macos` (macOS 14+), `osascript` (macOS ≤13), `wallpaper` (active Space only), `awww`/`swww` (Linux) |
| `KWALL_AWWW_ARGS` | extra flags for `awww img`, e.g. `--resize fit --outputs DP-1` |
| `KWALL_COLORS=1/0` | enable/disable palette extraction (default on) |
| `KWALL_COLOR_MODE` | `dark`, `light`, or `auto` |
| `KWALL_ALPHA` | background opacity percentage 0..100 |
| `KWALL_RELOAD_KITTY=1/0` | live-push palette to open Kitty windows (default on) |
| `KWALL_THUMB_SIZE` | thumbnail longest edge in px (default 1000) |
| `KWALL_UNICODE_PLACEHOLDER=0` | disable Kitty unicode placeholders in previews if they misrender |

`awww` also reads its own variables (`AWWW_TRANSITION`, etc.) as usual.

## Colours

On every change (when colours are enabled), kwall extracts a palette in pure
Go and always writes the core outputs to `~/.cache/wal/`:

- `colors.sh` — shell variables (`color0`…`color15`, `background`, …)
- `colors.json` — the same palette as JSON, for tools that prefer data
- `colors-kitty.conf` — Kitty colours, also pushed live to open windows when
  launched inside Kitty with `allow_remote_control yes`
- `sequences` — pywal-compatible OSC escape sequences

For new Kitty windows to start with palette colours, add below your other
colour includes in `kitty.conf`:

```conf
include ~/.cache/wal/colors-kitty.conf
```

(the file also carries `background_opacity`, controlled by `KWALL_ALPHA`).

### App templates

Per-app templates are **built into the binary** (in `assets/templates/`).
Enable them by integration name — `waybar` renders `colors-waybar.css`,
`foot-dark` renders `colors-foot-dark.ini`, and so on (see `kwall hooks`) —
under `[integrations] enabled` or the per-OS section. To customise a
template, place your edited copy at `~/.config/wal/templates/<filename>`;
the local file wins over the built-in. You can also enable a template
directly by its exact filename (e.g. `"colors-waybar.css"`) without its
bundle's hook. Only enabled templates render:

- enabled but with no local or built-in file → warning once per run, skipped,
  everything else proceeds;
- present but not enabled → ignored;
- enabled only for the other OS → dormant (no render, no warning);
- disabling stops updates but kwall never deletes cached files — remove the
  stale output from `~/.cache/wal/` yourself if you want it gone.

Exact include/import lines for each app's own config are in
[`assets/README.md`](assets/README.md). Rendering alone changes nothing
until the app config references the rendered file.

Template files are text with placeholders: `{wallpaper}`, `{wallpaper_json}`,
`{checksum}`, `{alpha}`, `{alpha_dec}`, `{alpha_hex}`, and for each of
`background`, `foreground`, `cursor`, `color0`…`color15` the forms
`{name}`, `{name.strip}`, `{name.rgb}`, `{name.rgba}`, `{name.xrgba}`,
`{name.alpha_dec}`, `{name.alpha_hex}`.

## Hooks

After the wallpaper is set and colours rendered, kwall runs each hook leaf
from the enabled integrations (resolved per-OS as above), in listed order:

- Leaf resolution: `~/.config/kwall/hooks/<name>.sh` when that file exists
  (executed directly; shebang + executable bit required), otherwise the
  built-in leaf embedded in the binary, extracted to
  `~/.cache/kwall/hooks/<name>.sh` and executed the same way.
- Arguments: `$1` = wallpaper path, `$2` = cached thumbnail (only when one
  was generated).
- Environment: `$KWALL_WALLPAPER`, `$KWALL_OS` (`darwin`/`linux`),
  `$KWALL_HOOK`, `$KWALL_WAL_DIR` (the wal cache dir), and
  `$KWALL_PALETTE_READY` — `1` only when this run successfully rendered
  the core palette. `$KWALL_THUMBNAIL` is set only when a thumbnail was
  generated (the same condition as `$2`). Palette-dependent leaves should
  check it and skip cleanly (exit 0 with a note) when it is `0`, rather
  than applying stale colours.
- Each leaf gets a 15-second timeout; on expiry its whole process group is
  killed. Missing, non-executable, failing, or timed-out leaves warn by name
  and never stop later hooks or fail the wallpaper change.

Ready-made macOS leaves (`rex`, `jankyborders`) are built in — just list
them under `[integrations.darwin]`. Setup details and prerequisites for each
are in [`assets/README.md`](assets/README.md). No Linux leaves ship yet —
write your own leaf that reads `$KWALL_WAL_DIR/colors.sh` or `colors.json`,
drop it at `~/.config/kwall/hooks/<name>.sh` (with `chmod +x`), and list
`<name>` under `[integrations.linux]`; which compositor hook you list is
entirely your choice.

Writing your own leaf: keep it POSIX `sh`, working-directory independent
(use `$KWALL_WAL_DIR` and the `XDG_*` variables, not relative paths), quick
and idempotent, and redirect stdio if you background anything. Exit `0` for
"done" and for "prerequisite missing, skipped"; non-zero only when the
action was attempted and failed. Don't call `kwall set`/`random` from a leaf
(that would recurse into the hook list).

> **Upgrading:** the old `[templates] enabled` / `[reload] hooks` sections
> (and the even older single-script `post-hook.sh`) no longer exist — those
> keys warn and are ignored. Merge the names you had there into
> `[integrations] enabled` (template filenames and hook names both work as
> direct entries), delete any copied leaves/templates you no longer need to
> customise, and the built-ins take over.

## Troubleshooting

| Symptom | Likely cause & fix |
|---|---|
| `no images found` / wallpaper directory does not exist | The directory doesn't exist or is empty, or an env var (`WALLPAPER_DIR`) points elsewhere and overrides `wallpaper.dir` — env wins. Create/populate the dir kwall actually sees (`kwall current` prints the *file* it resolved). |
| Picker previews blank, garbled, or very slow | Run inside Kitty (previews use `kitten icat`); install a thumbnailer (`sips` is built in on macOS; ImageMagick/`magick` or `ffmpeg` on Linux) and run `kwall cache`; try `KWALL_UNICODE_PLACEHOLDER=0` if previews misrender. |
| `kwall cache` fails on Linux | No thumbnailer found — install ImageMagick or ffmpeg, or skip caching (picker falls back to full-size previews). |
| Colours don't change in Kitty | The `include ~/.cache/wal/colors-kitty.conf` line is missing or another theme include comes *after* it; colours are disabled (`KWALL_COLORS=0` / `colors.enabled=false`); live push is disabled (`colors.kitty_reload=false` / `KWALL_RELOAD_KITTY=0` — new windows still pick colours up via the include); or kwall was run outside Kitty with remote control off (new windows still pick colours up via the include once you run `kwall set` once). |
| App colours stale after disabling an integration | By design kwall never deletes `~/.cache/wal/` files — the app keeps reading the last rendered copy. Delete the cached file (and/or its include line) yourself. |
| `integration "<name>": unknown … (skipped)` | The name matches no built-in integration and no local template/hook file. Run `kwall hooks` for built-in names, fix the typo, or remove the name. |
| `hook "<name>": … not executable … (skipped)` | `chmod +x ~/.config/kwall/hooks/<name>.sh` (only local override leaves need this; built-ins are extracted executable). |
| Hook skipped: palette not ready | Colours are disabled or palette rendering failed earlier in the same run — look for the `kwall: warning: colors: …` line above it. Palette-dependent leaves intentionally do nothing rather than apply stale colours. |
| `rex` theme file refreshes but Rex palette doesn't change | Remote Control is off or no Rex client is running — enable **Settings > General > Remote Control**, keep Rex open, or import `~/.config/rex/themes/kitty-wal` manually. |
| `jankyborders` skipped (daemon/command) | The `borders` daemon isn't running or `borders` isn't on `PATH` for the launching environment (shell profiles don't apply to GUI/cron launches). Start the daemon and ensure `which borders` succeeds in the same context you run kwall from. |
| Config changes seem ignored | Env vars override the file (`WALLPAPER_DIR`, `KWALL_COLORS`, …); OS sections must be spelled `darwin`/`linux` (not `macos`); a GUI/cron launch may see a different `XDG_CONFIG_HOME` than your shell. |
| Old `[templates]`/`[reload] hooks`/`post-hook.sh` stopped working | Removed by design: merge those names into `[integrations] enabled` (see [Hooks](#hooks)); built-in leaves/templates need no local copies anymore. |

## Platform notes

- **macOS:** on macOS 14+, the default `plist` backend updates the wallpaper
  across every Space and display without Automation permission. With
  `KWALL_BACKEND=osascript` (or macOS 13 and earlier) macOS asks your
  terminal for System Events control and only the active Space updates.
- **Linux:** `awww` applies the wallpaper to all monitors by default; use
  `KWALL_AWWW_ARGS="--outputs DP-1"` to target one. HEIC needs an
  ImageMagick build with libheif.
- Run `kwall cache` once so the first scroll through the picker is instant.

## Layout

```text
main.go                      CLI dispatch, picker rows
internal/config/             env vars, XDG paths, per-OS config resolution, image discovery
internal/fzf/                fzf picker spawning (folder navigation, preview hookup)
internal/preview/            kitten icat previews + thumbnail cache
internal/wallpaper/          wallpaper backends, state file, hook-leaf execution
internal/colors/             palette extraction, core + integration templates, Kitty reload
assets/                      built-in hook leaves + app templates (embedded), integration registry, per-integration setup notes (README.md), starter config (config.example.toml)
```

See `LICENSE`.

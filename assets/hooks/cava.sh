#!/bin/sh
# kwall hook: regenerate the cava "kitty" theme from kitty's effective
# color4 -> color5 -> color6, resolving kitty.conf includes in order.
set -eu

conf_dir="${KITTY_CONFIG_DIRECTORY:-$HOME/.config/kitty}"
c4=""
c5=""
c6=""

parse() {
    local file="$1"
    [ -f "$file" ] || return 0
    local line key pat f
    while IFS= read -r line || [ -n "$line" ]; do
        # strip leading whitespace, skip blank lines and comments
        line="${line#"${line%%[![:space:]]*}"}"
        [ -z "$line" ] && continue
        case "$line" in \#*) continue ;; esac
        set -- $line
        key="$1"
        case "$key" in
            include)
                shift
                for pat in "$@"; do
                    case "$pat" in
                        "~"*) pat="$HOME${pat#\~}" ;;
                        /*) ;;
                        *) pat="$conf_dir/$pat" ;;
                    esac
                    for f in $pat; do
                        [ -f "$f" ] && parse "$f"
                    done
                done
                ;;
            color4) c4="$2" ;;
            color5) c5="$2" ;;
            color6) c6="$2" ;;
        esac
    done < "$file"
}

parse "$conf_dir/kitty.conf"

# Fallbacks if kitty's config could not be resolved
[ -n "$c4" ] || c4="#7c89ae"
[ -n "$c5" ] || c5="#a5acbf"
[ -n "$c6" ] || c6="#b8bbcb"

cava_dir="${XDG_CONFIG_HOME:-$HOME/.config}/cava"
[ -d "$cava_dir" ] || exit 0
mkdir -p "$cava_dir/themes"

theme="$cava_dir/themes/kitty"
tmp="$theme.tmp.$$"
{
    echo "[color]"
    echo "gradient = 1"
    echo "gradient_count = 3"
    echo "gradient_color_1 = '$c4'"
    echo "gradient_color_2 = '$c5'"
    echo "gradient_color_3 = '$c6'"
} > "$tmp"
mv "$tmp" "$theme"

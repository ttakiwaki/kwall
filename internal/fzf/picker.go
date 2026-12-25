// Package fzf runs the interactive fuzzy selector.
package fzf

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"kwall/internal/config"
	"kwall/internal/preview"
)

// ErrCancelled is returned when the user quits fzf without choosing anything.
var ErrCancelled = errors.New("selection cancelled")

// UpEntry is the row shown in subfolders to go up one directory. Pick also
// returns it when the user presses "h".
const UpEntry = "../"

// upQuery is a private sentinel used to tell "h" (go up) apart from a normal
// selection. It is passed through fzf's --print-query output.
const upQuery = "__kwall_up__"

// headerColor is an ANSI base colour (0-15) resolved by the terminal palette,
// matching the blue icons in picker rows.
const headerColor = "4"

// shellQuote single-quotes s for safe use inside an `sh -c` command line
// (fzf runs --preview commands through the shell).
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// navOrInput builds an fzf binding that performs action while the picker is in
// navigation mode, but inserts the key as text while search is active. fzf
// bindings otherwise stay active during search, which would make letters such
// as j, k, g and q impossible to type into a query.
func navOrInput(key, action string) string {
	return fmt.Sprintf(
		`transform:if [ "$FZF_INPUT_STATE" = enabled ]; then echo "put(%s)"; else echo "%s"; fi`,
		key, action,
	)
}

func header(relDir string) string {
	loc := "Wallpapers"
	if relDir != "" {
		loc += "/" + filepath.ToSlash(relDir)
	}
	return loc + "   j/k move · g/G top/bottom · Enter/l open · h up · / search · q quit"
}

// Args returns the fzf arguments. exe is the absolute path of the running
// kwall binary, so previews work even when kwall is not in $PATH. relDir is the
// folder currently being browsed, relative to the wallpaper root.
func Args(exe, relDir string) []string {
	up := "ignore"
	if relDir != "" {
		// --no-input hides the query, so reveal it before setting the marker
		// that Pick uses to detect "go up".
		up = "show-input+change-query(" + upQuery + ")+accept"
	}

	return []string{
		"--ansi",
		"--cycle",
		"--layout=reverse",
		"--border=rounded",
		"--prompt=Wallpaper > ",
		// Rows are "icon  name<TAB>value": show only the first field, return
		// the second, and preview the second so icons never enter file paths.
		"--delimiter=\t",
		"--with-nth=1",
		"--accept-nth=2",
		"--preview=" + shellQuote(exe) + " preview {2}",
		"--preview-window=right:65%:noborder",
		"--color=header:" + headerColor,

		// Start in navigation mode: keys do nothing to a query until "/".
		"--no-input",
		// Needed to detect the "h" go-up sentinel without consuming a row.
		"--print-query",
		"--header=" + header(relDir),

		"--bind", "j:" + navOrInput("j", "down"),
		"--bind", "k:" + navOrInput("k", "up"),
		"--bind", "g:" + navOrInput("g", "first"),
		"--bind", "G:" + navOrInput("G", "last"),
		"--bind", "l:" + navOrInput("l", "accept"),
		"--bind", "q:" + navOrInput("q", "abort"),
		"--bind", "h:" + navOrInput("h", up),
		"--bind", "/:" + navOrInput("/", "show-input+enable-search"),
	}
}

// Pick shows rows in fzf and returns the chosen one. relDir is the folder
// currently being browsed ("" for the wallpaper root); it is passed to the
// preview subprocess so folder/image previews resolve correctly.
func Pick(cfg *config.Config, relDir string, rows []string) (string, error) {
	if _, err := exec.LookPath("fzf"); err != nil {
		return "", errors.New("fzf not found in PATH (install it with: brew install fzf)")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("cannot locate kwall executable: %w", err)
	}

	cmd := exec.Command("fzf", Args(exe, relDir)...)
	cmd.Stdin = strings.NewReader(strings.Join(rows, "\n") + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	// The preview subprocess must look in the same directories we listed.
	// Resolve the preview graphics protocol here (while attached to the TTY)
	// and forward it so the piped preview subprocess never has to probe.
	cmd.Env = append(os.Environ(),
		"WALLPAPER_DIR="+cfg.WallpaperDir,
		"KWALL_PICK_DIR="+relDir,
		"KWALL_PREVIEW_PROTOCOL="+preview.DetectProtocol(cfg),
	)

	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && (ee.ExitCode() == 1 || ee.ExitCode() == 130) {
			return "", ErrCancelled
		}
		return "", fmt.Errorf("fzf: %w", err)
	}

	return parseOutput(out.String())
}

// parseOutput decodes fzf's --print-query output: the query on the first line
// and the selected row on the last line.
func parseOutput(out string) (string, error) {
	lines := strings.Split(strings.TrimRight(out, "\r\n"), "\n")
	if len(lines) == 0 {
		return "", ErrCancelled
	}
	if lines[0] == upQuery {
		return UpEntry, nil
	}
	sel := ""
	if len(lines) > 1 {
		sel = lines[len(lines)-1]
	}
	if sel == "" {
		return "", ErrCancelled
	}
	return sel, nil
}

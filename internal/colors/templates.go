package colors

import (
	"embed"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"

	"kwall/internal/config"
)

// Only the core outputs are embedded. Optional app templates live as
// copyable source files in contrib/templates/ and are rendered from the
// user's ~/.config/wal/templates/ directory when listed in config.
//
//go:embed templates/colors.sh templates/colors.json templates/colors-kitty.conf
var embeddedTemplates embed.FS

var tmpSeq atomic.Uint64

var coreTemplates = []string{
	"colors.sh",
	"colors.json",
	"colors-kitty.conf",
}

// reservedTemplateNames are core output filenames a manual template must
// never overwrite.
var reservedTemplateNames = map[string]bool{
	"colors.sh":         true,
	"colors.json":       true,
	"colors-kitty.conf": true,
	"sequences":         true,
}

// hasLeftoverPlaceholder reports whether rendered output still contains a
// known kwall placeholder (e.g. from a typo like {color1.strp}).
func hasLeftoverPlaceholder(out string) bool {
	for _, prefix := range []string{"{color", "{background", "{foreground", "{cursor", "{wallpaper", "{checksum", "{alpha"} {
		if strings.Contains(out, prefix) {
			return true
		}
	}
	return false
}

// NewReplacer builds a strings.Replacer for all pywal-style placeholders.
func NewReplacer(p *Palette) *strings.Replacer {
	alphaDec := formatAlphaDec(p.Alpha)
	alphaByte := uint8(math.Round(float64(p.Alpha) * 255.0 / 100.0))
	alphaHex := fmt.Sprintf("%02x", alphaByte)
	wpQuoted := strconv.Quote(p.Wallpaper)
	wpJSON := wpQuoted[1 : len(wpQuoted)-1]

	pairs := make([]string, 0, 19*14+12)
	pairs = append(pairs,
		"{wallpaper}", p.Wallpaper,
		"{wallpaper_json}", wpJSON,
		"{checksum}", p.Checksum,
		"{alpha}", strconv.Itoa(p.Alpha),
		"{alpha_dec}", alphaDec,
		"{alpha_hex}", alphaHex,
	)

	addColor := func(name string, c RGB) {
		rgb := fmt.Sprintf("%d,%d,%d", c.R, c.G, c.B)
		rgba := fmt.Sprintf("%d,%d,%d,%s", c.R, c.G, c.B, alphaDec)
		xrgba := fmt.Sprintf("%02x/%02x/%02x/%s", c.R, c.G, c.B, alphaHex)
		pairs = append(pairs,
			"{"+name+".strip}", c.Strip(),
			"{"+name+".rgb}", rgb,
			"{"+name+".rgba}", rgba,
			"{"+name+".xrgba}", xrgba,
			"{"+name+".alpha_dec}", alphaDec,
			"{"+name+".alpha_hex}", alphaHex,
			"{"+name+"}", c.Hex(),
		)
	}

	addColor("background", p.Background)
	addColor("foreground", p.Foreground)
	addColor("cursor", p.Cursor)
	for i := 0; i < 16; i++ {
		addColor(fmt.Sprintf("color%d", i), p.Colors[i])
	}
	return strings.NewReplacer(pairs...)
}

func formatAlphaDec(alpha int) string {
	if alpha >= 100 {
		return "1.0"
	}
	if alpha <= 0 {
		return "0.0"
	}
	s := fmt.Sprintf("%.2f", float64(alpha)/100.0)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// buildSequences generates pywal-compatible terminal OSC escape sequences.
func buildSequences(p *Palette) []byte {
	var b strings.Builder
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&b, "\x1b]P%x%s\x1b\\", i, p.Colors[i].Strip())
	}
	// Special terminal indices matching pywal sequences.
	fmt.Fprintf(&b, "\x1b]Pg%s\x1b\\", p.Foreground.Strip())
	fmt.Fprintf(&b, "\x1b]Ph%s\x1b\\", p.Background.Strip())
	fmt.Fprintf(&b, "\x1b]Pl%s\x1b\\", p.Cursor.Strip())
	fmt.Fprintf(&b, "\x1b]Pj%s\x1b\\", p.Foreground.Strip())
	fmt.Fprintf(&b, "\x1b]Pk%s\x1b\\", p.Foreground.Strip())
	fmt.Fprintf(&b, "\x1b]Pm%s\x1b\\", p.Background.Strip())
	fmt.Fprintf(&b, "\x1b]4;232;%s\x1b\\", p.Background.Hex())
	fmt.Fprintf(&b, "\x1b]4;256;%s\x1b\\", p.Foreground.Hex())
	fmt.Fprintf(&b, "\x1b]4;257;%s\x1b\\", p.Background.Hex())
	fmt.Fprintf(&b, "\x1b]708;[%d]%s\x1b\\", p.Alpha, p.Background.Hex())
	fmt.Fprintf(&b, "\x1b]6;1;bg;red;brightness;%d\x07", p.Background.R)
	fmt.Fprintf(&b, "\x1b]6;1;bg;green;brightness;%d\x07", p.Background.G)
	fmt.Fprintf(&b, "\x1b]6;1;bg;blue;brightness;%d\x07", p.Background.B)
	return []byte(b.String())
}

// RenderAll writes the core files and sequences, then renders each manual
// template listed in cfg.Templates.Enabled from
// ~/.config/wal/templates/<filename> into cfg.WalCacheDir (~/.cache/wal/).
// Manual templates that are missing, invalid, reserved, or left with
// unreplaced placeholders are warned about and skipped; core failures are
// returned as errors. Rendered cache files are never pruned: unlisting a
// template stops it updating and leaves the last render in place.
func RenderAll(cfg *config.Config, p *Palette) error {
	if err := os.MkdirAll(cfg.WalCacheDir, 0o755); err != nil {
		return fmt.Errorf("create wal cache dir: %w", err)
	}

	repl := NewReplacer(p)

	for _, name := range coreTemplates {
		raw, err := embeddedTemplates.ReadFile("templates/" + name)
		if err != nil {
			return fmt.Errorf("read embedded template %s: %w", name, err)
		}
		out := repl.Replace(string(raw))
		if name == "colors.json" {
			// Ensure JSON-escaped wallpaper path if wallpaper had quotes/backslashes.
			wpQuoted := strconv.Quote(p.Wallpaper)
			wpJSON := wpQuoted[1 : len(wpQuoted)-1]
			if wpJSON != p.Wallpaper {
				out = strings.Replace(out, `"wallpaper": "`+p.Wallpaper+`"`, `"wallpaper": "`+wpJSON+`"`, 1)
			}
		}
		if err := writeAtomic(filepath.Join(cfg.WalCacheDir, name), []byte(out)); err != nil {
			return err
		}
	}
	if err := writeAtomic(filepath.Join(cfg.WalCacheDir, "sequences"), buildSequences(p)); err != nil {
		return err
	}

	userDir := filepath.Join(cfg.WalConfigDir, "templates")
	rendered := make(map[string]bool)
	for _, entry := range cfg.Templates.Enabled {
		name := strings.TrimSpace(entry)
		if name == "" || rendered[name] {
			continue
		}
		rendered[name] = true
		if !validTemplateName(name) {
			fmt.Fprintf(os.Stderr, "kwall: warning: template %q: invalid template filename (skipped)\n", entry)
			continue
		}
		if reservedTemplateNames[name] {
			fmt.Fprintf(os.Stderr, "kwall: warning: template %q: reserved core output name (skipped)\n", name)
			continue
		}
		srcPath := filepath.Join(userDir, name)
		raw, err := os.ReadFile(srcPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "kwall: warning: template %q listed but not found/readable at %s (skipped): %v\n", name, srcPath, err)
			continue
		}
		out := repl.Replace(string(raw))
		if hasLeftoverPlaceholder(out) {
			fmt.Fprintf(os.Stderr, "kwall: warning: template %q: unreplaced placeholder after rendering (skipped)\n", name)
			continue
		}
		if err := writeAtomic(filepath.Join(cfg.WalCacheDir, name), []byte(out)); err != nil {
			fmt.Fprintf(os.Stderr, "kwall: warning: template %q: could not write rendered output (skipped): %v\n", name, err)
			continue
		}
	}
	return nil
}

// validTemplateName reports whether name is a plain filename (no directory
// separators or traversal) suitable for a manual template entry.
func validTemplateName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return false
	}
	if strings.Contains(name, "/") || strings.Contains(name, `\`) {
		return false
	}
	return filepath.Base(name) == name
}

func writeAtomic(dest string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp-%d-%d", dest, os.Getpid(), tmpSeq.Add(1))
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

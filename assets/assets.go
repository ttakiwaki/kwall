// Package assets holds the hook leaves and app templates built into kwall.
//
// Everything here is embedded in the binary: enabling an integration in
// config renders/runs these files without the user copying anything into
// their config directories. A file of the same name in the user's config
// directory (~/.config/kwall/hooks/<name>.sh or ~/.config/wal/templates/
// <filename>) overrides the built-in copy.
package assets

import (
	"embed"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed hooks/*.sh templates/*
var builtinFS embed.FS

var (
	hookSet       = map[string]bool{}
	templateSet   = map[string]bool{}
	hookNames     []string
	templateNames []string
)

func init() {
	if entries, err := fs.ReadDir(builtinFS, "hooks"); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".sh") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".sh")
			hookSet[name] = true
			hookNames = append(hookNames, name)
		}
	}
	if entries, err := fs.ReadDir(builtinFS, "templates"); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			templateSet[e.Name()] = true
			templateNames = append(templateNames, e.Name())
		}
	}
	sort.Strings(hookNames)
	sort.Strings(templateNames)
}

// HookScript returns the built-in leaf source for name (no ".sh").
func HookScript(name string) ([]byte, bool) {
	if !ValidHookName(name) || !hookSet[name] {
		return nil, false
	}
	b, err := builtinFS.ReadFile("hooks/" + name + ".sh")
	if err != nil {
		return nil, false
	}
	return b, true
}

// TemplateSource returns the built-in template source for filename.
func TemplateSource(name string) ([]byte, bool) {
	if !ValidTemplateName(name) || !templateSet[name] {
		return nil, false
	}
	b, err := builtinFS.ReadFile("templates/" + name)
	if err != nil {
		return nil, false
	}
	return b, true
}

// HasHook reports whether a built-in leaf named name exists.
func HasHook(name string) bool { return hookSet[name] }

// HasTemplate reports whether a built-in template named filename exists.
func HasTemplate(name string) bool { return templateSet[name] }

// HookNames lists built-in leaf names (no ".sh"), sorted.
func HookNames() []string { return append([]string(nil), hookNames...) }

// TemplateNames lists built-in template filenames, sorted.
func TemplateNames() []string { return append([]string(nil), templateNames...) }

// ValidHookName reports whether name is a plain leaf name: letters, digits,
// '-' and '_' only (no path separators or traversal).
func ValidHookName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// ValidTemplateName reports whether name is a plain filename (no directory
// separators or traversal) suitable for a template entry.
func ValidTemplateName(name string) bool {
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return false
	}
	if strings.Contains(name, "/") || strings.Contains(name, `\`) {
		return false
	}
	return filepath.Base(name) == name
}

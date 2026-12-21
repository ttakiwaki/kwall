package assets

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Integration is a named bundle of a built-in template render and/or a
// built-in hook leaf. Enabling one name in config enables the whole bundle,
// so an app that needs both a rendered template and a live-reload hook is a
// single entry instead of one entry in two different config sections.
type Integration struct {
	Templates []string // built-in template filenames to render
	Hook      string   // built-in hook leaf name (no ".sh"), or "" for none
	OS        string   // informational only: "darwin", "linux", or "" for any
}

// Integrations is the registry of built-in integration bundles. Per-OS
// config lists decide what actually runs; OS here is documentation for
// `kwall hooks` and the README, never a gate.
var Integrations = map[string]Integration{
	"rex":            {Hook: "rex", OS: "darwin"},
	"jankyborders":   {Hook: "jankyborders", OS: "darwin"},
	"cava":           {Hook: "cava", OS: "linux"},
	"waybar":         {Templates: []string{"colors-waybar.css"}, OS: "linux"},
	"sway":           {Templates: []string{"colors-sway"}, Hook: "sway", OS: "linux"},
	"hyprland":       {Templates: []string{"colors-hyprland.conf"}, Hook: "hyprland", OS: "linux"},
	"hyprland-lua":   {Templates: []string{"kwall-hypr.lua"}, Hook: "hyprland", OS: "linux"},
	"mako":           {Templates: []string{"colors-mako"}, OS: "linux"},
	"dunst":          {Templates: []string{"dunstrc"}, Hook: "dunst", OS: "linux"},
	"polybar":        {Templates: []string{"colors-polybar"}, OS: "linux"},
	"fuzzel":         {Templates: []string{"colors-fuzzel.ini"}, OS: "linux"},
	"alacritty-toml": {Templates: []string{"colors-alacritty.toml"}},
	"alacritty-yml":  {Templates: []string{"colors-alacritty.yml"}},
	"foot-dark":      {Templates: []string{"colors-foot-dark.ini"}, OS: "linux"},
	"foot-light":     {Templates: []string{"colors-foot-light.ini"}, OS: "linux"},
	"rofi-dark":      {Templates: []string{"colors-rofi-dark.rasi"}, OS: "linux"},
	"rofi-light":     {Templates: []string{"colors-rofi-light.rasi"}, OS: "linux"},
}

// IntegrationNames lists registry names, sorted.
func IntegrationNames() []string {
	names := make([]string, 0, len(Integrations))
	for name := range Integrations {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Resolved is the expansion of an enabled-name list into the template
// filenames to render and the hook leaf names to run.
type Resolved struct {
	Templates []string
	Hooks     []string
	Unknown   []string // enabled names matching nothing (warned about by caller)
}

// Resolve expands enabled integration names. A registry name expands to its
// bundle; any other name is resolved directly and independently in both
// namespaces — a user or built-in template file of that exact filename
// renders, a user or built-in hook leaf of that name runs (both can apply).
// A name matching neither is reported in Unknown.
//
// userTemplateDir and userHookDir are the user's override directories
// (~/.config/wal/templates and ~/.config/kwall/hooks); either may be ""
// to skip that lookup. File *contents* are still resolved user-first by the
// caller; this only decides which names participate.
func Resolve(enabled []string, userTemplateDir, userHookDir string) Resolved {
	var out Resolved
	seenTpl := map[string]bool{}
	seenHook := map[string]bool{}
	seenName := map[string]bool{}
	addTpl := func(name string) {
		if !seenTpl[name] {
			seenTpl[name] = true
			out.Templates = append(out.Templates, name)
		}
	}
	addHook := func(name string) {
		if !seenHook[name] {
			seenHook[name] = true
			out.Hooks = append(out.Hooks, name)
		}
	}

	for _, raw := range enabled {
		name := strings.TrimSpace(raw)
		if name == "" || seenName[name] {
			continue
		}
		seenName[name] = true

		if bundle, ok := Integrations[name]; ok {
			for _, t := range bundle.Templates {
				addTpl(t)
			}
			if bundle.Hook != "" {
				addHook(bundle.Hook)
			}
			continue
		}

		found := false
		if ValidTemplateName(name) &&
			(fileInDir(userTemplateDir, name) || HasTemplate(name)) {
			addTpl(name)
			found = true
		}
		if ValidHookName(name) &&
			(fileInDir(userHookDir, name+".sh") || HasHook(name)) {
			addHook(name)
			found = true
		}
		if !found {
			out.Unknown = append(out.Unknown, name)
		}
	}
	return out
}

func fileInDir(dir, name string) bool {
	if dir == "" {
		return false
	}
	fi, err := os.Stat(filepath.Join(dir, name))
	return err == nil && !fi.IsDir()
}

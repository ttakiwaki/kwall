package assets

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRegistryFilesExist(t *testing.T) {
	for _, name := range HookNames() {
		if _, ok := HookScript(name); !ok {
			t.Errorf("built-in hook %q listed but unreadable", name)
		}
	}
	for _, name := range TemplateNames() {
		if _, ok := TemplateSource(name); !ok {
			t.Errorf("built-in template %q listed but unreadable", name)
		}
	}
	// Every registry bundle must reference files that actually ship.
	for name, bundle := range Integrations {
		for _, tpl := range bundle.Templates {
			if !HasTemplate(tpl) {
				t.Errorf("integration %q references missing template %q", name, tpl)
			}
		}
		if bundle.Hook != "" && !HasHook(bundle.Hook) {
			t.Errorf("integration %q references missing hook %q", name, bundle.Hook)
		}
	}
	// Every shipped file must be reachable from the registry, otherwise it
	// is dead weight a user can only enable by exact filename.
	reachableTpl := map[string]bool{}
	reachableHook := map[string]bool{}
	for _, bundle := range Integrations {
		for _, tpl := range bundle.Templates {
			reachableTpl[tpl] = true
		}
		if bundle.Hook != "" {
			reachableHook[bundle.Hook] = true
		}
	}
	for _, name := range TemplateNames() {
		if !reachableTpl[name] {
			t.Errorf("built-in template %q is not in any integration bundle", name)
		}
	}
	for _, name := range HookNames() {
		if !reachableHook[name] {
			t.Errorf("built-in hook %q is not in any integration bundle", name)
		}
	}
}

func TestResolveBundlesAndDirectNames(t *testing.T) {
	got := Resolve([]string{"waybar", "rex", "colors-sway", "rex", "nope"}, "", "")
	wantTpl := []string{"colors-waybar.css", "colors-sway"}
	wantHook := []string{"rex"}
	wantUnknown := []string{"nope"}
	if !reflect.DeepEqual(got.Templates, wantTpl) {
		t.Errorf("Templates = %v, want %v", got.Templates, wantTpl)
	}
	if !reflect.DeepEqual(got.Hooks, wantHook) {
		t.Errorf("Hooks = %v, want %v", got.Hooks, wantHook)
	}
	if !reflect.DeepEqual(got.Unknown, wantUnknown) {
		t.Errorf("Unknown = %v, want %v", got.Unknown, wantUnknown)
	}
}

func TestResolveUserFiles(t *testing.T) {
	dir := t.TempDir()
	tplDir := filepath.Join(dir, "templates")
	hookDir := filepath.Join(dir, "hooks")
	for _, p := range []string{
		filepath.Join(tplDir, "mine.conf"),
		filepath.Join(hookDir, "myhook.sh"),
		filepath.Join(hookDir, "both.sh"),
		filepath.Join(tplDir, "both"),
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// "both" is simultaneously a user template filename and a user hook
	// leaf stem: direct resolution checks both namespaces independently.
	got := Resolve([]string{"mine.conf", "myhook", "both"}, tplDir, hookDir)
	if !reflect.DeepEqual(got.Templates, []string{"mine.conf", "both"}) {
		t.Errorf("Templates = %v", got.Templates)
	}
	if !reflect.DeepEqual(got.Hooks, []string{"myhook", "both"}) {
		t.Errorf("Hooks = %v", got.Hooks)
	}
	if len(got.Unknown) != 0 {
		t.Errorf("Unknown = %v, want none", got.Unknown)
	}
}

func TestResolveRejectsTraversal(t *testing.T) {
	got := Resolve([]string{"../evil", "a/b", ".hidden"}, "", "")
	if len(got.Templates) != 0 || len(got.Hooks) != 0 {
		t.Errorf("traversal names resolved: %+v", got)
	}
	if len(got.Unknown) != 3 {
		t.Errorf("Unknown = %v, want all three", got.Unknown)
	}
}

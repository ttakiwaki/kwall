package wallpaper

import "testing"

func TestCollectSpaceUUIDs(t *testing.T) {
	root := newDict(
		plistEntry{key: "SpacesDisplayConfiguration", val: newDict(
			plistEntry{key: "Monitors", val: newArray(
				newDict(
					plistEntry{key: "Current Space", val: newDict(
						plistEntry{key: "uuid", val: newScalar("string", "229d5c10-1056-475c-f221-d7e5bf3f8360")},
					)},
					plistEntry{key: "Spaces", val: newArray(
						newDict(plistEntry{key: "uuid", val: newScalar("string", "F10D93D9-56A1-6B78-9A3D-E85379C21206")}),
						newDict(plistEntry{key: "uuid", val: newScalar("string", "")}),
					)},
				),
			)},
		)},
	)

	got := collectSpaceUUIDs(root)
	if len(got) != 2 {
		t.Fatalf("got %d UUIDs, want 2: %v", len(got), got)
	}
	if _, ok := got["229D5C10-1056-475C-F221-D7E5BF3F8360"]; !ok {
		t.Fatal("expected upper-cased UUID from current space")
	}
	if _, ok := got["F10D93D9-56A1-6B78-9A3D-E85379C21206"]; !ok {
		t.Fatal("expected UUID from spaces array")
	}
}

func TestPruneStaleSpaces(t *testing.T) {
	root := newDict(
		plistEntry{key: "Spaces", val: newDict(
			plistEntry{key: "LIVE-1", val: newDict(plistEntry{key: "Idle", val: newScalar("string", "a")})},
			plistEntry{key: "STALE-1", val: newDict(plistEntry{key: "Idle", val: newScalar("string", "b")})},
			plistEntry{key: "live-2", val: newDict(plistEntry{key: "Idle", val: newScalar("string", "c")})},
			plistEntry{key: "STALE-2", val: newDict(plistEntry{key: "Idle", val: newScalar("string", "d")})},
		)},
		plistEntry{key: "Displays", val: newDict(plistEntry{key: "KEEP", val: newScalar("string", "x")})},
	)
	live := map[string]struct{}{"LIVE-1": {}, "LIVE-2": {}}

	if n := pruneStaleSpaces(root, live); n != 2 {
		t.Fatalf("removed %d entries, want 2", n)
	}
	spaces := root.dictGet("Spaces")
	if len(spaces.entries) != 2 || spaces.entries[0].key != "LIVE-1" || spaces.entries[1].key != "live-2" {
		t.Fatalf("unexpected remaining Spaces: %+v", spaces.entries)
	}
	if root.dictGet("Displays") == nil {
		t.Fatal("pruneStaleSpaces must not touch Displays")
	}
}

func TestPruneStaleSpacesNoopOnEmptyLive(t *testing.T) {
	root := newDict(plistEntry{key: "Spaces", val: newDict(
		plistEntry{key: "S1", val: newDict()},
	)})
	if n := pruneStaleSpaces(root, nil); n != 0 {
		t.Fatalf("pruned %d entries with empty live set", n)
	}
	if got := len(root.dictGet("Spaces").entries); got != 1 {
		t.Fatalf("Spaces length = %d, want 1", got)
	}
}

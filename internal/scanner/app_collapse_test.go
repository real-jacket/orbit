package scanner

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppCollapseCoversSelectedPersonalConfig(t *testing.T) {
	s, app, support := cursorFixture(t)
	plan := s.planUninstall([]string{support, app})
	relax := s.ownerRelaxFor(plan.apps[app])
	filepath.WalkDir(support, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if protection, protected := s.scanProtectionAs(path, relax); protected {
			t.Errorf("%s: %+v", path, protection)
		}
		return nil
	})
	if !s.appCollapseTreeCovered(support, func(string) bool { return true }, relax) {
		t.Fatal("selected personal config should be covered")
	}
}

func TestAppCollapseMovesWholeRootsAtomicallyAndRestoresEverything(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.atomic")
	roots := []string{filepath.Join(s.home, "Library/Containers/org.example.atomic"), filepath.Join(s.home, "Library/Application Support/Example")}
	outside := filepath.Join(s.home, "Documents/outside")
	writeFile(t, outside, "outside content")
	originalInfo := map[string]os.FileInfo{}
	for i, root := range roots {
		cache := "Code Cache"
		if i == 0 {
			cache = "Data/Library/Caches"
		}
		writeFile(t, filepath.Join(root, cache, "data"), "cache")
		writeFile(t, filepath.Join(root, "Data/.hidden"), "hidden")
		writeFile(t, filepath.Join(root, "Data/config"), "personal settings")
		if err := os.MkdirAll(filepath.Join(root, "empty"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
		info, err := os.Lstat(root)
		if err != nil {
			t.Fatal(err)
		}
		originalInfo[root] = info
	}
	rows := appResidualRows(t, s, app)
	paths := []string{app}
	for path, sub := range rows {
		if path == app || sub["tier"] == "protected" {
			continue
		}
		paths = append(paths, path)
		for _, root := range roots {
			if withinPath(path, root) && path != root && sub["collapseRoot"] != s.relativize(root) {
				t.Errorf("partition lost collapse root: %+v", sub)
			}
		}
	}
	for _, root := range roots {
		for _, path := range paths {
			if path == root {
				t.Fatalf("fixture was not partitioned: %s", root)
			}
		}
	}
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, paths, nil)
	if len(outcome.Moved) != 3 || len(outcome.Skipped)+len(outcome.Failed) != 0 {
		t.Fatalf("whole root move failed: %+v", outcome)
	}
	expected := map[string]string{}
	for _, entry := range outcome.Moved {
		expected[entry.Original] = entry.Trashed
		if entry.Original != app {
			info, err := os.Lstat(entry.Trashed)
			if err != nil || !os.SameFile(originalInfo[entry.Original], info) {
				t.Fatalf("root was not renamed atomically: %+v, %v", entry, err)
			}
		}
	}
	for _, root := range roots {
		if expected[root] == "" {
			t.Fatalf("receipt contains child paths instead of root: %+v", outcome)
		}
		if _, err := os.Lstat(root); !os.IsNotExist(err) {
			t.Fatalf("empty shell remains: %s: %v", root, err)
		}
		if target, err := os.Readlink(filepath.Join(expected[root], "link")); err != nil || target != outside {
			t.Fatalf("link not preserved: %q, %v", target, err)
		}
	}
	originals := []string{app, roots[0], roots[1]}
	restored := s.RestoreTrash(originals, expected)
	if len(restored.Restored) != 3 || len(restored.Failed) != 0 {
		t.Fatalf("restore failed: %+v", restored)
	}
	for _, root := range roots {
		for name, want := range map[string]string{"Data/.hidden": "hidden", "Data/config": "personal settings"} {
			data, err := os.ReadFile(filepath.Join(root, name))
			if err != nil || string(data) != want {
				t.Fatalf("restored %s: %q, %v", name, data, err)
			}
		}
		if info, err := os.Stat(filepath.Join(root, "empty")); err != nil || !info.IsDir() {
			t.Fatalf("empty directory not restored: %v", err)
		}
		if target, err := os.Readlink(filepath.Join(root, "link")); err != nil || target != outside {
			t.Fatalf("link not restored: %q, %v", target, err)
		}
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "outside content" {
		t.Fatal("followed a link while moving or restoring")
	}
}

func TestAppCollapseNeverAbsorbsUnselectedProtectedSharedOrUnverifiableData(t *testing.T) {
	for _, kind := range []string{"unselected", "unselected-links", "new-links", "whitelist", "mount", "sibling", "running", "identity", "unreadable", "shared-vendor"} {
		t.Run(kind, func(t *testing.T) {
			s, app, root := cursorFixture(t)
			s.systemLibrary = filepath.Join(t.TempDir(), "Library")
			cache := filepath.Join(root, "Code Cache")
			writeFile(t, filepath.Join(cache, "data"), "cache")
			linkOnly := filepath.Join(root, "link-only")
			makeLinkOnly := func() {
				if err := os.MkdirAll(linkOnly, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(s.home, filepath.Join(linkOnly, "link")); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "unselected-links" {
				makeLinkOnly()
			}
			rows := appResidualRows(t, s, app)
			paths := []string{app}
			for path, sub := range rows {
				if kind == "unselected-links" && withinPath(path, linkOnly) {
					continue
				}
				if path != app && sub["tier"] != "protected" {
					paths = append(paths, path)
				}
			}
			identities := map[string]FileIdentity{}
			switch kind {
			case "unselected":
				writeFile(t, filepath.Join(root, ".arrived-after-scan"), "new data")
			case "new-links":
				makeLinkOnly()
			case "whitelist":
				if _, err := s.AddWhitelistEntry(filepath.Join(root, "User")); err != nil {
					t.Fatal(err)
				}
			case "mount":
				previous := mountPoints
				mountPoints = func() []string { return []string{filepath.Join(root, "mounted")} }
				t.Cleanup(func() { mountPoints = previous })
			case "sibling":
				appBundleFixture(t, s, "Cursor Beta", cursorBundleID)
			case "running":
				s.processProbe = func() (string, error) { return app + "/Contents/MacOS/Cursor\n", nil }
			case "identity":
				identities[filepath.Join(cache, "data")] = FileIdentity{Size: 5}
			case "unreadable":
				if os.Geteuid() == 0 {
					t.Skip("root can read the denied fixture")
				}
				if err := os.Chmod(root, 0); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(root, 0o755) })
			case "shared-vendor":
				root = filepath.Join(s.home, "Library/Application Support/Google")
				writeFile(t, filepath.Join(root, "Cache/data"), "shared")
				writeFile(t, filepath.Join(root, "other/product"), "other")
			}
			plan := s.planUninstall(paths)
			merged := s.collapseUninstallPaths(paths, identities, plan)
			for _, path := range merged {
				if filepath.Clean(s.expand(path)) == root {
					t.Fatalf("unsafe %s root absorbed: %v", kind, merged)
				}
			}
			if plan.collapsedRoots[strings.ToLower(root)] {
				t.Fatal("an unsafe root was recorded for automatic merging")
			}
			if kind == "shared-vendor" && s.safeAppCollapseRoot(root, plan.apps[app], true) {
				t.Fatal("shared vendor root accepted")
			}
		})
	}
}

func TestAppCollapseRevalidatesOnlyActuallyMergedRoots(t *testing.T) {
	s, app, root := cursorFixture(t)
	s.systemLibrary = filepath.Join(t.TempDir(), "Library")
	cache := filepath.Join(root, "Code Cache")
	writeFile(t, filepath.Join(cache, "data"), "cache")
	paths := []string{app, cache, filepath.Join(root, "User")}
	plan := s.planUninstall(paths)
	merged := s.collapseUninstallPaths(paths, nil, plan)
	if len(merged) != 2 || !plan.collapsedRoots[strings.ToLower(root)] {
		t.Fatalf("safe complete selection was not merged: %v", merged)
	}
	writeFile(t, filepath.Join(root, ".arrived-after-plan"), "unselected")
	if reason := plan.validate(root); reason == "" {
		t.Fatal("an automatically merged root absorbed a new unselected file")
	}
	if reason := plan.validate(cache); reason != "" {
		t.Fatalf("ordinary selected cache inherited the merge-only check: %s", reason)
	}
}

func TestAppCollapseFallsBackToSelectedPathsForLimitsAndProtectedChildren(t *testing.T) {
	for _, kind := range []string{"entry-limit", "depth-limit", "whitelist"} {
		t.Run(kind, func(t *testing.T) {
			s, app, root := cursorFixture(t)
			s.systemLibrary = filepath.Join(t.TempDir(), "Library")
			cache := filepath.Join(root, "Code Cache")
			writeFile(t, filepath.Join(cache, "data"), "cache")
			personal := filepath.Join(root, "User")
			switch kind {
			case "entry-limit":
				for i := range 100_000 {
					seed := filepath.Join(cache, fmt.Sprintf("seed-%d", i/1000))
					if i%1000 == 0 {
						writeFile(t, seed, "data")
					}
					if err := os.Link(seed, filepath.Join(cache, fmt.Sprintf("entry-%06d", i))); err != nil {
						t.Fatal(err)
					}
				}
			case "depth-limit":
				writeFile(t, filepath.Join(cache, strings.Repeat("x/", 130), "data"), "deep cache")
			case "whitelist":
				if _, err := s.AddWhitelistEntry(personal); err != nil {
					t.Fatal(err)
				}
				personal = filepath.Join(root, "other-settings")
				writeFile(t, filepath.Join(personal, "config"), "selected")
			}
			paths := []string{app, cache, personal}
			newFakeLaunchd(s)
			outcome, _ := trashUninstallSync(s, paths, nil)
			if len(outcome.Moved) != 3 || len(outcome.Skipped)+len(outcome.Failed) != 0 {
				t.Fatalf("merge fallback blocked the original selected paths: %+v", outcome)
			}
			for _, entry := range outcome.Moved {
				if entry.Original == root {
					t.Fatal("an over-limit or protected root was merged")
				}
			}
			if _, err := os.Stat(root); err != nil {
				t.Fatalf("the unmerged parent was removed: %v", err)
			}
			if kind == "whitelist" {
				if _, err := os.Stat(filepath.Join(root, "User")); err != nil {
					t.Fatalf("protected child was moved: %v", err)
				}
			}
		})
	}
}

func TestAppCollapseRecognizesExecutableAlias(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.launcher")
	root := filepath.Join(s.home, "Library/Application Support/ExampleLauncher")
	cache := filepath.Join(root, "Code Cache")
	config := filepath.Join(root, "settings")
	writeFile(t, filepath.Join(cache, "data"), "cache")
	writeFile(t, filepath.Join(config, "data"), "settings")
	rows := appResidualRows(t, s, app)
	if rows[cache] == nil || rows[config] == nil || rows[cache]["collapseRoot"] != s.relativize(root) {
		t.Fatalf("executable alias partitions were not scanned: %v", rows)
	}
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, []string{app, cache, config}, nil)
	if len(outcome.Moved) != 2 || len(outcome.Skipped)+len(outcome.Failed) != 0 {
		t.Fatalf("executable alias root was not merged: %+v", outcome)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("executable alias root remains: %v", err)
	}
}

func TestAppCollapseRequiresItsAppBundleAndBoundsTreeDepth(t *testing.T) {
	s, app, root := cursorFixture(t)
	writeFile(t, filepath.Join(root, "Code Cache/data"), "cache")
	paths := []string{filepath.Join(root, "Code Cache"), filepath.Join(root, "User")}
	if got := s.collapseUninstallPaths(paths, nil, s.planUninstall(paths)); len(got) != 2 || got[0] != paths[0] || got[1] != paths[1] {
		t.Fatalf("collapsed without app selection: %v", got)
	}
	link := filepath.Join(s.home, "Library/Application Support/Cursor link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	if s.safeAppCollapseRoot(link, s.planUninstall([]string{app}).apps[app], true) {
		t.Fatal("symlink root accepted")
	}
	deep := filepath.Join(root, strings.Repeat("x/", 130))
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if s.appCollapseTreeCovered(root, func(string) bool { return true }, s.ownerRelaxFor(s.planUninstall([]string{app}).apps[app])) {
		t.Fatal("unbounded deep tree accepted")
	}
}

package scanner

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func residualScanner(t *testing.T) *Scanner {
	t.Helper()
	s, _ := ownerScanner(t)
	s.systemLibrary = filepath.Join(t.TempDir(), "Library")
	return s
}

func appResidualRows(t *testing.T, s *Scanner, app string) map[string]map[string]any {
	t.Helper()
	for _, row := range s.scanInstalledApps(s.appDirs...) {
		if row["appPath"] != app {
			continue
		}
		paths := map[string]map[string]any{}
		for _, sub := range row["subpaths"].([]map[string]any) {
			paths[s.expand(sub["path"].(string))] = sub
		}
		return paths
	}
	t.Fatalf("app not scanned: %s", app)
	return nil
}

func TestAppResidualScanKeepsEmptyDirectoriesAndZeroByteFiles(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.empty")
	paths := map[string]bool{
		"Library/Caches/org.example.empty":                             true,
		"Library/Saved Application State/org.example.empty.savedState": true,
		"Library/Logs/org.example.empty":                               true,
		"Library/Preferences/org.example.empty.plist":                  false,
		"Library/HTTPStorages/org.example.empty.binarycookies":         false,
		"Library/Cookies/org.example.empty.binarycookies":              false,
	}
	for rel, dir := range paths {
		path := filepath.Join(s.home, rel)
		if dir {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		} else {
			writeFile(t, path, "")
		}
	}
	link := filepath.Join(s.home, "Library/Caches/org.example.empty.link")
	if err := os.Symlink(filepath.Join(s.home, "Library/Caches/org.example.empty"), link); err != nil {
		t.Fatal(err)
	}
	got := appResidualRows(t, s, app)
	for rel := range paths {
		row := got[filepath.Join(s.home, rel)]
		if row == nil || row["size"] != "0 B" || floatOf(row["sizeGb"]) != 0 || row["tier"] == "protected" {
			t.Errorf("zero-byte residual omitted or protected: %s: %+v", rel, row)
		}
	}
	if got[link] != nil {
		t.Fatal("followed a residual symlink")
	}
}

func TestAppResidualScanIncludesEmbeddedBundlesAndMacOSLocations(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.product", "group.org.example.exclusive")
	for parent, ext := range map[string]string{"Contents/PlugIns": ".appex", "Contents/Library/LoginItems": ".app", "Contents/XPCServices": ".xpc", "Contents/Helpers": ".app"} {
		suffix := strings.ToLower(filepath.Base(parent))
		id := "org.example.embedded." + suffix
		writeFile(t, filepath.Join(app, parent, "Helper"+ext, "Contents/Info.plist"), `<plist><dict><key>CFBundleIdentifier</key><string>`+id+`</string></dict></plist>`)
		writeFile(t, filepath.Join(s.home, "Library/Caches", id), "")
	}
	want := map[string]string{
		"Library/Caches/ExampleLauncher":                                        "cache",
		"Library/Preferences/ExampleLauncher.plist":                             "config",
		"Library/HTTPStorages/org.example.product.binarycookies":                "cache",
		"Library/HTTPStorages/org.example.product.session":                      "cache",
		"Library/Caches/org.example.product.ShipIt":                             "cache",
		"Library/Caches/org.example.product-updater":                            "cache",
		"Library/Caches/Example.ShipIt":                                         "cache",
		"Library/Caches/CrashReporter/Example_2026":                             "cache",
		"Library/Application Support/org.example.product.helper":                "config",
		"Library/Application Support/ExampleShipIt":                             "config",
		"Library/Application Support/FileProvider/org.example.product.domain":   "config",
		"Library/Containers/org.example.product.widget":                         "config",
		"Library/Caches/org.example.embedded.plugins":                           "cache",
		"Library/Caches/org.example.embedded.loginitems":                        "cache",
		"Library/Caches/org.example.embedded.xpcservices":                       "cache",
		"Library/Caches/org.example.embedded.helpers":                           "cache",
		"Library/Group Containers/group.org.example.exclusive":                  "config",
		"Library/Group Containers/TEAM.org.example.product.widget":              "config",
		"Library/Application Scripts/TEAM.org.example.product.widget":           "config",
		"Library/Preferences/Example.plist":                                     "config",
		"Library/Preferences/org.example.product-extra.plist":                   "config",
		"Library/Preferences/org.example.product.plist.lockfile":                "config",
		"Library/Preferences/ByHost/org.example.product.UUID.plist":             "config",
		"Library/SyncedPreferences/org.example.product.plist":                   "config",
		"Library/Cookies/org.example.product.session":                           "config",
		"Library/WebKit/org.example.product.web":                                "cache",
		"Library/Saved Application State/org.example.product.widget.savedState": "cache",
		"Library/Logs/org.example.product.log":                                  "cache",
		"Library/Logs/Example.log":                                              "cache",
		"Library/Logs/DiagnosticReports/org.example.product.ips":                "cache",
		"Library/Logs/DiagnosticReports/ExampleLauncher_2026.ips":               "cache",
		"Library/Application Support/CrashReporter/ExampleLauncher_2026.plist":  "cache",
		"Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments/org.example.product.sfl4": "cache",
		"Library/Autosave Information/Untitled org.example.product.document":                                                                  "config",
		"Library/QuickLook/Example.qlgenerator":                                                                                               "config",
		"Library/Spotlight/Example.mdimporter":                                                                                                "config",
		"Library/Internet Plug-Ins/Example.plugin":                                                                                            "config",
		"Library/Screen Savers/Example.saver":                                                                                                 "config",
		"Library/Input Methods/Example.app":                                                                                                   "config",
	}
	for rel := range want {
		path := filepath.Join(s.home, rel)
		if strings.Contains(rel, "Group Containers/") || strings.Contains(rel, "Application Scripts/") || strings.HasSuffix(rel, "ExampleShipIt") {
			if err := os.MkdirAll(path, 0o755); err != nil {
				t.Fatal(err)
			}
		} else {
			writeFile(t, path, "")
		}
	}
	unrelated := []string{"Library/Caches/org.example.productivity", "Library/Containers/org.example.productivity", "Library/Preferences/Ex.plist", "Library/Group Containers/TEAM.org.example.other", "Library/Autosave Information/unrelatedorg.example.product.document"}
	for _, rel := range unrelated {
		writeFile(t, filepath.Join(s.home, rel), "")
	}
	got := appResidualRows(t, s, app)
	for rel, kind := range want {
		row := got[filepath.Join(s.home, rel)]
		if row == nil || row["kind"] != kind || row["tier"] == "protected" {
			t.Errorf("residual %s: %+v, want selectable %s", rel, row, kind)
		}
	}
	for _, rel := range unrelated {
		if got[filepath.Join(s.home, rel)] != nil {
			t.Errorf("claimed unrelated data: %s", rel)
		}
	}
}

func TestAppResidualSharedGroupsAreProtectedAtScanAndMove(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.first", "group.org.example.shared.app")
	other := appBundleFixture(t, s, "Other", "org.example.second", "group.org.example.shared.app")
	group := filepath.Join(s.home, "Library/Group Containers/group.org.example.shared.app")
	writeFile(t, filepath.Join(group, "private"), "other app data")
	row := appResidualRows(t, s, app)[group]
	if row == nil || row["tier"] != "protected" || row["checked"] != false || row["reason"] != sharedRemnantsReason {
		t.Fatalf("shared group is selectable: %+v", row)
	}
	plan := s.planUninstall([]string{app, group})
	if len(plan.apps) != 1 || plan.validate(strings.ToUpper(group)) != sharedRemnantsReason {
		t.Fatal("a group ending in .app or using different case bypassed its surviving owner")
	}
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, []string{app, group}, nil)
	if len(outcome.Moved) != 1 || outcome.Moved[0].Original != app || len(outcome.Skipped) != 1 || outcome.Skipped[0].Path != group {
		t.Fatalf("shared group moved: %+v", outcome)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(group, "private")); err != nil || string(data) != "other app data" {
		t.Fatalf("other owner data changed: %q, %v", data, err)
	}
}

func TestAppResidualUnknownEntitlementsKeepGroupsProtected(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.known", "group.org.example.only")
	other := appBundleFixture(t, s, "Unreadable", "org.example.unknown")
	writeFile(t, filepath.Join(other, "Contents/MacOS/ExampleLauncher"), string([]byte{0xcf, 0xfa, 0xed, 0xfe}))
	group := filepath.Join(s.home, "Library/Group Containers/group.org.example.only")
	writeFile(t, filepath.Join(group, "private"), "data")
	if row := appResidualRows(t, s, app)[group]; row == nil || row["tier"] != "protected" || row["reason"] != unverifiedAppGroupReason {
		t.Fatalf("unknown group ownership allowed: %+v", row)
	}
	if warnings := scanReadWarnings(s.home); len(warnings) != 0 {
		t.Fatalf("entitlement format errors leaked into read warnings: %v", warnings)
	}
}

func TestAppResidualExactGroupsRemainRemovableWithUnrelatedDEROnlyApp(t *testing.T) {
	s := residualScanner(t)
	t.Cleanup(func() { clearReadWarnings(s.home) })
	app := appBundleFixture(t, s, "Example", "org.example.known")
	other := appBundleFixture(t, s, "Unrelated", "net.unrelated.viewer")
	image := signedAppExecutable("group.net.unrelated.viewer")
	binary.BigEndian.PutUint32(image[68:], 0xfade7172)
	writeFile(t, filepath.Join(other, "Contents/MacOS/ExampleLauncher"), string(image))
	paths := []string{app}
	for _, name := range []string{"TEAM.org.example.known", "group.org.example.known"} {
		group := filepath.Join(s.home, "Library/Group Containers", name)
		writeFile(t, filepath.Join(group, "settings"), "private data")
		paths = append(paths, group)
	}
	rows := appResidualRows(t, s, app)
	for _, group := range paths[1:] {
		if row := rows[group]; row == nil || row["tier"] == "protected" {
			t.Fatalf("unrelated DER-only app locked exact group: %s: %+v", group, row)
		}
	}
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, paths, nil)
	if len(outcome.Moved) != 3 || len(outcome.Skipped)+len(outcome.Failed) != 0 {
		t.Fatalf("exact group uninstall was blocked: %+v", outcome)
	}
	if warnings := scanReadWarnings(s.home); len(warnings) != 0 {
		t.Fatalf("DER-only parsing polluted read warnings: %v", warnings)
	}
}

func TestAppMetadataInventorySkipsSystemAndAppleBundles(t *testing.T) {
	s := residualScanner(t)
	t.Cleanup(func() { clearReadWarnings(s.home) })
	app := appBundleFixture(t, s, "Example", "org.example.product", "group.org.example.exclusive")
	apple := appBundleFixture(t, s, "Apple", "com.apple.example", "group.org.example.exclusive")
	image := signedAppExecutable("group.org.example.exclusive")
	binary.BigEndian.PutUint32(image[68:], 0xfade7172)
	writeFile(t, filepath.Join(apple, "Contents/MacOS/ExampleLauncher"), string(image))
	child := filepath.Join(app, "Contents/PlugIns/Apple.appex")
	writeFile(t, filepath.Join(child, "Contents/Info.plist"), `<plist><dict><key>CFBundleIdentifier</key><string>com.apple.shim</string><key>CFBundleExecutable</key><string>ExampleLauncher</string></dict></plist>`)
	writeFile(t, filepath.Join(child, "Contents/MacOS/ExampleLauncher"), string(image))
	index := s.appMetadataInventory(append(append([]string(nil), s.appDirs...), "/System/Applications"))
	if !index.known || len(index.bundles) != 1 || len(index.groups["group.org.example.exclusive"]) != 1 {
		t.Fatalf("Apple/system metadata contaminated third-party ownership: %+v", index)
	}
	if _, loaded := index.bundles[strings.ToLower(apple)]; loaded {
		t.Fatal("Apple bundle was included in the ownership inventory")
	}
	if warnings := scanReadWarnings(s.home); len(warnings) != 0 {
		t.Fatalf("skipped Apple executable was parsed: %v", warnings)
	}
	recordReadError(filepath.Join(apple, "Contents/Resources"), os.ErrPermission)
	if index := s.appMetadataInventory(s.appDirs); !index.known {
		t.Fatal("an unrelated Apple resource read warning invalidated verified metadata")
	}
}

func TestAppMetadataPermissionErrorsRemainVisible(t *testing.T) {
	s := residualScanner(t)
	t.Cleanup(func() { clearReadWarnings(s.home) })
	app := appBundleFixture(t, s, "Example", "org.example.permission")
	executable := filepath.Join(app, "Contents/MacOS/ExampleLauncher")
	restrictFixture(t, executable, 0)
	if meta := readAppBundleMetadata(app); meta.known {
		t.Fatal("unreadable entitlements were treated as verified")
	}
	if warnings := scanReadWarnings(s.home); len(warnings) != 1 || warnings[0]["path"] != executable {
		t.Fatalf("real executable permission error was hidden: %v", warnings)
	}
}

func TestUninstallPlanReusesGroupMetadataSnapshot(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.snapshot", "group.net.custom.settings")
	group := filepath.Join(s.home, "Library/Group Containers/group.net.custom.settings")
	writeFile(t, filepath.Join(group, "data"), "settings")
	plan := s.planUninstall([]string{app, group})
	if plan.metadata == nil || !plan.metadata.known {
		t.Fatal("group metadata was not prepared before moving files")
	}
	other := appBundleFixture(t, s, "Unrelated", "net.unrelated.viewer")
	image := signedAppExecutable()
	binary.BigEndian.PutUint32(image[68:], 0xfade7172)
	writeFile(t, filepath.Join(other, "Contents/MacOS/ExampleLauncher"), string(image))
	for _, path := range []string{group, strings.ToUpper(group)} {
		if reason := plan.validate(path); reason != "" {
			t.Fatalf("validation rescanned metadata instead of using its plan: %s", reason)
		}
	}
}

func TestAppResidualSharedGroupMovesWhenAllOwnersAreUninstalled(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.first", "group.org.example.shared.app")
	other := appBundleFixture(t, s, "Other", "org.example.second", "group.org.example.shared.app")
	group := filepath.Join(s.home, "Library/Group Containers/group.org.example.shared.app")
	writeFile(t, filepath.Join(group, "private"), "shared settings")
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, []string{app, other, group}, nil)
	if len(outcome.Moved) != 3 || len(outcome.Skipped)+len(outcome.Failed) != 0 {
		t.Fatalf("simultaneous owners left a shared group behind: %+v", outcome)
	}
	for _, entry := range outcome.Moved {
		if entry.Original == group {
			result := s.RestoreTrash([]string{group}, map[string]string{group: entry.Trashed})
			if len(result.Restored) != 1 || len(result.Failed) != 0 {
				t.Fatalf("shared group restore failed: %+v", result)
			}
		}
	}
	if data, err := os.ReadFile(filepath.Join(group, "private")); err != nil || string(data) != "shared settings" {
		t.Fatalf("shared group contents were not preserved: %q, %v", data, err)
	}
}

func TestAppResidualSystemLibraryIsReadOnlyAndVendorRootsAreExcluded(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.system")
	want := []string{"Application Support/org.example.system", "Application Support/Example", "Caches/org.example.system", "Preferences/org.example.system.helper.plist", "PrivilegedHelperTools/org.example.system.helper", "LaunchAgents/org.example.system.agent.plist", "LaunchDaemons/org.example.system.daemon.plist"}
	for _, rel := range want {
		content := ""
		if strings.HasPrefix(rel, "Launch") {
			content = `<plist><dict><key>Label</key><string>` + strings.TrimSuffix(filepath.Base(rel), ".plist") + `</string></dict></plist>`
		}
		writeFile(t, filepath.Join(s.systemLibrary, rel), content)
	}
	for _, vendor := range []string{"Apple", "Google", "Microsoft"} {
		writeFile(t, filepath.Join(s.systemLibrary, "Application Support", vendor, "shared"), "vendor")
	}
	got := appResidualRows(t, s, app)
	for _, rel := range want {
		path := filepath.Join(s.systemLibrary, rel)
		row := got[path]
		if row == nil || row["tier"] != "protected" || row["checked"] != false || row["reason"] != "需要管理员权限，仅列出" {
			t.Errorf("system residual not read-only: %s: %+v", rel, row)
		}
		outcome := s.TrashPaths([]string{path})
		if len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 {
			t.Errorf("system residual moved: %+v", outcome)
		}
		if _, err := os.Lstat(path); err != nil {
			t.Fatal(err)
		}
	}
	for _, vendor := range []string{"Apple", "Google", "Microsoft"} {
		if got[filepath.Join(s.systemLibrary, "Application Support", vendor)] != nil {
			t.Fatalf("claimed shared vendor %s", vendor)
		}
	}
}

func TestLaunchAgentFullArgumentsAndAssociatedBundleIDs(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.launch")
	definitions := map[string]string{
		"unrelated.label": `<key>ProgramArguments</key><array><string>/bin/sh</string><string>` + app + `/Contents/MacOS/ExampleLauncher</string></array>`,
		"other.array":     `<key>AssociatedBundleIdentifiers</key><array><string>org.example.other</string><string>org.example.launch</string></array>`,
		"other.string":    `<key>AssociatedBundleIdentifiers</key><string>org.example.launch</string>`,
	}
	for label, body := range definitions {
		writeFile(t, filepath.Join(s.home, "Library/LaunchAgents", label+".plist"), `<plist><dict><key>Label</key><string>`+label+`</string>`+body+`</dict></plist>`)
	}
	writeFile(t, filepath.Join(s.home, "Library/LaunchAgents/no.match.plist"), `<plist><dict><key>ProgramArguments</key><array><string>`+app+`ended/Contents/launcher</string></array><key>AssociatedBundleIdentifiers</key><string>org.example.launcher</string></dict></plist>`)
	got := appResidualRows(t, s, app)
	for label := range definitions {
		if row := got[filepath.Join(s.home, "Library/LaunchAgents", label+".plist")]; row == nil || row["kind"] != "launch" || row["tier"] == "protected" {
			t.Errorf("LaunchAgent not associated: %s: %+v", label, row)
		}
	}
	if got[filepath.Join(s.home, "Library/LaunchAgents/no.match.plist")] != nil {
		t.Fatal("matched a short program or bundle-id prefix")
	}
}

func TestAppDirectorySnapshotIsImmutableAndMissingDirectoriesStayEmpty(t *testing.T) {
	s := residualScanner(t)
	path := filepath.Join(s.home, "Library/HTTPStorages")
	writeFile(t, filepath.Join(path, "before"), "")
	s.preloadAppDirectories(s.appDirs)
	writeFile(t, filepath.Join(path, "after"), "")
	entries, err := s.appDirectoryEntries(path)
	if err != nil || len(entries) != 1 || entries[0].Name() != "before" {
		t.Fatalf("did not reuse directory snapshot: %v, %v", entries, err)
	}
	absent := filepath.Join(s.home, "Library/SyncedPreferences")
	writeFile(t, filepath.Join(absent, "later"), "")
	entries, err = s.appDirectoryEntries(absent)
	if err != nil || len(entries) != 0 {
		t.Fatal("re-read a missing snapshot parent")
	}
	s.preloadAppDirectories(s.appDirs)
	entries, err = s.appDirectoryEntries(path)
	if err != nil || len(entries) != 2 {
		t.Fatal("fresh app scan did not refresh the snapshot")
	}
}

func TestAppResidualLiveOpenHandleFailurePreventsRemoval(t *testing.T) {
	s := residualScanner(t)
	app := appBundleFixture(t, s, "Example", "org.example.open")
	root := filepath.Join(s.home, "Library/Containers/org.example.open")
	writeFile(t, filepath.Join(root, "Data/config"), "private")
	s.handleProbe = func(string) (bool, error) { return true, errors.New("cannot inspect open files") }
	newFakeLaunchd(s)
	outcome, _ := trashUninstallSync(s, []string{app, root}, nil)
	for _, moved := range outcome.Moved {
		if moved.Original == root {
			t.Fatalf("moved unverifiable open data: %+v", outcome)
		}
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatal(err)
	}
}

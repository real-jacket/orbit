package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstalledAppScanIncludesCommonResidualLocations(t *testing.T) {
	home := fixtureHome(t)
	app := filepath.Join(home, "Applications", "Example.app")
	writeFile(t, filepath.Join(app, "Contents", "Info.plist"), `<plist><dict>
<key>CFBundleDisplayName</key><string>Example</string>
<key>CFBundleIdentifier</key><string>com.example.app</string>
</dict></plist>`)
	writeFile(t, filepath.Join(app, "Contents", "MacOS", "Example"), "app")

	want := map[string]string{
		"Library/WebKit/com.example.app":                               "cache",
		"Library/HTTPStorages/com.example.app":                         "cache",
		"Library/Application Scripts/com.example.app":                  "config",
		"Library/Application Scripts/TEAM123.com.example.app":          "config",
		"Library/Group Containers/TEAM123.com.example.app":             "config",
		"Library/Preferences/ByHost/com.example.app.helper.UUID.plist": "config",
		"Library/Cookies/com.example.app.binarycookies":                "config",
		"Library/Services/Open in Example.workflow":                    "config",
		"Library/PreferencePanes/Example.prefPane":                     "config",
		"Library/Saved Application State/com.example.app.savedState":   "cache",
		"Library/Logs/Example":                                         "cache",
		"Library/Logs/DiagnosticReports/Example_2026.ips":              "cache",
		"Library/Application Support/CrashReporter/Example_UUID.plist": "cache",
		"Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments/com.example.app.sfl4": "cache",
	}
	filePaths := map[string]bool{
		"Library/Preferences/ByHost/com.example.app.helper.UUID.plist":                                                                    true,
		"Library/Cookies/com.example.app.binarycookies":                                                                                   true,
		"Library/Logs/DiagnosticReports/Example_2026.ips":                                                                                 true,
		"Library/Application Support/CrashReporter/Example_UUID.plist":                                                                    true,
		"Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments/com.example.app.sfl4": true,
	}
	for rel := range want {
		if filePaths[rel] {
			writeTestFile(t, filepath.Join(home, rel), 4096)
			continue
		}
		fixtureDir(t, home, rel, 4096)
	}
	fixtureDir(t, home, "Library/Group Containers/TEAM123.com.example.other", 4096)

	s := &Scanner{home: home, processProbe: func() (string, error) { return "/sbin/launchd\n", nil }}
	rows := s.scanInstalledApps(filepath.Dir(app))
	if len(rows) != 1 {
		t.Fatalf("installed app rows = %v", rows)
	}
	got := map[string]string{}
	for _, subpath := range rows[0]["subpaths"].([]map[string]any) {
		got[s.expand(subpath["path"].(string))] = subpath["kind"].(string)
	}
	for rel, kind := range want {
		path := filepath.Join(home, rel)
		if got[path] != kind {
			t.Errorf("%s classified as %q, want %q", rel, got[path], kind)
		}
	}
	if _, ok := got[filepath.Join(home, "Library/Group Containers/TEAM123.com.example.other")]; ok {
		t.Fatal("an unrelated group container was claimed by the app")
	}
}

func TestOrphanScanIncludesCommonResidualRoots(t *testing.T) {
	home := fixtureHome(t)
	paths := []string{
		"Library/WebKit/com.fixture.gone",
		"Library/HTTPStorages/com.fixture.gone",
		"Library/Application Scripts/TEAM123.com.fixture.gone",
		"Library/Preferences/ByHost/com.fixture.gone.helper.UUID.plist",
		"Library/Saved Application State/com.fixture.gone.savedState",
		"Library/LaunchAgents/com.fixture.gone.helper.plist",
		"Library/Cookies/com.fixture.gone.binarycookies",
		"Library/Logs/DiagnosticReports/FixtureGone_2026.ips",
		"Library/Application Support/CrashReporter/FixtureGone_UUID.plist",
		"Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments/com.fixture.gone.sfl4",
	}
	for _, rel := range paths {
		if filepath.Ext(rel) != "" {
			writeTestFile(t, filepath.Join(home, rel), 4096)
			continue
		}
		fixtureDir(t, home, rel, 4096)
	}

	s := &Scanner{home: home}
	rows := s.scanUnclaimedContainers(home, map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{}, map[string]struct{}{})
	found := map[string]bool{}
	for _, row := range rows {
		if row["checked"] != false {
			t.Errorf("orphan row must stay unchecked: %v", row)
		}
		for _, subpath := range row["subpaths"].([]map[string]any) {
			found[s.expand(subpath["path"].(string))] = true
		}
	}
	for _, rel := range paths {
		if !found[filepath.Join(home, rel)] {
			t.Errorf("orphan scan omitted %s", rel)
		}
	}
}

func TestInstalledBundleSuffixClaimsTeamPrefixedContainers(t *testing.T) {
	home := fixtureHome(t)
	app := filepath.Join(home, "Applications", "Fixture.app")
	writeFile(t, filepath.Join(app, "Contents", "Info.plist"), `<plist><dict>
<key>CFBundleDisplayName</key><string>Fixture</string>
<key>CFBundleIdentifier</key><string>com.fixture.app</string>
</dict></plist>`)
	script := fixtureDir(t, home, "Library/Application Scripts/TEAM123.com.fixture.app", 4096)
	group := fixtureDir(t, home, "Library/Group Containers/TEAM123.com.fixture.app", 4096)

	s := &Scanner{home: home, appDirs: []string{filepath.Join(home, "Applications")}}
	names, ids := s.installedAppIndex(home)
	rows := s.scanUnclaimedContainers(home, map[string]struct{}{}, names, ids, map[string]struct{}{})
	for _, row := range rows {
		for _, subpath := range row["subpaths"].([]map[string]any) {
			path := s.expand(subpath["path"].(string))
			if path == script || path == group {
				t.Errorf("installed app's team-prefixed data was reported as orphaned: %s", path)
			}
		}
	}
}

func TestGroupContainerCandidatesUseExactBundleSuffix(t *testing.T) {
	home := fixtureHome(t)
	want := fixtureDir(t, home, "Library/Group Containers/TEAM123.com.example.app", 4096)
	fixtureDir(t, home, "Library/Group Containers/TEAM123.com.example.app.other", 4096)

	s := &Scanner{home: home}
	got := s.matchingSuffixDirs(filepath.Join(home, "Library/Group Containers"), "com.example.app")
	if len(got) != 1 || got[0] != want {
		t.Fatalf("group container candidates = %v, want only %s", got, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Fatal(err)
	}
}

func TestOrphanOwnershipIncludesInstalledVendorHelpers(t *testing.T) {
	s := &Scanner{}
	if !s.matchesInstalled("com.example.helper", nil, map[string]struct{}{"com.example.suite": {}}) {
		t.Fatal("a helper from the installed app's vendor must not be called orphaned")
	}
	if s.matchesInstalled("com.other.helper", nil, map[string]struct{}{"com.example.suite": {}}) {
		t.Fatal("a different vendor must remain an orphan candidate")
	}
}

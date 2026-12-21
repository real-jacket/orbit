package scanner

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAIUpdaterLeavesAreReviewAndKeepRuntimeDisjoint(t *testing.T) {
	s, apps := ownerScanner(t)
	writeFile(t, filepath.Join(apps, "Codex.app/Contents/Info.plist"), "<plist/>")
	root := "Library/Caches/com.openai.codex/org.sparkle-project.Sparkle/"
	installation := fixtureDir(t, s.home, root+"Installation", 4096)
	downloads := fixtureDir(t, s.home, root+"PersistentDownloads", 8192)
	launcher := fixtureDir(t, s.home, root+"Launcher", 12288)
	rows := rowsByID(s.scanAICaches())
	updater, runtime := rows["ai_codex_updater"], rows["ai_codex_runtime"]
	if updater == nil || updater["tier"] != "review" || updater["checked"] != false || len(subpathPaths(updater)) != 2 {
		t.Fatalf("updater leaves must be unchecked review candidates: %v", updater)
	}
	for _, sub := range updater["subpaths"].([]map[string]any) {
		if sub["tier"] != "review" || sub["checked"] != false {
			t.Fatalf("updater paths must not be recommended: %v", sub)
		}
	}
	if runtime == nil || runtime["tier"] != "protected" || runtime["checked"] != false {
		t.Fatalf("remaining runtime stays inspection-only: %v", runtime)
	}
	info, err := os.Stat(filepath.Join(launcher, "payload.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if got := runtime["subpaths"].([]map[string]any)[0]["sizeGb"]; got != plainGB(allocatedSize(info)) {
		t.Fatalf("runtime size %v must exclude claimed updater bytes", got)
	}
	for _, path := range []string{installation, downloads} {
		if reason := s.cleanupReason(path, true); reason != "" {
			t.Fatalf("idle updater leaf must be reviewable: %s", reason)
		}
	}
	for _, path := range []string{launcher, filepath.Dir(installation), filepath.Join(s.home, "Library/Caches/com.openai.codex")} {
		if _, _, known := aiCleanupData(path, s.home); known || s.CleanupReason(path) == "" {
			t.Fatalf("updater scope escaped into protected runtime: %s", path)
		}
	}
	s.processProbe = func() (string, error) { return "/Applications/Codex.app/Contents/MacOS/Codex\n", nil }
	if reason := s.cleanupReason(installation, true); !strings.Contains(reason, "运行") {
		t.Fatalf("running owner must be kept: %s", reason)
	}
	s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
	s.handleProbe = func(string) (bool, error) { return true, nil }
	if reason := s.cleanupReason(downloads, true); !strings.Contains(reason, "打开") {
		t.Fatalf("open updater cache must be kept: %s", reason)
	}
	s.handleProbe = func(string) (bool, error) { return false, errors.New("fixture lsof failure") }
	if reason := s.cleanupReason(downloads, true); !strings.Contains(reason, "无法确认") {
		t.Fatalf("unknown handles fail closed: %s", reason)
	}
	s.handleProbe = func(string) (bool, error) { return false, nil }
	writeFile(t, filepath.Join(s.home, ".config/mole/whitelist"), "~/Library/Caches/com.openai.codex\n")
	if reason := s.cleanupReason(installation, true); !strings.Contains(reason, "白名单") {
		t.Fatalf("updater leaves must obey whitelist: %s", reason)
	}
}

func TestAINewUpdaterAndCacheFamiliesKeepExactScopes(t *testing.T) {
	for _, tc := range []struct{ id, tool, app, root string }{
		{"claude", "Claude Desktop", "Claude", "Library/Caches/com.anthropic.claudefordesktop.ShipIt"},
		{"antigravity", "Antigravity", "Antigravity", "Library/Caches/com.google.antigravity.ShipIt"},
		{"qoder", "Qoder", "Qoder", "Library/Caches/qoder-updater"},
		{"t3code", "T3 Code", "T3 Code (Alpha)", "Library/Caches/t3code-updater"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s, apps := ownerScanner(t)
			writeFile(t, filepath.Join(apps, tc.app+".app/Contents/Info.plist"), "<plist/>")
			path := fixtureDir(t, s.home, tc.root, 4096)
			row := rowsByID(s.scanAICaches())["ai_"+tc.id+"_updater"]
			if row == nil || row["tier"] != "review" || row["checked"] != false || row["tool"] != tc.tool {
				t.Fatalf("updater must be an unchecked tool review row: %v", row)
			}
			s.processProbe = func() (string, error) { return "/Applications/" + tc.app + ".app/Contents/MacOS/Helper\n", nil }
			if reason := s.cleanupReason(path, true); !strings.Contains(reason, "运行") {
				t.Fatalf("running tool must retain updater: %s", reason)
			}
		})
	}
	for _, tc := range []struct{ tool, cache, personal string }{
		{"Antigravity", "Library/Application Support/Antigravity/GraphiteDawnCache", "Library/Application Support/Antigravity/User"},
		{"Qoder", "Library/Application Support/com.qoder.app.stable/Partitions/qoder-browser/DawnGraphiteCache", "Library/Application Support/com.qoder.app.stable/Partitions/qoder-browser/IndexedDB"},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			s, apps := ownerScanner(t)
			writeFile(t, filepath.Join(apps, tc.tool+".app/Contents/Info.plist"), "<plist/>")
			cache, personal := fixtureDir(t, s.home, tc.cache, 4096), fixtureDir(t, s.home, tc.personal, 4096)
			if s.aiToolUninstalled(tc.tool) || s.cleanupReason(cache, true) != "" || s.cleanupReason(personal, true) == "" {
				t.Fatal("installed tool caches must not authorize personal data")
			}
			if row := ownerRow(s.scanAICaches(), tc.tool, s.relativize(cache)); row == nil || row["tier"] != "safe" || row["checked"] != true {
				t.Fatalf("rebuildable cache should remain recommended: %v", row)
			}
			if _, _, known := aiCleanupData(filepath.Dir(cache), s.home); known {
				t.Fatal("parent profile cannot share a cache exception")
			}
		})
	}
}

func TestAIQoderBundleIDsKeepRenamedAppsInstalled(t *testing.T) {
	for _, id := range []string{"com.qoder.app", "com.qoder.app.stable"} {
		t.Run(id, func(t *testing.T) {
			s, apps := ownerScanner(t)
			writeFile(t, filepath.Join(apps, "Renamed Qoder.app/Contents/Info.plist"), "<plist><dict><key>CFBundleIdentifier</key><string>"+id+"</string></dict></plist>")
			if s.aiToolUninstalled("Qoder") || s.ownerAbsent(qoderOwner, nil) {
				t.Fatal("Qoder must be recognized by either bundle ID, even under another app name")
			}
			personal := fixtureDir(t, s.home, "Library/Application Support/com.qoder.app.stable/User", 4096)
			if reason := s.cleanupReason(personal, true); reason == "" {
				t.Fatal("installed Qoder must retain its personal data")
			}
		})
	}
}

func TestAIClaudeMagpieIdentityKeepsPersonalDataProtected(t *testing.T) {
	for _, name := range []string{"Claude Magpie", "Renamed Magpie"} {
		t.Run(name, func(t *testing.T) {
			s, apps := ownerScanner(t)
			writeFile(t, filepath.Join(apps, name+".app/Contents/Info.plist"), "<plist><dict><key>CFBundleIdentifier</key><string>ai.usemagpie.claude-desktop</string></dict></plist>")
			if name == "Claude Magpie" && s.aiToolUninstalled("Claude Desktop") {
				t.Fatal("Claude Desktop must recognize the Claude Magpie app name")
			}
			for _, rule := range []string{"Library/Application Support/Claude-3p", "Library/Application Support/Claude-Magpie-3p"} {
				if s.ownerAbsent(personalOwners[rule], nil) {
					t.Fatalf("Magpie's bundle ID must retain %s regardless of its app name", rule)
				}
				personal := fixtureDir(t, s.home, rule+"/User", 4096)
				if reason := s.cleanupReason(personal, true); reason == "" {
					t.Fatalf("installed Magpie must retain %s", rule)
				}
			}
		})
	}
}

func TestAIClaudeMagpieRuntimeGuardsSharedCaches(t *testing.T) {
	s, apps := ownerScanner(t)
	writeFile(t, filepath.Join(apps, "Claude Magpie.app/Contents/Info.plist"), "<plist/>")
	for _, root := range []string{"Library/Caches/com.anthropic.claudefordesktop.ShipIt", "Library/Application Support/Claude/Code Cache"} {
		path := fixtureDir(t, s.home, root, 4096)
		s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
		if reason := s.cleanupReason(path, true); reason != "" {
			t.Fatalf("idle shared cache must remain reviewable: %s", reason)
		}
		for _, command := range []string{"/Users/example/Applications/Claude Magpie.app/Contents/MacOS/claude-magpie", "/Users/example/Applications/Claude Magpie.app/Contents/MacOS/Helper", "/usr/local/bin/claude-magpie"} {
			s.processProbe = func() (string, error) { return command + "\n", nil }
			if reason := s.cleanupReason(path, true); !strings.Contains(reason, "运行") {
				t.Errorf("running Magpie must protect %s for %s: %s", root, command, reason)
			}
		}
	}
}

func TestAINewLogRootsAndCodexBlindSpotsStayConservative(t *testing.T) {
	s, apps := ownerScanner(t)
	for _, app := range []string{"Antigravity", "Qoder", "Codex"} {
		writeFile(t, filepath.Join(apps, app+".app/Contents/Info.plist"), "<plist/>")
	}
	oldTime, latestTime := time.Now().Add(-60*24*time.Hour), time.Now().Add(-40*24*time.Hour)
	for _, root := range []string{".gemini/antigravity-cli/log", ".qoder/logs", "Library/Application Support/com.qoder.app.stable/logs"} {
		for _, name := range []string{"old.log", "latest.log", "unknown.txt", "session.jsonl", "nested/old.log"} {
			path := filepath.Join(s.home, root, name)
			writeFile(t, path, "isolated diagnostic fixture")
			modified := oldTime
			if name == "latest.log" {
				modified = latestTime
			}
			if err := os.Chtimes(path, modified, modified); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(filepath.Join(s.home, root, "old.log"), filepath.Join(s.home, root, "alias.log")); err != nil {
			t.Fatal(err)
		}
		if reason := s.cleanupReason(filepath.Join(s.home, root, "old.log"), true); reason != "" {
			t.Fatalf("verified old diagnostic remains reviewable: %s", reason)
		}
		for _, name := range []string{"", "latest.log", "unknown.txt", "session.jsonl", "nested/old.log", "alias.log"} {
			if reason := s.cleanupReason(filepath.Join(s.home, root, name), true); reason == "" {
				t.Fatalf("unrecognized or latest diagnostic cannot be removed: %s/%s", root, name)
			}
		}
	}
	parent := filepath.Join(s.home, ".gemini/antigravity-cli")
	fixtureDir(t, s.home, ".gemini/antigravity-cli/brain", 4096)
	wholeBytes := s.fastDirectorySize(parent, 0).bytes
	for _, root := range []string{"thread_history_1.sqlite", "visualizations", "plugins", "generated_images", "logs_2.sqlite", "logs_2.sqlite-wal", "computer-use", "cache", ".tmp"} {
		path := filepath.Join(s.home, ".codex", root)
		if strings.Contains(root, ".sqlite") {
			writeFile(t, path, "isolated metadata fixture")
		} else {
			path = fixtureDir(t, s.home, ".codex/"+root, 4096)
		}
		if s.cleanupReason(path, true) == "" {
			t.Fatalf("Codex blind spot must remain protected: %s", root)
		}
	}
	rows := rowsByID(s.scanAICaches())
	for _, id := range []string{"ai_antigravity_logs", "ai_qoder_logs"} {
		if row := rows[id]; row == nil || row["tier"] != "review" || row["checked"] != false {
			t.Fatalf("new logs are unchecked review rows: %v", row)
		}
	}
	logs, kept := rows["ai_antigravity_logs"], rows["ai_gemini_sessions"]
	if logs == nil || kept == nil {
		t.Fatal("Antigravity logs and retained work data must both be visible")
	}
	var measured float64
	for _, row := range []map[string]any{logs, kept} {
		for _, sub := range row["subpaths"].([]map[string]any) {
			measured += sub["sizeGb"].(float64)
		}
	}
	if math.Abs(measured-plainGB(wholeBytes)) > 1e-12 {
		t.Fatalf("logs and their parent double-counted bytes: %v vs %v", measured, plainGB(wholeBytes))
	}
	row := rows["ai_codex_workspace_data"]
	if row == nil || row["tier"] != "protected" || row["checked"] != false || len(subpathPaths(row)) != 9 {
		t.Fatalf("all blind spots must be visible but protected: %v", row)
	}
	if err := os.RemoveAll(filepath.Join(apps, "Codex.app")); err != nil {
		t.Fatal(err)
	}
	if row := rowsByID(s.scanAICaches())["ai_codex_workspace_data"]; row == nil || row["tier"] != "protected" || row["checked"] != false {
		t.Fatalf("blind spots must not become removal candidates when Codex is absent: %v", row)
	}
}

func TestAIDiagnosticStreamingHandlesMoreThanOneThousandFiles(t *testing.T) {
	s, _ := ownerScanner(t)
	writeFile(t, filepath.Join(s.home, ".local/bin/copilot"), "installed")
	root := filepath.Join(s.home, ".copilot/logs")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	for index := range 1050 {
		path := filepath.Join(root, fmt.Sprintf("process-%04d.log", index))
		writeFile(t, path, "isolated diagnostic")
		modified := oldTime.Add(time.Duration(index) * time.Minute)
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
	}
	latest := filepath.Join(root, "latest.log")
	writeFile(t, latest, "isolated latest diagnostic")
	modified := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.Chtimes(latest, modified, modified); err != nil {
		t.Fatal(err)
	}
	if reason := s.CleanupReason(filepath.Join(root, "process-0000.log")); reason != "" {
		t.Fatalf("large directory must not hide a verified old log: %s", reason)
	}
	if reason := s.CleanupReason(latest); !strings.Contains(reason, "最新") {
		t.Fatalf("latest old log must remain protected: %s", reason)
	}
	recent := filepath.Join(root, "recent.log")
	writeFile(t, recent, "isolated recent diagnostic")
	if reason := s.CleanupReason(recent); !strings.Contains(reason, "30 天") {
		t.Fatalf("recent diagnostic must remain protected: %s", reason)
	}
	row := rowsByID(s.scanAICaches())["ai_copilot_logs"]
	if row == nil || len(subpathPaths(row)) > 200 || len(subpathPaths(row)) == 0 {
		t.Fatalf("streamed listing must stay bounded and useful: %v", row)
	}
	for _, warning := range scanReadWarnings(s.home) {
		if warning["path"] == root && strings.Contains(warning["reason"].(string), "200") {
			return
		}
	}
	t.Fatal("large log listing must preserve the 200-file warning")
}

func TestAIDiagnosticStreamingDeadlineAndSymlinkFailClosed(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "old.log"), "isolated")
	visit := func(string, os.FileInfo) bool { t.Fatal("expired scan must not authorize a file"); return true }
	if err := walkAIDiagnosticFiles(root, "Qoder", time.Now().Add(-time.Second), visit); err == nil {
		t.Fatal("expired stream must report a failure")
	}
	alias := filepath.Join(t.TempDir(), "logs")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	if err := walkAIDiagnosticFiles(alias, "Qoder", time.Now().Add(time.Second), visit); err == nil {
		t.Fatal("linked log roots must be refused")
	}
}

func TestBuildOpenFileMatcherIndexesExactPathsAndAncestors(t *testing.T) {
	matcher := buildOpenFileMatcher([]string{"/a/bc/open.log", "/a/b/file.log", "/other/dir/../active", "/a/b/file.log"})
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"/a/b/file.log", true}, {"/a/b", true}, {"/a", true}, {"/", true}, {"/a/bc", true},
		{"/a/bc/open", false}, {"/a/b/file.log/child", false}, {"/a/bcd", false}, {"/other/active", true}, {"/a/b/../b/", true},
	} {
		if open, err := matcher(tc.path); err != nil || open != tc.want {
			t.Errorf("matcher(%q) = %v, %v; want %v", tc.path, open, err, tc.want)
		}
	}
	if open, err := buildOpenFileMatcher([]string{"/a/bc/file"})("/a/b"); err != nil || open {
		t.Fatal("sibling prefixes must not share open handles")
	}
	for _, names := range [][]string{nil, {}, {"relative"}} {
		if open, err := buildOpenFileMatcher(names)("/a"); !open || err == nil {
			t.Fatal("empty or invalid snapshots must fail closed")
		}
	}
	if open, err := buildOpenFileMatcher([]string{"/"})("/"); !open || err != nil {
		t.Fatal("an exact root handle must be recognized")
	}
}

func TestAINewVersionLayoutsPreserveCurrentBackupAndLiveGuards(t *testing.T) {
	count := 0
	for _, spec := range aiVersionSpecs {
		if spec.tool != "Codex" && !strings.Contains(spec.root, "Claude-3p") && !strings.Contains(spec.root, "Claude-Magpie-3p") {
			continue
		}
		count++
		t.Run(spec.root, func(t *testing.T) {
			s, apps := ownerScanner(t)
			app := "Codex"
			if spec.tool == "Claude Desktop" {
				app = filepath.Base(filepath.Dir(spec.root))
			}
			writeFile(t, filepath.Join(apps, app+".app/Contents/Info.plist"), "<plist/>")
			var paths []string
			for index, version := range []string{"0.177.0-aarch64-apple-darwin", "0.178.0-aarch64-apple-darwin", "0.179.0-aarch64-apple-darwin"} {
				if !validAIVersionName(version) {
					t.Fatalf("daemon version suffix must be recognized: %s", version)
				}
				path := fixtureDir(t, s.home, spec.root+"/"+version, 4096)
				modified := time.Unix(1_700_000_000+int64(index)*100, 0)
				if err := os.Chtimes(path, modified, modified); err != nil {
					t.Fatal(err)
				}
				paths = append(paths, path)
			}
			active := filepath.Join(s.home, spec.marker)
			if spec.marker != "" {
				writeFile(t, active, filepath.Base(paths[2])+"\n")
			} else {
				active = filepath.Join(s.home, spec.launcher)
				if err := os.MkdirAll(filepath.Dir(active), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(paths[2], active); err != nil {
					t.Fatal(err)
				}
			}
			rows := rowsByID(s.scanAICaches())
			for index, path := range paths {
				want := "protected"
				if index == 0 {
					want = "review"
				}
				if row := rows["ai_version:"+path]; row == nil || row["tier"] != want || row["checked"] != false {
					t.Fatalf("version must be an unchecked %s row: %v", want, row)
				}
			}
			if s.cleanupReason(paths[0], true) != "" || s.CleanupReason(filepath.Dir(paths[0])) == "" || isAIVersionEntry(filepath.Join(paths[0], "payload.bin"), s.home) {
				t.Fatal("only complete verified old versions may be selected")
			}
			s.processProbe = func() (string, error) { return filepath.Join(paths[0], "payload.bin") + "\n", nil }
			if reason := s.cleanupReason(paths[0], true); !strings.Contains(reason, "运行") {
				t.Fatalf("running old version must be protected: %s", reason)
			}
			if spec.tool == "Claude Desktop" {
				s.processProbe = func() (string, error) {
					return "/Applications/" + app + ".app/Contents/MacOS/Claude Helper (Renderer)\n", nil
				}
				if reason := s.cleanupReason(paths[0], true); !strings.Contains(reason, "运行") {
					t.Fatalf("variant app helper must protect its versions: %s", reason)
				}
				if strings.Contains(spec.root, "Claude-Magpie-3p") {
					for _, command := range []string{"/Users/example/Applications/Claude Magpie.app/Contents/MacOS/claude-magpie", "/usr/local/bin/claude-magpie"} {
						s.processProbe = func() (string, error) { return command + "\n", nil }
						if reason := s.cleanupReason(paths[0], true); !strings.Contains(reason, "运行") {
							t.Errorf("real Magpie process must protect its old versions: %s: %s", command, reason)
						}
					}
				}
			}
			s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
			s.handleProbe = func(string) (bool, error) { return true, nil }
			if reason := s.cleanupReason(paths[0], true); !strings.Contains(reason, "打开") {
				t.Fatalf("open old version must be kept: %s", reason)
			}
			s.handleProbe = func(string) (bool, error) { return false, nil }
			if err := os.Remove(active); err != nil {
				t.Fatal(err)
			}
			for _, version := range s.versionInventory(spec, true) {
				if version.reason == "" {
					t.Fatal("missing launcher or marker must protect all versions")
				}
			}
		})
	}
	if count != 5 {
		t.Fatalf("missing new version layouts: got %d", count)
	}
}

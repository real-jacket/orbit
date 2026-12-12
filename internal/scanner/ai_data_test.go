package scanner

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAIDesktopCachesHaveNarrowIdleCleanupScopes(t *testing.T) {
	home := fixtureHome(t)
	apps := t.TempDir()
	writeFile(t, filepath.Join(apps, "Claude.app/Contents/Info.plist"), "<plist/>") // the owner is installed, so its personal data stays protected
	scanner := &Scanner{home: home, appDirs: []string{apps}, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	cache := fixtureDir(t, home, "Library/Application Support/Claude/Code Cache", 4096)
	personal := fixtureDir(t, home, "Library/Application Support/Claude/IndexedDB", 4096)
	if reason := scanner.CleanupReason(cache); reason != "" {
		t.Fatalf("a verified idle Chromium code cache should be separately reviewable: %s", reason)
	}
	if reason := scanner.CleanupReason(personal); reason == "" {
		t.Fatal("an AI app's personal data cannot share the cache exception")
	}
	rows := scanner.scanAICaches()
	found := false
	for _, row := range rows {
		for _, path := range row["subpaths"].([]map[string]any) {
			if path["path"] == scanner.relativize(cache) {
				found = true
				if row["tool"] != "Claude Desktop" || row["tier"] != "safe" || row["checked"] != true || path["checked"] != true || path["reason"] == "" {
					t.Fatalf("an idle app cache is recommended with a reason: %v", row)
				}
			}
		}
	}
	if !found {
		t.Fatal("Claude Desktop's real cache is absent from AI cleanup")
	}
	scanner.processProbe = func() (string, error) {
		return "/Applications/Claude.app/Contents/MacOS/Claude Helper (Renderer)\n", nil
	}
	if reason := scanner.CleanupReason(cache); !strings.Contains(reason, "运行") {
		t.Fatalf("a helper that started after preview must protect the cache: %s", reason)
	}
	scanner.processProbe = func() (string, error) { return "/usr/bin/idle\n", nil }
	scanner.handleProbe = func(string) (bool, error) { return true, nil }
	if reason := scanner.CleanupReason(cache); !strings.Contains(reason, "打开") {
		t.Fatalf("an open cache stays protected even if its owner name is unknown: %s", reason)
	}
}

func TestCodexAndT3PreviewCachesKeepProfilesAndLiveData(t *testing.T) {
	s, _ := ownerScanner(t)
	var caches []string
	for _, root := range []string{
		"Library/Caches/Codex/Default/Cache",
		"Library/Caches/Codex/Default/Partitions/codex-browser-app/Code Cache",
		"Library/Caches/Codex/codex-browser-app/Cache",
		"Library/Application Support/t3code-v2/Partitions/t3code-preview-main/Cache",
		"Library/Application Support/T3 Code (Alpha)/Partitions/t3code-preview-old/Code Cache",
	} {
		cache := fixtureDir(t, s.home, root, 4096)
		caches = append(caches, cache)
		if reason := s.cleanupReason(cache, true); reason != "" {
			t.Fatalf("an idle, closed cache leaf must be reviewable: %s: %s", root, reason)
		}
	}
	for _, root := range []string{
		"Library/Caches/Codex", "Library/Caches/Codex/Default/Cookies",
		"Library/Application Support/t3code-v2", "Library/Application Support/t3code-v2/Cache",
		"Library/Application Support/t3code-v2/Partitions/default/Cache",
		"Library/Application Support/t3code-v2/Partitions/t3code-preview-main/IndexedDB",
		"Library/Application Support/t3code-v2/Partitions/t3code-preview-main/Service Worker",
		".t3/threads",
	} {
		path := fixtureDir(t, s.home, root, 4096)
		if reason := s.cleanupReason(path, true); reason == "" {
			t.Errorf("a profile, login or thread store must never share the cache exception: %s", root)
		}
	}
	rows := s.scanAICaches()
	for i, path := range caches {
		tool := "Codex"
		if i >= 3 {
			tool = "T3 Code"
		}
		if row := ownerRow(rows, tool, s.relativize(path)); row == nil || row["tier"] != "safe" || row["checked"] != true {
			t.Errorf("resolved cache leaves must reach the actual AI catalog: %s: %v", path, row)
		}
	}
	s.processProbe = func() (string, error) { return "/Applications/T3 Code Beta.app/Contents/MacOS/Helper\n", nil }
	if reason := s.cleanupReason(caches[3], true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("a T3 build or helper that starts after scan must retain previews: %q", reason)
	}
	s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
	s.handleProbe = func(string) (bool, error) { return true, nil }
	if reason := s.cleanupReason(caches[0], true); !strings.Contains(reason, "打开") {
		t.Fatalf("a live Codex cache handle must block removal: %q", reason)
	}
	s.handleProbe = func(string) (bool, error) { return false, nil }
	alias := filepath.Join(s.home, "Library/Application Support/t3code-v2/Partitions/t3code-preview-link")
	if err := os.Symlink(filepath.Join(s.home, ".t3"), alias); err != nil {
		t.Fatal(err)
	}
	if reason := s.cleanupReason(filepath.Join(alias, "Cache"), true); reason == "" {
		t.Fatal("a preview-named link must not expand cleanup into thread storage")
	}
}

func TestAIAgentDiagnosticsUseExactFilesAndRetention(t *testing.T) {
	home := fixtureHome(t)
	scanner := &Scanner{home: home, appDirs: []string{t.TempDir()}, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	writeFile(t, filepath.Join(home, ".local/bin/copilot"), "installed") // keep rules apply while the tool is installed
	root := filepath.Join(home, ".copilot/logs")
	old := filepath.Join(root, "process-old.log")
	latest := filepath.Join(root, "process-current.log")
	transcript := filepath.Join(root, "transcript.jsonl")
	writeFile(t, old, "old diagnostic")
	writeFile(t, latest, "current diagnostic")
	writeFile(t, transcript, "session data")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	for _, path := range []string{old, latest, transcript} {
		if err := os.Chtimes(path, oldTime, oldTime); err != nil {
			t.Fatal(err)
		}
	}
	latestTime := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.Chtimes(latest, latestTime, latestTime); err != nil {
		t.Fatal(err)
	}
	if reason := scanner.CleanupReason(old); reason != "" {
		t.Fatalf("a closed old diagnostic should be explicitly reviewable: %s", reason)
	}
	if reason := scanner.CleanupReason(latest); !strings.Contains(reason, "最新") {
		t.Fatalf("even an old last diagnostic must be retained: %s", reason)
	}
	if reason := scanner.CleanupReason(transcript); reason == "" {
		t.Fatal("a JSONL transcript cannot be classified as a disposable log")
	}
	if reason := scanner.CleanupReason(root); reason == "" {
		t.Fatal("diagnostic directories cannot be moved whole")
	}
	rows := scanner.scanAICaches()
	found := false
	for _, row := range rows {
		if row["tool"] != "GitHub Copilot CLI" || row["band"] != "诊断日志" {
			continue
		}
		found = true
		if row["checked"] != true || row["tier"] != "safe" {
			t.Fatalf("closed logs older than 30 days are recommended: %v", row)
		}
		for _, path := range row["subpaths"].([]map[string]any) {
			if path["path"] == scanner.relativize(transcript) {
				t.Fatal("transcripts must stay outside the diagnostic candidate set")
			}
		}
	}
	if !found {
		t.Fatal("Copilot diagnostics are not included in the AI inventory")
	}
	if err := os.Chtimes(old, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "30") {
		t.Fatalf("a log updated after preview must no longer be disposable: %s", reason)
	}
}

func TestAdditionalAgentSessionAndModelDataStayProtected(t *testing.T) {
	scanner := &Scanner{home: fixtureHome(t), appDirs: []string{t.TempDir()}}
	// Every owner is installed (a launcher or an editor extension), otherwise the data is leftover and reviewable.
	for _, owner := range []string{".local/bin/copilot", ".local/bin/cn", ".local/bin/windsurf", ".local/bin/lms", ".local/bin/gemini", ".local/bin/opencode",
		".vscode/extensions/rooveterinaryinc.roo-cline-1/package.json", ".vscode/extensions/saoudrizwan.claude-dev-1/package.json"} {
		writeFile(t, filepath.Join(scanner.home, owner), "installed")
	}
	for _, relative := range []string{
		".gemini/tmp/session.json", ".copilot/session-state/session.json", ".copilot/mcp-secrets/token",
		".local/share/opencode/opencode.db", ".local/share/opencode/snapshot/repo", ".continue/sessions/session.json",
		".codeium/windsurf/cascade/session", ".lmstudio/models/model.gguf",
		"Library/Application Support/Code/User/globalStorage/rooveterinaryinc.roo-cline/task",
		"Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev/task",
	} {
		path := filepath.Join(scanner.home, relative)
		writeFile(t, path, "protected AI data")
		if reason := scanner.CleanupReason(path); reason == "" {
			t.Errorf("agent session, credentials or models were offered as removable: %s", relative)
		}
	}
}

func TestAIToolUninstalledUsesTheSameLauncherFoldersAsProtection(t *testing.T) {
	scanner := &Scanner{home: fixtureHome(t), appDirs: []string{t.TempDir()}}
	t.Setenv("PATH", t.TempDir())
	launcher := filepath.Join(scanner.home, ".opencode/bin/opencode")
	writeFile(t, launcher, "launcher")
	if scanner.aiToolUninstalled("OpenCode") {
		t.Fatal("a launcher under .opencode/bin must count as installed")
	}
	if err := os.Remove(launcher); err != nil {
		t.Fatal(err)
	}
	if !scanner.aiToolUninstalled("OpenCode") {
		t.Fatal("OpenCode must be uninstalled once its launcher is gone")
	}
}

func TestAIDataExceptionsKeepWhitelistAndAliasProtection(t *testing.T) {
	home := fixtureHome(t)
	cache := fixtureDir(t, home, "Library/Application Support/Claude/GPUCache", 4096)
	scanner := &Scanner{home: home, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	writeWhitelist(t, home, "~/Library/Application Support")
	before, err := os.ReadFile(WhitelistPath(home))
	if err != nil {
		t.Fatal(err)
	}
	if reason := scanner.CleanupReason(cache); !strings.Contains(reason, "白名单") {
		t.Fatalf("specific cache recognition cannot override the user's parent whitelist: %s", reason)
	}
	scanner.scanAICaches()
	after, err := os.ReadFile(WhitelistPath(home))
	if err != nil || string(after) != string(before) {
		t.Fatal("AI inventory changed the user's protection policy")
	}
	writeWhitelist(t, home)
	alias := filepath.Join(home, "Library/Application Support/Claude/Cache")
	if err := os.Symlink(filepath.Join(home, ".codex/sessions"), alias); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(home, ".codex/sessions/session.json"), "session")
	if reason := scanner.CleanupReason(alias); reason == "" {
		t.Fatal("a cache-named symlink cannot authorize removing session data")
	}
	scanner.processProbe = func() (string, error) { return "", errors.New("process state unavailable") }
	if reason := scanner.CleanupReason(cache); reason == "" {
		t.Fatal("missing process evidence must retain the recognized cache")
	}
}

func TestAICacheCaseAliasesKeepWhitelistProtection(t *testing.T) {
	home := fixtureHome(t)
	cache := fixtureDir(t, home, "Library/Application Support/Claude/GPUCache", 4096)
	alias := filepath.Join(home, "library/application support/claude/gpucache")
	original, err := os.Stat(cache)
	if err != nil {
		t.Fatal(err)
	}
	alternate, err := os.Stat(alias)
	if os.IsNotExist(err) {
		t.Skip("the fixture filesystem distinguishes path case")
	}
	if err != nil || !os.SameFile(original, alternate) {
		t.Fatalf("cannot verify a case-insensitive cache alias: %v", err)
	}
	t.Setenv("MOLE_STUDIO_TRASH_DIR", t.TempDir())
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	scanner := &Scanner{home: home, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	for _, pattern := range []string{"~/Library/Application Support/Claude/GPUCache", "~/Library/Application Support/Claude", "~/Library/Application Support/Claude/GPU*", "~/Library/Application Support/Claude/GPUCache & ~/.gemini"} {
		t.Run(pattern, func(t *testing.T) {
			writeWhitelist(t, home, pattern)
			before, err := os.ReadFile(WhitelistPath(home))
			if err != nil {
				t.Fatal(err)
			}
			if reason := scanner.CleanupReason(alias); !strings.Contains(reason, "白名单") {
				t.Fatalf("a different spelling of the same cache bypassed its whitelist: %q", reason)
			}
			outcome := scanner.TrashPaths([]string{alias})
			if len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 || !exists(filepath.Join(cache, "payload.bin")) {
				t.Fatalf("a whitelisted case alias reached the file move boundary: %+v", outcome)
			}
			after, err := os.ReadFile(WhitelistPath(home))
			if err != nil || string(after) != string(before) {
				t.Fatal("case-alias protection rewrote the user's whitelist")
			}
		})
	}
}

func TestAIAgentLogLatestReferenceAndOpenHandleAreRetained(t *testing.T) {
	home := fixtureHome(t)
	installOwners(t, home)
	root := filepath.Join(home, ".claude/debug")
	old := filepath.Join(root, "old.txt")
	current := filepath.Join(root, "current.txt")
	writeFile(t, old, "old diagnostic")
	writeFile(t, current, "current diagnostic")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	if err := os.Chtimes(old, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	scanner := &Scanner{home: home, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	latest := filepath.Join(root, "latest")
	if err := os.Symlink(old, latest); err != nil {
		t.Fatal(err)
	}
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "latest") {
		t.Fatalf("a latest log target must be retained independently of its age: %s", reason)
	}
	if err := os.Remove(latest); err != nil {
		t.Fatal(err)
	}
	scanner.handleProbe = func(string) (bool, error) { return true, nil }
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "打开") {
		t.Fatalf("an open old log cannot be removed: %s", reason)
	}
	scanner.handleProbe = func(string) (bool, error) { return false, nil }
	scanner.processProbe = func() (string, error) { return "/usr/local/bin/claude\n", nil }
	if reason := scanner.CleanupReason(old); reason != "" {
		t.Fatalf("closed 30+ day old diagnostic log should remain cleanable while Claude Code runs: %s", reason)
	}
	scanner.processProbe = func() (string, error) { return "/usr/bin/idle\n", nil }
	if err := os.Link(old, filepath.Join(home, "saved-diagnostic.txt")); err != nil {
		t.Fatal(err)
	}
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "硬链接") {
		t.Fatalf("a diagnostic shared with another path remains protected: %s", reason)
	}
}

func TestAIAgentCachesStayDisjointAndReportWhitelistExclusions(t *testing.T) {
	home := fixtureHome(t)
	cache := fixtureDir(t, home, "Library/Caches/Cursor", 4096)
	codeCache := fixtureDir(t, home, "Library/Application Support/Claude/Code Cache", 4096)
	scanner := &Scanner{home: home, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	for _, row := range scanner.scanCleanGroups() {
		for _, path := range subpathPaths(row) {
			if path == scanner.relativize(cache) {
				t.Fatal("the same AI cache is reported again by generic cleanup")
			}
		}
	}
	writeWhitelist(t, home, "~/Library/Application Support")
	scanner.refreshWhitelist()
	rows := scanner.aiExcludedRoots()
	if len(rows) != 1 || rows[0]["path"] != scanner.relativize(codeCache) || rows[0]["tool"] != "Claude Desktop" {
		t.Fatalf("a recognized AI cache must explain its whitelist exclusion: %v", rows)
	}
	for _, row := range scanner.scanAICaches() {
		for _, path := range subpathPaths(row) {
			if path == scanner.relativize(codeCache) {
				t.Fatal("excluded cache evidence cannot re-add a protected candidate")
			}
		}
	}
}

func TestAIDiagnosticLimitRemainsVisibleAfterSafetyChecks(t *testing.T) {
	home := fixtureHome(t)
	root := filepath.Join(home, ".copilot/logs")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	for index := range 202 {
		path := filepath.Join(root, fmt.Sprintf("process-%03d.log", index))
		writeFile(t, path, "diagnostic")
		if err := os.Chtimes(path, oldTime.Add(time.Duration(index)*time.Minute), oldTime.Add(time.Duration(index)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	scanner := &Scanner{home: home, processProbe: func() (string, error) { return "/usr/bin/idle\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
	rows := scanner.scanAICaches()
	for _, row := range rows {
		if row["tool"] == "GitHub Copilot CLI" && row["band"] == "诊断日志" && len(row["subpaths"].([]map[string]any)) > 200 {
			t.Fatal("diagnostic candidates exceeded the declared sample limit")
		}
	}
	for _, warning := range scanReadWarnings(home) {
		if warning["path"] == root && strings.Contains(warning["reason"].(string), "200") {
			return
		}
	}
	t.Fatal("the diagnostic sample limit disappeared after per-file safety checks")
}

func TestAIOldDiagnosticLogsRemainCleanableWhileToolRunsUnlessOpen(t *testing.T) {
	home := fixtureHome(t)
	writeFile(t, filepath.Join(home, ".local/bin/copilot"), "installed")
	root := filepath.Join(home, ".copilot/logs")
	old := filepath.Join(root, "old.log")
	latest := filepath.Join(root, "latest.log")
	writeFile(t, old, "old diagnostic")
	writeFile(t, latest, "latest diagnostic")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	latestTime := time.Now().Add(-40 * 24 * time.Hour)
	if err := os.Chtimes(old, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(latest, latestTime, latestTime); err != nil {
		t.Fatal(err)
	}
	scanner := &Scanner{
		home:         home,
		appDirs:      []string{t.TempDir()},
		processProbe: func() (string, error) { return "/usr/local/bin/copilot\n", nil },
		handleProbe:  func(string) (bool, error) { return false, nil },
	}
	if reason := scanner.CleanupReason(old); reason != "" {
		t.Fatalf("closed 30+ day old diagnostic log should be cleanable even while tool runs: %s", reason)
	}
	scanner.handleProbe = func(string) (bool, error) { return true, nil }
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "打开") {
		t.Fatalf("open diagnostic log must stay protected: %s", reason)
	}
	// When the owner is uninstalled (!keep), an active process must still protect the log.
	if err := os.Remove(filepath.Join(home, ".local/bin/copilot")); err != nil {
		t.Fatal(err)
	}
	scanner.handleProbe = func(string) (bool, error) { return false, nil }
	if reason := scanner.CleanupReason(old); !strings.Contains(reason, "正在运行") {
		t.Fatalf("running process of an uninstalled tool must still protect its logs: %s", reason)
	}
}

func TestExpandedAIToolCachesAreRecognized(t *testing.T) {
	home := fixtureHome(t)
	apps := t.TempDir()
	for _, app := range []string{"Trae.app", "Kiro.app", "Cherry Studio.app", "Jan.app"} {
		writeFile(t, filepath.Join(apps, app, "Contents/Info.plist"), "<plist/>")
	}
	scanner := &Scanner{
		home:         home,
		appDirs:      []string{apps},
		processProbe: func() (string, error) { return "/usr/bin/idle\n", nil },
		handleProbe:  func(string) (bool, error) { return false, nil },
	}
	for _, tc := range []struct{ tool, cacheRel, personalRel, proc string }{
		{"Trae", "Library/Application Support/Trae/Code Cache", "Library/Application Support/Trae/User", "/Applications/Trae.app/Contents/MacOS/Trae\n"},
		{"Kiro", "Library/Application Support/Kiro/GPUCache", "Library/Application Support/Kiro/User", "/Applications/Kiro.app/Contents/MacOS/Kiro\n"},
		{"Cherry Studio", "Library/Application Support/CherryStudio/Cache", "Library/Application Support/CherryStudio/IndexedDB", "/Applications/Cherry Studio.app/Contents/MacOS/Cherry Studio\n"},
		{"Jan", "Library/Application Support/Jan/Cache", "Library/Application Support/Jan/models", "/Applications/Jan.app/Contents/MacOS/Jan\n"},
	} {
		cache := fixtureDir(t, home, tc.cacheRel, 4096)
		personal := fixtureDir(t, home, tc.personalRel, 4096)
		scanner.processProbe = func() (string, error) { return "/usr/bin/idle\n", nil }
		if reason := scanner.CleanupReason(cache); reason != "" {
			t.Errorf("%s cache should be cleanable when idle: %s", tc.tool, reason)
		}
		if reason := scanner.CleanupReason(personal); reason == "" {
			t.Errorf("%s personal data must stay protected when installed", tc.tool)
		}
		scanner.processProbe = func() (string, error) { return tc.proc, nil }
		if reason := scanner.CleanupReason(cache); !strings.Contains(reason, "正在运行") {
			t.Errorf("%s cache must stay protected while running: %s", tc.tool, reason)
		}
	}
}

func TestAIModelInspectionExpandsPerModelDirectories(t *testing.T) {
	home := fixtureHome(t)
	writeFile(t, filepath.Join(home, ".local/bin/lms"), "installed")
	hfModel := fixtureDir(t, home, ".cache/huggingface/hub/models--Qwen--Qwen2.5-7B", 4096)
	hfDataset := fixtureDir(t, home, ".cache/huggingface/hub/datasets--org--ds", 4096)
	hfXet := fixtureDir(t, home, ".cache/huggingface/xet", 4096)
	lmsModel := fixtureDir(t, home, ".lmstudio/models/lmstudio-community/Llama-3.2-3B", 4096)
	lmsFile := filepath.Join(home, ".lmstudio/models/lmstudio-community/mixed.gguf")
	writeFile(t, lmsFile, "gguf")
	scanner := &Scanner{
		home:         home,
		appDirs:      []string{t.TempDir()},
		processProbe: func() (string, error) { return "/usr/bin/idle\n", nil },
		handleProbe:  func(string) (bool, error) { return false, nil },
	}
	want := map[string]bool{
		scanner.relativize(hfModel):   false,
		scanner.relativize(hfDataset): false,
		scanner.relativize(hfXet):     false,
		scanner.relativize(lmsModel):  false,
		scanner.relativize(lmsFile):   false,
	}
	for _, row := range scanner.scanAICaches() {
		if row["tier"] != "protected" {
			continue
		}
		for _, sub := range row["subpaths"].([]map[string]any) {
			if p, ok := sub["path"].(string); ok {
				if _, tracked := want[p]; tracked {
					want[p] = true
				}
			}
		}
	}
	for p, seen := range want {
		if !seen {
			t.Errorf("expected protected model entry %s to be listed", p)
		}
	}
}

func TestAISessionRetentionDaysConfigurable(t *testing.T) {
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	t.Cleanup(func() { aiSessionRetentionDays.Store(0) })
	aiSessionRetentionDays.Store(0)
	s := &Scanner{home: fixtureHome(t)}
	if AISessionRetentionDays() != 90 {
		t.Fatalf("default retention should be 90 days, got %d", AISessionRetentionDays())
	}
	if s.SetAISessionRetentionDays(7) {
		t.Fatal("unsupported retention day count must be rejected")
	}
	for _, days := range []int{14, 30, 90} {
		if !s.SetAISessionRetentionDays(days) {
			t.Fatalf("SetAISessionRetentionDays(%d) failed", days)
		}
		aiSessionRetentionDays.Store(0) // force reload from disk
		if got := AISessionRetentionDays(); got != days {
			t.Fatalf("after reload from disk, expected %d days, got %d", days, got)
		}
	}
}

func TestCodexDynamicMCPPartitionsAndMV3Guards(t *testing.T) {
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	s, _ := ownerScanner(t)
	mcpCache := fixtureDir(t, s.home, "Library/Caches/Codex/Default/Partitions/mcp-sandbox-1/Cache", 4096)
	mcpState := fixtureDir(t, s.home, "Library/Caches/Codex/Default/Partitions/mcp-sandbox-1/IndexedDB", 4096)
	if reason := s.cleanupReason(mcpCache, true); reason != "" {
		t.Fatalf("dynamic Codex MCP partition cache should be cleanable when idle: %s", reason)
	}
	if reason := s.cleanupReason(mcpState, true); reason == "" {
		t.Fatal("dynamic Codex MCP partition IndexedDB must stay protected")
	}
	if row := ownerRow(s.scanAICaches(), "Codex", s.relativize(mcpCache)); row == nil || row["tier"] != "safe" {
		t.Fatalf("dynamic Codex MCP partition cache missing from AI catalog: %v", row)
	}
	// Running Codex must protect dynamic partition caches.
	s.processProbe = func() (string, error) { return "/Applications/Codex.app/Contents/MacOS/Codex\n", nil }
	if reason := s.cleanupReason(mcpCache, true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("running Codex must protect dynamic MCP partition cache: %s", reason)
	}
	s.processProbe = func() (string, error) { return "/usr/bin/idle\n", nil }
	// Unnormalized double-slash path must not bypass partition validation.
	doubleSlash := filepath.Join(s.home, "Library/Caches/Codex/Default/Partitions") + "//Cache"
	if reason := s.cleanupReason(doubleSlash, true); reason == "" {
		t.Fatal("unnormalized double-slash partition path must be rejected")
	}
	// Symlink partition or symlink cache leaf must be rejected and not scanned.
	outside := fixtureDir(t, s.home, "Documents/outside-target", 4096)
	symPart := filepath.Join(s.home, "Library/Caches/Codex/Default/Partitions/mcp-link")
	if err := os.Symlink(outside, symPart); err != nil {
		t.Fatal(err)
	}
	if reason := s.cleanupReason(filepath.Join(symPart, "Cache"), true); reason == "" {
		t.Fatal("symlink partition cache must be rejected")
	}
	symLeafParent := fixtureDir(t, s.home, "Library/Caches/Codex/Default/Partitions/mcp-leaf-link", 0)
	symLeaf := filepath.Join(symLeafParent, "Cache")
	if err := os.Symlink(outside, symLeaf); err != nil {
		t.Fatal(err)
	}
	if reason := s.cleanupReason(symLeaf, true); reason == "" {
		t.Fatal("symlink cache leaf must be rejected")
	}
	for _, rel := range []string{
		"Library/Application Support/Google/Chrome/Default/Service Worker",
		"Library/Application Support/Google/Chrome/Default/Service Worker/ScriptCache",
		"Library/Application Support/Google/Chrome/Default/Local Extension Settings",
		"Library/Application Support/Steam/steamapps/common/Game",
		"Library/Application Support/Steam/steamapps/workshop/content",
		"Library/Caches/ms-playwright-mcp/mcp-1/Default",
		".yarn/berry/cache",
		".jupyter/runtime",
		".prometheus/data",
	} {
		p := fixtureDir(t, s.home, rel, 4096)
		if reason := s.CleanupReason(p); reason == "" {
			t.Errorf("protected path %s must not be offered for cleanup", rel)
		}
	}
	// Service Worker/CacheStorage remains cleanable (not blocked by MV3 guard).
	cacheStorage := fixtureDir(t, s.home, "Library/Application Support/Google/Chrome/Default/Service Worker/CacheStorage", 4096)
	if _, protected := builtinCleanupProtection(cacheStorage, s.home, nil); protected {
		t.Fatal("Service Worker/CacheStorage must remain outside MV3 protection")
	}
	// Non-Library user project directory with matching name must not be blocked by MV3 guard.
	projDir := fixtureDir(t, s.home, "Projects/demo/extension scripts", 4096)
	if _, protected := builtinCleanupProtection(projDir, s.home, nil); protected {
		t.Fatal("non-Library project directory must not be blocked by MV3 guard")
	}
	// RestoreTrash must still be allowed to restore a historical Service Worker/ScriptCache entry.
	scriptCache := filepath.Join(s.home, "Library/Application Support/Google/Chrome/Default/Service Worker/ScriptCache")
	if _, protected := builtinCleanupProtection(scriptCache, s.home, ownerRule); protected {
		t.Fatal("RestoreTrash ownerRule must allow restoring historical Service Worker/ScriptCache")
	}
}

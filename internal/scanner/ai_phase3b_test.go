package scanner

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAIPhase3BDesktopCacheLeavesStayNarrowAndDisjoint(t *testing.T) {
	for _, tc := range []struct {
		id, tool, app, support string
		leaves                 []string
	}{
		{"ai_deepseek_cache", "DeepSeek Harness", "DeepSeek Harness", "Library/Application Support/@deepseek-ai/dsh-desktop", []string{"Cache", "Code Cache", "GPUCache", "GraphiteDawnCache", "GPUPersistentCache", "DawnGraphiteCache", "DawnWebGPUCache"}},
		{"ai_claude_cache", "Claude Desktop", "Claude-3p", "Library/Application Support/Claude-3p", []string{"Cache", "Code Cache", "GPUCache", "GraphiteDawnCache", "GPUPersistentCache"}},
		{"ai_claude_cache", "Claude Desktop", "Claude-Magpie-3p", "Library/Application Support/Claude-Magpie-3p", []string{"Cache", "Code Cache", "GPUCache", "GraphiteDawnCache", "GPUPersistentCache"}},
		{"ai_ollama_cache", "Ollama", "Ollama", "Library/Caches", []string{"com.ollama.ollama"}},
	} {
		t.Run(tc.app, func(t *testing.T) {
			s, apps := ownerScanner(t)
			writeFile(t, filepath.Join(apps, tc.app+".app/Contents/Info.plist"), "<plist/>")
			if s.aiToolUninstalled(tc.tool) {
				t.Fatal("cache owner was not recognized as installed")
			}
			var paths []string
			var want int64
			for _, leaf := range tc.leaves {
				path := fixtureDir(t, s.home, tc.support+"/"+leaf, 4096)
				paths = append(paths, path)
				want += s.fastDirectorySize(path, 0).bytes
				entry, _, known := aiCleanupData(path, s.home)
				if !known || entry.spec.ID != tc.id || s.cleanupReason(path, true) != "" {
					t.Fatalf("exact idle rebuildable leaf not accepted: %s", path)
				}
			}
			rows := s.scanAICaches()
			row := rowsByID(rows)[tc.id]
			if row == nil || row["tier"] != "safe" || row["checked"] != true || row["tool"] != tc.tool || len(subpathPaths(row)) != len(paths) || math.Abs(row["sizeGb"].(float64)-plainGB(want)) > 1e-12 {
				t.Fatalf("cache leaves were omitted or duplicated: %v", row)
			}
			for _, path := range paths {
				count := 0
				for _, r := range append(rows, s.scanCleanGroups()...) {
					for _, sub := range subpathPaths(r) {
						if sub == s.relativize(path) {
							count++
						}
					}
				}
				if count != 1 {
					t.Fatalf("cache duplicated between AI and generic cleanup: %s (%d)", path, count)
				}
			}
			parent := filepath.Join(s.home, tc.support)
			if _, _, known := aiCleanupData(parent, s.home); known {
				t.Fatal("cache exception authorized its parent")
			}
			if tc.tool != "Ollama" {
				for _, leaf := range []string{"Cookies", "IndexedDB", "Local Storage", "Session Storage", "User"} {
					path := fixtureDir(t, s.home, tc.support+"/"+leaf, 4096)
					if _, _, known := aiCleanupData(path, s.home); known || s.cleanupReason(path, true) == "" {
						t.Fatalf("personal data shared cache exception: %s", path)
					}
				}
			} else {
				model := modelFixtureFile(t, filepath.Join(s.home, ".ollama/models/model.gguf"))
				if _, _, known := aiCleanupData(model, s.home); known || s.cleanupReason(model, true) == "" {
					t.Fatal("Ollama cache authorized model resources")
				}
			}
			s.processProbe = func() (string, error) { return "/Applications/" + tc.app + ".app/Contents/MacOS/Helper\n", nil }
			for _, path := range paths {
				if reason := s.cleanupReason(path, true); !strings.Contains(reason, "运行") {
					t.Fatalf("running owner did not protect cache: %s", reason)
				}
			}
			if tc.tool == "Claude Desktop" {
				for _, command := range []string{"/Applications/Claude.app/Contents/MacOS/Helper", "/Applications/Claude Magpie.app/Contents/MacOS/Helper", "/usr/local/bin/claude-magpie"} {
					s.processProbe = func() (string, error) { return command + "\n", nil }
					if s.cleanupReason(paths[0], true) == "" {
						t.Fatalf("shared Claude cache ignored a running owner: %s", command)
					}
				}
			}
			s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
			s.handleProbe = func(string) (bool, error) { return true, nil }
			if reason := s.cleanupReason(paths[0], true); !strings.Contains(reason, "打开") {
				t.Fatalf("open cache was authorized: %s", reason)
			}
			s.handleProbe = func(string) (bool, error) { return false, errors.New("fixture lsof failure") }
			if s.cleanupReason(paths[0], true) == "" {
				t.Fatal("unknown handle state was authorized")
			}
			s.handleProbe = func(string) (bool, error) { return false, nil }
			writeWhitelist(t, s.home, parent)
			for _, path := range paths {
				if reason := s.cleanupReason(path, true); !strings.Contains(reason, "白名单") {
					t.Fatalf("cache bypassed user whitelist: %s", reason)
				}
			}
		})
	}
}

func TestAIPhase3BDeepSeekInstallationUsesAppNameAndBundleID(t *testing.T) {
	for _, name := range []string{"DeepSeek Harness", "Renamed Harness"} {
		t.Run(name, func(t *testing.T) {
			s, apps := ownerScanner(t)
			t.Setenv("PATH", t.TempDir())
			app := filepath.Join(apps, name+".app")
			writeFile(t, filepath.Join(app, "Contents/Info.plist"), `<plist><dict><key>CFBundleIdentifier</key><string>com.deepseek.dsh</string></dict></plist>`)
			if s.ownerAbsent(deepseekOwner, nil) || s.aiToolUninstalled("DeepSeek Harness") {
				t.Fatal("DeepSeek app name or bundle ID was missed")
			}
			personal := fixtureDir(t, s.home, "Library/Application Support/@deepseek-ai/dsh-desktop/IndexedDB", 4096)
			if s.cleanupReason(personal, true) == "" {
				t.Fatal("renamed installed app lost personal-data protection")
			}
			if err := os.RemoveAll(app); err != nil {
				t.Fatal(err)
			}
			if !s.aiToolUninstalled("DeepSeek Harness") {
				t.Fatal("absent Harness was still marked installed")
			}
		})
	}
}

func TestAIPhase3BOllamaInstallationRecognizesAppAndLauncher(t *testing.T) {
	for _, relative := range []string{"Applications/Ollama.app/Contents/Info.plist", ".local/bin/ollama"} {
		t.Run(relative, func(t *testing.T) {
			s, _ := ownerScanner(t)
			t.Setenv("PATH", t.TempDir())
			if !s.aiToolUninstalled("Ollama") {
				t.Fatal("fixture has no Ollama install")
			}
			path := filepath.Join(s.home, relative)
			writeFile(t, path, "installed fixture")
			if s.aiToolUninstalled("Ollama") {
				t.Fatal("Ollama app or launcher not recognized")
			}
		})
	}
}

func TestAIPhase3BOllamaCacheRemainsSafeAfterAppRemoval(t *testing.T) {
	s, _ := ownerScanner(t)
	t.Setenv("PATH", t.TempDir())
	writeWhitelist(t, s.home)
	s.refreshWhitelist()
	cache := fixtureDir(t, s.home, "Library/Caches/com.ollama.ollama", 4096)
	model := modelFixtureFile(t, filepath.Join(s.home, ".ollama/models/model.gguf"))
	rows := rowsByID(s.scanView().scanAICaches())
	row := rows["ai_ollama_cache"]
	if !s.aiToolUninstalled("Ollama") || row == nil || row["tier"] != "safe" || row["checked"] != true || row["uninstalled"] != true || s.cleanupReason(cache, true) != "" {
		t.Fatalf("absent Ollama must leave the exact rebuildable cache safe: %v", row)
	}
	if kept := rows["ai_ollama_models"]; kept == nil || kept["tier"] != "protected" || kept["checked"] != false || s.cleanupReason(model, true) == "" {
		t.Fatalf("absent Ollama must still keep full model resources: %v", kept)
	}
}

func TestAIPhase3BSharedModelCachesAlwaysRemainInspectionOnly(t *testing.T) {
	s, _ := ownerScanner(t)
	for _, tc := range []struct{ id, tool, root string }{
		{"ai_pytorch_models", "PyTorch", ".cache/torch"},
		{"ai_whisper_models", "Whisper", ".cache/whisper"},
		{"ai_modelscope_models", "ModelScope", ".cache/modelscope"},
	} {
		root := fixtureDir(t, s.home, tc.root, 8192)
		for _, path := range []string{root, filepath.Join(root, "payload.bin"), filepath.Dir(root)} {
			if s.cleanupReason(path, true) == "" {
				t.Fatalf("model resources or their parent lost protection: %s", path)
			}
		}
		rows := rowsByID(s.scanAICaches())
		row := rows[tc.id]
		if row == nil || row["tool"] != tc.tool || row["baseTier"] != "protected" || row["tier"] != "protected" || row["checked"] != false || len(subpathPaths(row)) != 1 || math.Abs(row["sizeGb"].(float64)-plainGB(s.fastDirectorySize(root, 0).bytes)) > 1e-12 {
			t.Fatalf("shared model cache must be measured once and kept: %v", row)
		}
		for _, sub := range row["subpaths"].([]map[string]any) {
			if sub["tier"] != "protected" || sub["checked"] != false {
				t.Fatalf("shared cache path became selectable: %v", sub)
			}
		}
		for _, other := range s.scanCleanGroups() {
			for _, path := range subpathPaths(other) {
				if withinPath(root, s.expand(path)) {
					t.Fatalf("shared model storage re-entered generic cleanup: %s", path)
				}
			}
		}
	}
	for _, entry := range s.aiDataSpecs() {
		if strings.HasSuffix(entry.spec.ID, "_models") {
			if spec := s.ownerAwareSpec(entry.spec); spec.Tier != "protected" || spec.Classify != nil {
				t.Fatalf("absent owner upgraded model resources: %s", entry.spec.ID)
			}
		}
	}
}

func TestAIPhase3BSQLiteAndWALDescriptionsStayReadOnly(t *testing.T) {
	s, apps := ownerScanner(t)
	writeFile(t, filepath.Join(apps, "Codex.app/Contents/Info.plist"), "<plist/>")
	writeFile(t, filepath.Join(s.home, ".local/bin/copilot"), "launcher")
	writeFile(t, filepath.Join(s.home, ".local/bin/opencode"), "launcher")
	for _, path := range []string{".codex/thread_history_1.sqlite", ".codex/logs_2.sqlite", ".codex/logs_2.sqlite-wal", ".copilot/session-store.db", ".local/share/opencode/opencode.db", ".local/share/opencode/opencode.db-wal"} {
		path := modelFixtureFile(t, filepath.Join(s.home, path))
		if s.cleanupReason(path, true) == "" {
			t.Fatalf("installed tool database was authorized: %s", path)
		}
	}
	rows := rowsByID(s.scanAICaches())
	for _, id := range []string{"ai_codex_workspace_data", "ai_copilot_sessions", "ai_opencode_sessions"} {
		row := rows[id]
		if row == nil || row["tier"] != "protected" || row["checked"] != false {
			t.Fatalf("database row must remain inspection-only: %v", row)
		}
		for _, text := range []string{"数据库本体", "-wal", "不能按缓存直接删除", "工具退出后", "工具自带整理功能", "不自动操作数据库"} {
			if !strings.Contains(row["impact"].(string), text) {
				t.Fatalf("database read-only description omitted %q: %v", text, row)
			}
		}
	}
}

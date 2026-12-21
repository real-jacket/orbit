package scanner

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func modelBlob(char byte) string { return "sha256-" + strings.Repeat(string(char), 64) }

func writeModelManifest(t *testing.T, home string, blobs ...string) string {
	t.Helper()
	var layers []string
	for _, blob := range blobs[1:] {
		layers = append(layers, fmt.Sprintf(`{"digest":%q}`, strings.Replace(blob, "sha256-", "sha256:", 1)))
	}
	path := filepath.Join(home, ".ollama/models/manifests/registry.ollama.ai/library/fixture/latest")
	writeFile(t, path, fmt.Sprintf(`{"schemaVersion":2,"config":{"digest":%q},"layers":[%s]}`, strings.Replace(blobs[0], "sha256-", "sha256:", 1), strings.Join(layers, ",")))
	return path
}

func modelFixtureFile(t *testing.T, path string) string {
	t.Helper()
	writeFile(t, path, strings.Repeat("isolated model fixture\n", 300))
	return path
}

func checkModelBytes(t *testing.T, s *Scanner, rows map[string]map[string]any, roots []string, ids ...string) {
	t.Helper()
	var want int64
	for _, root := range roots {
		want += s.fastDirectorySize(root, 0).bytes
	}
	var got float64
	for _, id := range ids {
		row := rows[id]
		if row == nil {
			t.Fatalf("missing model row %s", id)
		}
		for _, sub := range row["subpaths"].([]map[string]any) {
			got += sub["sizeGb"].(float64)
		}
	}
	if math.Abs(got-plainGB(want)) > 1e-12 {
		t.Fatalf("remnants and model overviews double-counted: %v vs %v", got, plainGB(want))
	}
}

func TestOllamaOrphansRequireCompleteReferencesAndExactNames(t *testing.T) {
	s, _ := ownerScanner(t)
	writeWhitelist(t, s.home) // Explicit fixture policy; the default Ollama whitelist must not be bypassed.
	manifest := writeModelManifest(t, s.home, modelBlob('a'), modelBlob('b'))
	root := filepath.Join(s.home, ".ollama/models/blobs")
	for _, name := range []string{modelBlob('a'), modelBlob('b'), "README", "sha256-short", modelBlob('a') + "-partial-", modelBlob('d') + "-unknown", strings.ToUpper(modelBlob('e')), "nested/" + modelBlob('f') + "-partial"} {
		path := modelFixtureFile(t, filepath.Join(root, name))
		if s.cleanupReason(path, true) == "" {
			t.Fatalf("referenced or unrecognized model file was authorized: %s", name)
		}
	}
	want := map[string]bool{}
	for _, name := range []string{modelBlob('c'), modelBlob('b') + "-partial", modelBlob('a') + "-partial-resume"} {
		path := modelFixtureFile(t, filepath.Join(root, name))
		want[s.relativize(path)] = true
		if s.CleanupReason(path) != "" || s.cleanupReason(path, true) != "" {
			t.Fatalf("verified idle remnant should be reviewable: %s", name)
		}
	}
	if err := os.Symlink(filepath.Join(root, modelBlob('a')), filepath.Join(root, modelBlob('d')+"-partial")); err != nil {
		t.Fatal(err)
	}
	fixtureDir(t, s.home, ".ollama/models/blobs/"+modelBlob('e')+"-partial", 4096)
	refs, err := readOllamaReferences(s.home, time.Now().Add(aiModelReadBudget))
	if err != nil || len(refs) != 2 || !refs[modelBlob('a')] || !refs[modelBlob('b')] {
		t.Fatalf("config and layer references were not normalized: %v %v", refs, err)
	}
	rows := rowsByID(s.scanView().scanAICaches())
	row := rows["ai_ollama_orphans"]
	if row == nil || row["tier"] != "review" || row["checked"] != false || row["tool"] != "Ollama" || row["band"] != "孤立模型碎片" {
		t.Fatalf("orphan row must require review: %v", row)
	}
	if len(subpathPaths(row)) != len(want) {
		t.Fatalf("unexpected orphan candidates: %v", subpathPaths(row))
	}
	for _, sub := range row["subpaths"].([]map[string]any) {
		if !want[sub["path"].(string)] || sub["tier"] != "review" || sub["checked"] != false || sub["isDir"] != false {
			t.Fatalf("only ordinary exact files may be reviewed: %v", sub)
		}
	}
	if kept := rows["ai_ollama_models"]; kept == nil || kept["tier"] != "protected" || kept["checked"] != false {
		t.Fatalf("full models remain protected: %v", kept)
	}
	for _, path := range []string{filepath.Dir(root), root, manifest} {
		if s.cleanupReason(path, true) == "" {
			t.Fatalf("model root or manifest escaped protection: %s", path)
		}
	}
	checkModelBytes(t, s, rows, []string{filepath.Dir(root)}, "ai_ollama_orphans", "ai_ollama_models")
}

func TestOllamaManifestFailuresNeverOfferAnyBlob(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*testing.T, string, string)
	}{
		{"missing", func(t *testing.T, home, _ string) {
			if err := os.RemoveAll(filepath.Join(home, ".ollama/models/manifests")); err != nil {
				t.Fatal(err)
			}
		}},
		{"empty directory", func(t *testing.T, _, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}},
		{"bad JSON", func(t *testing.T, _, path string) { writeFile(t, path, "{broken") }},
		{"empty digests", func(t *testing.T, _, path string) { writeFile(t, path, ` {"config":{},"layers":[]} `) }},
		{"unknown digest", func(t *testing.T, _, path string) { writeFile(t, path, ` {"config":{"digest":"sha512:abcd"}} `) }},
		{"invalid layer", func(t *testing.T, _, path string) {
			writeFile(t, path, fmt.Sprintf(`{"config":{"digest":%q},"layers":[{}]}`, "sha256:"+strings.Repeat("a", 64)))
		}},
		{"unreadable file", func(t *testing.T, _, path string) {
			if err := os.Chmod(path, 0); err != nil {
				t.Fatal(err)
			}
		}},
		{"unreadable directory", func(t *testing.T, _, path string) {
			dir := filepath.Dir(path)
			if err := os.Chmod(dir, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		}},
		{"symlink file", func(t *testing.T, home, path string) {
			if err := os.Symlink(path, filepath.Join(home, ".ollama/models/manifests/alias")); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink directory", func(t *testing.T, home, path string) {
			if err := os.Symlink(filepath.Dir(path), filepath.Join(home, ".ollama/models/manifests/alias")); err != nil {
				t.Fatal(err)
			}
		}},
		{"symlink root", func(t *testing.T, home, _ string) {
			root := filepath.Join(home, ".ollama/models/manifests")
			if err := os.Rename(root, root+"-actual"); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(root+"-actual", root); err != nil {
				t.Fatal(err)
			}
		}},
		{"non-directory root", func(t *testing.T, home, _ string) {
			root := filepath.Join(home, ".ollama/models/manifests")
			if err := os.RemoveAll(root); err != nil {
				t.Fatal(err)
			}
			writeFile(t, root, "not a directory")
		}},
		{"special file", func(t *testing.T, home, _ string) {
			if err := syscall.Mkfifo(filepath.Join(home, ".ollama/models/manifests/pipe"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"oversized", func(t *testing.T, _, path string) { writeFile(t, path, strings.Repeat(" ", aiManifestBytes+1)) }},
		{"too many files", func(t *testing.T, home, path string) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for index := range aiManifestLimit {
				writeFile(t, filepath.Join(home, ".ollama/models/manifests", fmt.Sprintf("manifest-%04d", index)), string(data))
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := ownerScanner(t)
			writeWhitelist(t, s.home)
			manifest := writeModelManifest(t, s.home, modelBlob('a'))
			root := filepath.Join(s.home, ".ollama/models/blobs")
			paths := []string{modelFixtureFile(t, filepath.Join(root, modelBlob('b'))), modelFixtureFile(t, filepath.Join(root, modelBlob('c')+"-partial"))}
			tc.mutate(t, s.home, manifest)
			if refs, err := readOllamaReferences(s.home, time.Now().Add(aiModelReadBudget)); err == nil || refs != nil {
				t.Fatalf("incomplete manifest check returned usable references: %v %v", refs, err)
			}
			if row := rowsByID(s.scanView().scanAICaches())["ai_ollama_orphans"]; row != nil {
				t.Fatalf("manifest failure offered blobs: %v", row)
			}
			for _, path := range paths {
				if s.cleanupReason(path, true) == "" {
					t.Fatalf("live boundary authorized a blob without verified manifests: %s", path)
				}
			}
			if len(scanReadWarnings(s.home)) == 0 {
				t.Fatal("manifest uncertainty was hidden from the scan")
			}
		})
	}
}

func TestOllamaManifestBoundsAndDeadline(t *testing.T) {
	s, _ := ownerScanner(t)
	path := writeModelManifest(t, s.home, modelBlob('a'))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(data)+strings.Repeat(" ", aiManifestBytes-len(data)))
	if _, err := readOllamaReferences(s.home, time.Now().Add(aiModelReadBudget)); err != nil {
		t.Fatalf("exactly 4 MiB should remain readable: %v", err)
	}
	writeFile(t, path, string(data))
	for index := range aiManifestLimit - 1 {
		writeFile(t, filepath.Join(s.home, ".ollama/models/manifests", fmt.Sprintf("manifest-%04d", index)), string(data))
	}
	if _, err := readOllamaReferences(s.home, time.Now().Add(aiModelReadBudget)); err != nil {
		t.Fatalf("exactly 2000 manifests should remain verifiable: %v", err)
	}
	if refs, err := readOllamaReferences(s.home, time.Now().Add(-time.Second)); !errors.Is(err, context.DeadlineExceeded) || refs != nil {
		t.Fatalf("expired enumeration must fail closed: %v %v", refs, err)
	}
}

func TestOllamaLiveChecksBypassManifestAndProcessSnapshots(t *testing.T) {
	s, _ := ownerScanner(t)
	writeWhitelist(t, s.home)
	manifest := writeModelManifest(t, s.home, modelBlob('a'))
	path := modelFixtureFile(t, filepath.Join(s.home, ".ollama/models/blobs", modelBlob('b')))
	view := s.scanView()
	view.processTTL = time.Hour
	if view.CleanupReason(path) != "" {
		t.Fatal("initial orphan was not reviewable")
	}
	writeModelManifest(t, s.home, modelBlob('a'), modelBlob('b'))
	if view.CleanupReason(path) != "" {
		t.Fatal("display scan unexpectedly replaced its reference snapshot")
	}
	if reason := view.cleanupReason(path, true); !strings.Contains(reason, "仍引用") {
		t.Fatalf("newly referenced blob must survive the move boundary: %s", reason)
	}
	writeModelManifest(t, s.home, modelBlob('a'))
	view.processProbe = func() (string, error) { return "/Applications/Ollama.app/Contents/MacOS/Helper\n", nil }
	if view.CleanupReason(path) != "" {
		t.Fatal("display process snapshot should be unchanged")
	}
	if reason := view.cleanupReason(path, true); !strings.Contains(reason, "运行") {
		t.Fatalf("live process check reused a display snapshot: %s", reason)
	}
	view.processProbe = s.processProbe
	writeFile(t, manifest, "{broken")
	if reason := view.cleanupReason(path, true); !strings.Contains(reason, "无法完整核验") {
		t.Fatalf("live manifest corruption must fail closed: %s", reason)
	}
}

func TestHuggingFaceIncompleteFilesHaveExactRepositoryScopes(t *testing.T) {
	s, _ := ownerScanner(t)
	root := filepath.Join(s.home, ".cache/huggingface")
	want := map[string]bool{}
	for _, prefix := range []string{"models", "datasets", "spaces"} {
		path := modelFixtureFile(t, filepath.Join(root, "hub", prefix+"--org--fixture", "blobs/download.incomplete"))
		want[s.relativize(path)] = true
		if s.cleanupReason(path, true) != "" {
			t.Fatalf("standard incomplete file rejected: %s", path)
		}
	}
	for _, relative := range []string{"hub/models--org--fixture/blobs/complete", "hub/models--org--fixture/snapshots/revision/model.incomplete", "hub/models--org--fixture/file.incomplete", "hub/models--org--fixture/blobs/nested/model.incomplete", "hub/models--/blobs/model.incomplete", "hub/other--repo/blobs/model.incomplete", "custom/models--org--fixture/blobs/model.incomplete", "hub/models--org--fixture/blobs/.incomplete", "hub/models--org--fixture/blobs/model.incomplete.bak"} {
		path := modelFixtureFile(t, filepath.Join(root, relative))
		if _, _, known := aiModelFile(path, s.home); known || s.cleanupReason(path, true) == "" {
			t.Fatalf("nonstandard or complete HF file escaped protection: %s", relative)
		}
	}
	rows := rowsByID(s.scanView().scanAICaches())
	row := rows["ai_huggingface_incomplete"]
	if row == nil || row["tier"] != "review" || row["checked"] != false || len(subpathPaths(row)) != 3 {
		t.Fatalf("only exact incomplete files should be offered: %v", row)
	}
	for _, sub := range row["subpaths"].([]map[string]any) {
		if !want[sub["path"].(string)] || sub["tier"] != "review" || sub["checked"] != false {
			t.Fatalf("unexpected HF candidate: %v", sub)
		}
	}
	if rows["ai_huggingface_models"]["tier"] != "protected" {
		t.Fatal("HF full models lost protection")
	}
	checkModelBytes(t, s, rows, []string{root}, "ai_huggingface_incomplete", "ai_huggingface_models")
}

func TestLMStudioIncompleteFilesKeepFullModelsAndDepthBoundary(t *testing.T) {
	s, _ := ownerScanner(t)
	var roots []string
	want := map[string]bool{}
	for _, relative := range []string{".lmstudio/models", ".cache/lm-studio/models"} {
		root := filepath.Join(s.home, relative)
		roots = append(roots, root)
		for _, suffix := range []string{".incomplete", ".part", ".partial", ".downloading"} {
			path := modelFixtureFile(t, filepath.Join(root, "publisher/repo/nested/model.gguf"+suffix))
			want[s.relativize(path)] = true
			if s.cleanupReason(path, true) != "" {
				t.Fatalf("exact LM Studio partial rejected: %s", path)
			}
		}
		for _, name := range []string{"publisher/repo/model.gguf", "publisher/repo/model.safetensors", "publisher/repo/model.part.bak", "publisher/repo/nested/too-deep/model.part", ".part"} {
			path := modelFixtureFile(t, filepath.Join(root, name))
			if _, _, known := aiModelFile(path, s.home); known || s.cleanupReason(path, true) == "" {
				t.Fatalf("complete or out-of-scope LM file escaped protection without an installed owner: %s", path)
			}
		}
		if s.cleanupReason(root, true) == "" || s.cleanupReason(filepath.Dir(root), true) == "" {
			t.Fatal("LM model roots must remain protected even after app removal")
		}
	}
	outside := filepath.Join(s.home, ".lmstudio/downloads/model.part")
	if _, _, known := aiModelFile(outside, s.home); known {
		t.Fatal("download extension alone cannot recognize a model remnant")
	}
	rows := rowsByID(s.scanView().scanAICaches())
	row := rows["ai_lmstudio_incomplete"]
	if row == nil || row["tier"] != "review" || row["checked"] != false || len(subpathPaths(row)) != len(want) {
		t.Fatalf("LM partials must be unchecked review candidates: %v", row)
	}
	for _, sub := range row["subpaths"].([]map[string]any) {
		if !want[sub["path"].(string)] || sub["tier"] != "review" || sub["checked"] != false {
			t.Fatalf("unexpected LM candidate: %v", sub)
		}
	}
	if kept := rows["ai_lmstudio_models"]; kept == nil || kept["tier"] != "protected" || kept["baseTier"] != "protected" {
		t.Fatalf("absent LM Studio must not upgrade full models to review: %v", kept)
	}
	checkModelBytes(t, s, rows, roots, "ai_lmstudio_incomplete", "ai_lmstudio_models")
}

func TestAIModelRemnantsHonorLiveProcessesHandlesAndWhitelist(t *testing.T) {
	for _, tc := range []struct{ id, relative, command string }{
		{"ai_ollama_orphans", ".ollama/models/blobs/" + modelBlob('b'), "/opt/homebrew/bin/ollama"},
		{"ai_huggingface_incomplete", ".cache/huggingface/hub/models--org--fixture/blobs/model.incomplete", ""},
		{"ai_lmstudio_incomplete", ".lmstudio/models/publisher/repo/model.part", "/Applications/LM Studio.app/Contents/MacOS/Helper"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s, _ := ownerScanner(t)
			writeWhitelist(t, s.home)
			if tc.id == "ai_ollama_orphans" {
				writeModelManifest(t, s.home, modelBlob('a'))
			}
			path := modelFixtureFile(t, filepath.Join(s.home, tc.relative))
			view := s.scanView()
			if view.CleanupReason(path) != "" {
				t.Fatal("initial idle remnant must be reviewable")
			}
			if tc.command != "" {
				view.processProbe = func() (string, error) { return tc.command + "\n", nil }
				if reason := view.cleanupReason(path, true); !strings.Contains(reason, "运行") {
					t.Fatalf("running owner escaped live check: %s", reason)
				}
			}
			for _, probe := range []func() (string, error){func() (string, error) { return "", nil }, func() (string, error) { return "", errors.New("fixture ps failure") }} {
				view.processProbe = probe
				if view.cleanupReason(path, true) == "" {
					t.Fatal("unknown process status cannot authorize a remnant")
				}
			}
			view.processProbe = s.processProbe
			view.handleProbe = func(string) (bool, error) { return true, nil }
			if reason := view.cleanupReason(path, true); !strings.Contains(reason, "打开") {
				t.Fatalf("open file escaped live lsof guard: %s", reason)
			}
			view.handleProbe = func(string) (bool, error) { return false, errors.New("fixture lsof failure") }
			if reason := view.cleanupReason(path, true); !strings.Contains(reason, "无法确认") {
				t.Fatalf("unknown handles did not fail closed: %s", reason)
			}
			view.handleProbe = s.handleProbe
			writeWhitelist(t, s.home, filepath.Dir(path))
			if reason := view.cleanupReason(path, true); !strings.Contains(reason, "白名单") {
				t.Fatalf("live check did not refresh changed whitelist: %s", reason)
			}
			if row := rowsByID(s.scanView().scanAICaches())[tc.id]; row != nil {
				t.Fatalf("whitelisted file re-entered candidate catalog: %v", row)
			}
			writeWhitelist(t, s.home)
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if view.cleanupReason(path, true) == "" {
				t.Fatal("missing file cannot pass the final ordinary-file check")
			}
		})
	}
}

func TestAIModelRemnantsRejectLinksAndDirectories(t *testing.T) {
	for _, relative := range []string{".ollama/models/blobs/" + modelBlob('b') + "-partial", ".cache/huggingface/hub/models--org--fixture/blobs/model.incomplete", ".lmstudio/models/publisher/repo/model.part"} {
		t.Run(relative, func(t *testing.T) {
			s, _ := ownerScanner(t)
			writeWhitelist(t, s.home)
			writeModelManifest(t, s.home, modelBlob('a'))
			path := modelFixtureFile(t, filepath.Join(s.home, relative))
			entry, _, known := aiModelFile(path, s.home)
			if !known {
				t.Fatal("fixture not in a model remnant scope")
			}
			if err := os.Link(path, filepath.Join(s.home, "shared-model")); err != nil {
				t.Fatal(err)
			}
			if reason := s.cleanupReason(path, true); !strings.Contains(reason, "硬链接") {
				t.Fatalf("shared model inode escaped guard: %s", reason)
			}
			if row := rowsByID(s.scanView().scanAICaches())[entry.spec.ID]; row != nil {
				t.Fatal("hard-linked remnants cannot claim model bytes twice")
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(s.home, "shared-model"), path); err != nil {
				t.Fatal(err)
			}
			if s.cleanupReason(path, true) == "" {
				t.Fatal("symlink file was authorized")
			}
			if row := rowsByID(s.scanView().scanAICaches())[entry.spec.ID]; row != nil {
				t.Fatal("symlink file entered candidates")
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
			if s.cleanupReason(path, true) == "" {
				t.Fatal("extension-matching directory was authorized")
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			modelFixtureFile(t, path)
			parent := filepath.Dir(path)
			actual := filepath.Join(s.home, "actual-model-directory")
			if err := os.Rename(parent, actual); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(actual, parent); err != nil {
				t.Fatal(err)
			}
			if s.cleanupReason(path, true) == "" {
				t.Fatal("symlink parent was authorized")
			}
			if row := rowsByID(s.scanView().scanAICaches())[entry.spec.ID]; row != nil {
				t.Fatal("symlink directory was traversed for remnants")
			}
		})
	}
}

func TestAIModelCandidateCapsAndWarningsSurviveOverviewReads(t *testing.T) {
	for _, tc := range []struct {
		id    string
		roots []string
	}{
		{"ai_ollama_orphans", []string{".ollama/models/blobs"}},
		{"ai_huggingface_incomplete", []string{".cache/huggingface/hub/models--org--fixture/blobs"}},
		{"ai_lmstudio_incomplete", []string{".lmstudio/models/publisher/repo", ".cache/lm-studio/models/publisher/repo"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			s, _ := ownerScanner(t)
			writeWhitelist(t, s.home)
			if tc.id == "ai_ollama_orphans" {
				writeModelManifest(t, s.home, modelBlob('a'))
			}
			for index := range aiModelFileLimit + 1 {
				name := fmt.Sprintf("download-%03d.incomplete", index)
				if tc.id == "ai_ollama_orphans" {
					name = fmt.Sprintf("sha256-%064x-partial", index)
				}
				modelFixtureFile(t, filepath.Join(s.home, tc.roots[index%len(tc.roots)], name))
			}
			rows := rowsByID(s.scanView().scanAICaches())
			row := rows[tc.id]
			if row == nil || len(subpathPaths(row)) != aiModelFileLimit || row["partial"] != true || row["checked"] != false {
				t.Fatalf("model candidate cap was not respected: %v", row)
			}
			warned := false
			for _, warning := range scanReadWarnings(s.home) {
				warned = warned || strings.Contains(warning["reason"].(string), "200")
			}
			if !warned {
				t.Fatal("model candidate limit warning disappeared during overview measurement")
			}
		})
	}
}

func TestOllamaDefaultWhitelistAndConcurrentScanReferences(t *testing.T) {
	s, _ := ownerScanner(t)
	writeModelManifest(t, s.home, modelBlob('a'))
	path := modelFixtureFile(t, filepath.Join(s.home, ".ollama/models/blobs", modelBlob('b')))
	if reason := s.cleanupReason(path, true); !strings.Contains(reason, "白名单") {
		t.Fatalf("default Mole whitelist was bypassed: %s", reason)
	}
	if row := rowsByID(s.scanView().scanAICaches())["ai_ollama_orphans"]; row != nil {
		t.Fatal("default whitelist must suppress orphan candidates")
	}
	if _, err := os.Stat(WhitelistPath(s.home)); !os.IsNotExist(err) {
		t.Fatal("scan wrote a whitelist to authorize candidates")
	}
	writeWhitelist(t, s.home)
	s.refreshWhitelist()
	view := s.scanView()
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			if reason := view.CleanupReason(path); reason != "" {
				t.Errorf("concurrent display check: %s", reason)
			}
		})
	}
	wg.Wait()
}

func TestAIModelRemnantsMoveAndRestoreOnlyVerifiedFiles(t *testing.T) {
	for _, relative := range []string{".ollama/models/blobs/" + modelBlob('b'), ".cache/huggingface/hub/models--org--fixture/blobs/model.incomplete", ".lmstudio/models/publisher/repo/model.part"} {
		t.Run(relative, func(t *testing.T) {
			s, _ := ownerScanner(t)
			writeWhitelist(t, s.home)
			writeModelManifest(t, s.home, modelBlob('a'))
			path := modelFixtureFile(t, filepath.Join(s.home, relative))
			complete := modelFixtureFile(t, filepath.Join(filepath.Dir(path), "complete.gguf"))
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			outcome := s.TrashPaths([]string{path, filepath.Dir(path), complete})
			if len(outcome.Moved) != 1 || outcome.Moved[0].Original != path || len(outcome.Skipped) != 2 || len(outcome.Failed) != 0 || outcome.RestoreError != "" {
				t.Fatalf("only the verified remnant may move: %+v", outcome)
			}
			if _, err := os.Stat(complete); err != nil {
				t.Fatalf("full model was changed: %v", err)
			}
			restore := s.RestoreTrash([]string{path})
			if len(restore.Restored) != 1 || len(restore.Failed) != 0 {
				t.Fatalf("remnant could not be restored: %+v", restore)
			}
			after, err := os.ReadFile(path)
			if err != nil || string(after) != string(before) {
				t.Fatalf("restored bytes changed: %v", err)
			}
			if strings.HasPrefix(relative, ".ollama/") {
				writeModelManifest(t, s.home, modelBlob('a'), modelBlob('b'))
				if blocked := s.TrashPaths([]string{path}); len(blocked.Moved) != 0 || len(blocked.Skipped) != 1 || !strings.Contains(blocked.Skipped[0].Reason, "仍引用") {
					t.Fatalf("move boundary reused old manifest references: %+v", blocked)
				}
			}
		})
	}
}

func TestAIModelWalkHonorsSharedSlotsAndDeadline(t *testing.T) {
	root := t.TempDir()
	walkSlots <- struct{}{}
	walkSlots <- struct{}{}
	defer func() { <-walkSlots; <-walkSlots }()
	err := walkAIModelFiles(root, 4, time.Now().Add(20*time.Millisecond), func(string, os.FileInfo) error {
		t.Error("walk bypassed the shared directory budget")
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("queued walk must stop at its deadline: %v", err)
	}
}

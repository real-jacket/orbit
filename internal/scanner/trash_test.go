package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// newTestScanner builds a scanner rooted at a temporary home, and points the
// trash and state directories at it too, so a test can never touch the real
// Trash or the real application-support folder.
func newTestScanner(t *testing.T) *Scanner {
	t.Helper()
	home := t.TempDir()
	t.Setenv("MOLE_STUDIO_STATE_DIR", filepath.Join(home, "state"))
	t.Setenv("MOLE_STUDIO_TRASH_DIR", filepath.Join(home, ".Trash"))
	whitelistMu.Lock()
	cachedWhitelist = map[string]Whitelist{}
	whitelistMu.Unlock()
	t.Cleanup(func() {
		whitelistMu.Lock()
		cachedWhitelist = map[string]Whitelist{}
		whitelistMu.Unlock()
	})
	return &Scanner{home: home, processProbe: func() (string, error) { return "/sbin/launchd\n", nil }, handleProbe: func(string) (bool, error) { return false, nil }}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestTrashPathsMovesIntoTrashAndRecordsManifest(t *testing.T) {
	s := newTestScanner(t)
	// A path with a space is the case the old code silently truncated.
	original := filepath.Join(s.home, "Library", "Caches", "Some App", "cache.bin")
	writeFile(t, original, "cached bytes")

	outcome := s.TrashPaths([]string{original})
	if len(outcome.Moved) != 1 {
		t.Fatalf("moved = %d, want 1 (skipped %v, failed %v)", len(outcome.Moved), outcome.Skipped, outcome.Failed)
	}
	if _, err := os.Stat(original); !os.IsNotExist(err) {
		t.Fatalf("original still exists: %v", err)
	}
	trashed := outcome.Moved[0].Trashed
	if !strings.HasSuffix(trashed, filepath.Join(".Trash", "cache.bin")) {
		t.Errorf("trashed at %s, want the item in the Trash", trashed)
	}
	if _, err := os.Stat(trashed); err != nil {
		t.Fatalf("trashed item missing: %v", err)
	}
	if manifest, err := readTrashManifest(); err != nil || len(manifest.Entries) != 1 || manifest.Entries[0].Original != original {
		t.Fatalf("manifest = %+v, want the receipt for %s", manifest, original)
	}

	restore := s.RestoreTrash([]string{original})
	if len(restore.Restored) != 1 {
		t.Fatalf("restored = %v, failed %v", restore.Restored, restore.Failed)
	}
	if content, err := os.ReadFile(original); err != nil || string(content) != "cached bytes" {
		t.Fatalf("restored content = %q, err %v", content, err)
	}
	if manifest, err := readTrashManifest(); err != nil || len(manifest.Entries) != 0 {
		t.Errorf("manifest still holds %+v after restoring", manifest.Entries)
	}
}

func TestCleanupStopsWhenWhitelistCannotBeRead(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Library/Caches/Example/payload.bin")
	writeFile(t, original, "keep this")
	s.refreshWhitelist()
	if err := os.MkdirAll(WhitelistPath(s.home), 0o755); err != nil {
		t.Fatal(err)
	}
	outcome := s.TrashPaths([]string{original})
	if len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 || !strings.Contains(outcome.Skipped[0].Reason, "白名单") || !exists(original) {
		t.Fatalf("an unreadable whitelist must not revert to less restrictive defaults: %+v", outcome)
	}
}

func TestCleanupProtectsCoreAIDataAndSymlinkAliases(t *testing.T) {
	s := newTestScanner(t)
	installOwners(t, s.home)
	for _, relative := range []string{".ssh/key", ".codex/worktrees/a/project/source", ".claude/projects/session", ".cursor/extensions/installed/payload", ".cache/huggingface/hub/model"} {
		original := filepath.Join(s.home, relative)
		writeFile(t, original, "user data")
		if outcome := s.TrashPaths([]string{original}); len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 || !exists(original) {
			t.Fatalf("protected data %s was accepted: %+v", relative, outcome)
		}
	}
	alias := filepath.Join(s.home, "alias")
	if err := os.Symlink(filepath.Join(s.home, ".ssh"), alias); err != nil {
		t.Fatal(err)
	}
	if outcome := s.TrashPaths([]string{filepath.Join(alias, "key")}); len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 {
		t.Fatalf("an alias cannot bypass data protection: %+v", outcome)
	}
}

func TestCleanupRechecksAnActiveCacheAfterInspection(t *testing.T) {
	s := newTestScanner(t)
	path := filepath.Join(s.home, "Library/Caches/Google")
	writeFile(t, filepath.Join(path, "cache.bin"), "cache")
	s.processProbe = func() (string, error) { return "launchd\n", nil }
	if reason := s.CleanupReason(path); reason != "" {
		t.Fatalf("idle cache unexpectedly refused: %s", reason)
	}
	s.processProbe = func() (string, error) { return "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome\n", nil }
	row := rowsByID(s.scanCleanGroups())["browser_caches"]
	if row == nil || row["tier"] != "protected" || row["checked"] != false {
		t.Fatalf("an active browser cache must stay visible but unselectable: %v", row)
	}
	outcome := s.TrashPaths([]string{path})
	if len(outcome.Moved) != 0 || len(outcome.Skipped) != 1 || !strings.Contains(outcome.Skipped[0].Reason, "正在运行") {
		t.Fatalf("a process that started after inspection must block execution: %+v", outcome)
	}
}

func TestCleanupProtectsAIChatCachesAndPackageDownloadsWhileInUse(t *testing.T) {
	s := newTestScanner(t)
	chatGPT := filepath.Join(s.home, "Library/Caches/com.openai.chat")
	goCache := filepath.Join(s.home, "go/pkg/mod/cache/download")
	writeFile(t, filepath.Join(chatGPT, "cache.bin"), "cache")
	writeFile(t, filepath.Join(goCache, "module.zip"), "cache")
	s.processProbe = func() (string, error) { return "ChatGPT\ngo\n", nil }
	if reason := s.CleanupReason(chatGPT); !strings.Contains(reason, "ChatGPT") {
		t.Fatalf("active ChatGPT cache was offered: %q", reason)
	}
	if reason := s.CleanupReason(goCache); !strings.Contains(reason, "go") {
		t.Fatalf("active Go download cache was offered: %q", reason)
	}
}

func TestConcurrentTrashReceiptsAreNotLost(t *testing.T) {
	s := newTestScanner(t)
	const count = 20
	start := make(chan struct{})
	errors := make(chan error, count)
	var workers sync.WaitGroup
	for i := 0; i < count; i++ {
		workers.Add(1)
		go func(i int) {
			defer workers.Done()
			<-start
			path := filepath.Join(s.home, itoa64(int64(i)))
			errors <- recordTrash([]TrashEntry{{Original: path, Trashed: path + ".trash"}})
		}(i)
	}
	close(start)
	workers.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	if manifest, err := readTrashManifest(); err != nil || len(manifest.Entries) != count {
		t.Fatalf("manifest = %+v, error %v, want %d receipts", manifest, err, count)
	}
}

func TestTrashPathsRefusesWhitelistedPaths(t *testing.T) {
	s := newTestScanner(t)
	writeFile(t, WhitelistPath(s.home), "~/Library/Caches/JetBrains*\n")
	protected := filepath.Join(s.home, "Library", "Caches", "JetBrainsGoLand", "caches")
	writeFile(t, filepath.Join(protected, "index.dat"), "keep me")

	outcome := s.TrashPaths([]string{protected})
	if len(outcome.Moved) != 0 {
		t.Fatalf("moved = %+v, want nothing: the path is whitelisted", outcome.Moved)
	}
	if len(outcome.Skipped) != 1 || outcome.Skipped[0].Reason != "白名单保护" {
		t.Fatalf("skipped = %+v, want one 白名单保护 entry", outcome.Skipped)
	}
	if _, err := os.Stat(filepath.Join(protected, "index.dat")); err != nil {
		t.Errorf("protected file was removed: %v", err)
	}
}

func TestTrashPathsRefusesAParentOfAProtectedPath(t *testing.T) {
	s := newTestScanner(t)
	writeFile(t, WhitelistPath(s.home), "~/Library/Caches/JetBrains*\n")
	parent := filepath.Join(s.home, "Library", "Caches")
	writeFile(t, filepath.Join(parent, "JetBrainsGoLand", "caches", "index.dat"), "keep me")

	outcome := s.TrashPaths([]string{parent})
	if len(outcome.Moved) != 0 {
		t.Fatalf("moved = %+v, want the parent refused", outcome.Moved)
	}
	if _, err := os.Stat(filepath.Join(parent, "JetBrainsGoLand", "caches", "index.dat")); err != nil {
		t.Errorf("protected child was removed with its parent: %v", err)
	}
}

func TestTrashPathsReportsMissingPaths(t *testing.T) {
	s := newTestScanner(t)
	missing := filepath.Join(s.home, "does-not-exist")
	outcome := s.TrashPaths([]string{missing, ""})
	if len(outcome.Failed) != 1 || outcome.Failed[0].Error != "路径不存在" {
		t.Fatalf("failed = %+v, want one 路径不存在 entry", outcome.Failed)
	}
	if len(outcome.Moved) != 0 {
		t.Errorf("moved = %+v, want nothing", outcome.Moved)
	}
}

func TestTrashPathsRefusesTheTrashAndTheHomeDirectory(t *testing.T) {
	s := newTestScanner(t)
	outcome := s.TrashPaths([]string{s.home, filepath.Join(s.home, ".Trash")})
	if len(outcome.Moved) != 0 {
		t.Fatalf("moved = %+v, want both refused", outcome.Moved)
	}
	if len(outcome.Skipped) != 2 {
		t.Errorf("skipped = %+v, want two entries", outcome.Skipped)
	}
}

func TestTrashPathsNeverOverwritesWhatIsAlreadyTrashed(t *testing.T) {
	s := newTestScanner(t)
	first := filepath.Join(s.home, "one", "note.txt")
	second := filepath.Join(s.home, "two", "note.txt")
	writeFile(t, first, "first")
	writeFile(t, second, "second")

	if outcome := s.TrashPaths([]string{first}); len(outcome.Moved) != 1 {
		t.Fatalf("first move failed: %+v", outcome)
	}
	outcome := s.TrashPaths([]string{second})
	if len(outcome.Moved) != 1 {
		t.Fatalf("second move failed: %+v", outcome)
	}
	if outcome.Moved[0].Trashed == filepath.Join(s.home, ".Trash", "note.txt") {
		t.Fatalf("second item reused the first name: %s", outcome.Moved[0].Trashed)
	}
	if content, err := os.ReadFile(filepath.Join(s.home, ".Trash", "note.txt")); err != nil || string(content) != "first" {
		t.Errorf("first trashed item was overwritten: %q %v", content, err)
	}
}

func TestRestoreTrashKeepsBothFilesWhenTheOriginalPathIsOccupied(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Library", "Caches", "app", "data.bin")
	writeFile(t, original, "old")
	trashed := s.TrashPaths([]string{original})
	if len(trashed.Moved) != 1 {
		t.Fatalf("trash failed: %+v", trashed)
	}
	// Something new took the old path while the item sat in the Trash.
	writeFile(t, original, "new")

	outcome := s.RestoreTrash([]string{original})
	if len(outcome.Restored) != 0 || len(outcome.Failed) != 1 || !strings.Contains(outcome.Failed[0].Error, "目标已存在") {
		t.Fatalf("occupied destination must fail without claiming original-path restoration: %+v", outcome)
	}
	if content, err := os.ReadFile(original); err != nil || string(content) != "new" {
		t.Fatalf("restore overwrote the occupant: %q %v", content, err)
	}
	if content, err := os.ReadFile(trashed.Moved[0].Trashed); err != nil || string(content) != "old" {
		t.Fatalf("original Trash item changed: %q, err %v", content, err)
	}
	if exists(filepath.Join(filepath.Dir(original), "data 2.bin")) {
		t.Fatal("restore created an unreported renamed copy")
	}
	if manifest, err := readTrashManifest(); err != nil || len(manifest.Entries) != 1 {
		t.Fatalf("failed restoration discarded its retry receipt: %+v, %v", manifest, err)
	}
}

func TestRestoreTrashWithoutAReceiptDoesNotGuessTheTrashName(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Documents", "report.pdf")
	writeFile(t, filepath.Join(s.home, ".Trash", "report.pdf"), "pdf")

	outcome := s.RestoreTrash([]string{original})
	if len(outcome.Restored) != 0 || len(outcome.Failed) != 1 || !strings.Contains(outcome.Failed[0].Error, "清单") {
		t.Fatalf("restore must refuse a same-name guess: %+v", outcome)
	}
	if exists(original) || !exists(filepath.Join(s.home, ".Trash", "report.pdf")) {
		t.Fatal("a missing receipt moved an unrelated Trash item")
	}
}

func TestRestoreRefusesInvalidManifestSourcesAndPreservesCorruptReceipts(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Documents/report.txt")
	unrelated := filepath.Join(s.home, "unrelated.txt")
	writeFile(t, unrelated, "keep")
	if err := recordTrash([]TrashEntry{{Original: original, Trashed: unrelated}}); err != nil {
		t.Fatal(err)
	}
	result := s.RestoreTrash([]string{original})
	if len(result.Restored) != 0 || len(result.Failed) != 1 || !exists(unrelated) || exists(original) {
		t.Fatalf("restore accepted a source outside Trash: %+v", result)
	}
	for _, data := range []string{`{broken`, `{"version":999,"entries":[]}`} {
		writeFile(t, trashManifestPath(), data)
		if recordTrash([]TrashEntry{{Original: original, Trashed: unrelated}}) == nil {
			t.Fatal("unreadable receipts were silently replaced")
		}
		if result := s.RestoreTrash([]string{original}); len(result.Restored) != 0 || len(result.Failed) != 1 {
			t.Fatalf("unreadable manifest did not fail closed: %+v", result)
		}
		if after, _ := os.ReadFile(trashManifestPath()); string(after) != data {
			t.Fatal("the failed operation changed corrupt evidence")
		}
	}
}

func TestTrashReceiptReportsWhenRestoreRecordingFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write the read-only state fixture")
	}
	s := newTestScanner(t)
	if err := os.MkdirAll(StateDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(StateDir(), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(StateDir(), 0o755) })
	path := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, path, "cache")
	result := s.TrashPaths([]string{path})
	if len(result.Moved) != 1 || result.RestoreError == "" || len(result.Failed) != 1 {
		t.Fatalf("an unrecorded move must not promise restorability: %+v", result)
	}
}

func TestCorruptTrashManifestStopsNewMovesBeforeMutation(t *testing.T) {
	s := newTestScanner(t)
	writeFile(t, trashManifestPath(), "{broken")
	path := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, path, "keep")
	result := s.TrashPaths([]string{path})
	if len(result.Moved) != 0 || len(result.Failed) != 1 || !exists(path) {
		t.Fatalf("corrupt restore evidence allowed another mutation: %+v", result)
	}
}

func TestNativeFileOperationGateRejectsConcurrentRequests(t *testing.T) {
	s := newTestScanner(t)
	path := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, path, "keep")
	trashOperationMu.Lock()
	t.Cleanup(trashOperationMu.Unlock)
	if result := s.TrashPaths([]string{path}); len(result.Moved) != 0 || len(result.Skipped) != 1 || !exists(path) {
		t.Fatalf("an overlapping file move was accepted: %+v", result)
	}
	if result := s.RestoreTrash([]string{path}); len(result.Restored) != 0 || len(result.Failed) != 1 {
		t.Fatalf("restore overlapped a pending move: %+v", result)
	}
}

func TestCleanupKeepsItsOwnRestoreStateAndExecutable(t *testing.T) {
	s := newTestScanner(t)
	writeFile(t, filepath.Join(StateDir(), "receipt.txt"), "keep")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{StateDir(), filepath.Join(StateDir(), "receipt.txt"), executable} {
		if reason := s.CleanupReason(path); reason == "" {
			t.Fatalf("the running app could remove its own state: %s", path)
		}
	}
}

func TestRestoreTrashReportsItemsThatAreAlreadyGone(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Documents", "gone.txt")
	if err := recordTrash([]TrashEntry{{Original: original, Trashed: filepath.Join(s.home, ".Trash", "gone.txt")}}); err != nil {
		t.Fatal(err)
	}
	outcome := s.RestoreTrash([]string{original})
	if len(outcome.Restored) != 0 || len(outcome.Failed) != 1 {
		t.Fatalf("outcome = %+v, want one failure", outcome)
	}
	if outcome.Failed[0].Error != "废纸篓中已找不到该项" {
		t.Errorf("error = %q", outcome.Failed[0].Error)
	}
}

func TestRestoreUsesTheExactReceiptWhenAPathWasTrashedTwice(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, original, "first")
	first := s.TrashPaths([]string{original})
	writeFile(t, original, "second")
	second := s.TrashPaths([]string{original})
	if len(first.Moved) != 1 || len(second.Moved) != 1 {
		t.Fatalf("fixture moves failed: %+v, %+v", first, second)
	}
	if result := s.RestoreTrash([]string{original}); len(result.Restored) != 0 || len(result.Failed) != 1 {
		t.Fatalf("an ambiguous original path cannot pick the newest data: %+v", result)
	}
	result := s.RestoreTrash([]string{original}, map[string]string{original: first.Moved[0].Trashed})
	if len(result.Restored) != 1 {
		t.Fatalf("the exact first receipt could not be restored: %+v", result)
	}
	if content, _ := os.ReadFile(original); string(content) != "first" {
		t.Fatalf("an old history record restored the wrong version: %q", content)
	}
	manifest, err := readTrashManifest()
	if err != nil || len(manifest.Entries) != 1 || manifest.Entries[0].Trashed != second.Moved[0].Trashed {
		t.Fatalf("restoring one version discarded another receipt: %+v, %v", manifest, err)
	}
}

func TestRestoreRefusesAReusedTrashPath(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, original, "old")
	result := s.TrashPaths([]string{original})
	if len(result.Moved) != 1 {
		t.Fatalf("fixture move failed: %+v", result)
	}
	entry := result.Moved[0]
	if err := os.Rename(entry.Trashed, entry.Trashed+".keep"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, entry.Trashed, "unrelated")
	restored := s.RestoreTrash([]string{original}, map[string]string{original: entry.Trashed})
	if len(restored.Restored) != 0 || len(restored.Failed) != 1 || exists(original) {
		t.Fatalf("a reused Trash name bypassed receipt identity: %+v", restored)
	}
	if content, _ := os.ReadFile(entry.Trashed); string(content) != "unrelated" {
		t.Fatal("restore changed an unrelated Trash file")
	}
}

func TestRestoreRefusesAChangedParentSymlink(t *testing.T) {
	s := newTestScanner(t)
	original := filepath.Join(s.home, "Library/Caches/Example/cache.bin")
	writeFile(t, original, "keep")
	trashed := s.TrashPaths([]string{original})
	if len(trashed.Moved) != 1 {
		t.Fatalf("fixture move failed: %+v", trashed)
	}
	parent := filepath.Dir(original)
	if err := os.Rename(parent, parent+".before"); err != nil {
		t.Fatal(err)
	}
	destination := t.TempDir()
	if err := os.Symlink(destination, parent); err != nil {
		t.Fatal(err)
	}
	outcome := s.RestoreTrash([]string{original})
	if len(outcome.Restored) != 0 || len(outcome.Failed) != 1 || !strings.Contains(outcome.Failed[0].Error, "符号链接") {
		t.Fatalf("changed parents cannot redirect restoration: %+v", outcome)
	}
	if exists(filepath.Join(destination, "cache.bin")) || !exists(trashed.Moved[0].Trashed) {
		t.Fatal("restore moved data through a changed parent")
	}
}

func TestAddWhitelistEntryIsVisibleToTheScannerAndToMole(t *testing.T) {
	s := newTestScanner(t)
	cache := filepath.Join(s.home, "Library", "Caches", "com.example.tool")
	writeFile(t, filepath.Join(cache, "blob"), "bytes")

	if _, err := s.AddWhitelistEntry(cache); err != nil {
		t.Fatalf("AddWhitelistEntry: %v", err)
	}
	if !s.Whitelisted(filepath.Join(cache, "blob")) {
		t.Error("a path under the new entry is not protected")
	}
	file, err := os.ReadFile(WhitelistPath(s.home))
	if err != nil {
		t.Fatalf("read whitelist: %v", err)
	}
	if !strings.Contains(string(file), cache) {
		t.Errorf("whitelist file = %q, want the expanded path %s", file, cache)
	}
	// Adding the same entry twice must not duplicate the line.
	if _, err := s.AddWhitelistEntry(cache); err != nil {
		t.Fatalf("AddWhitelistEntry again: %v", err)
	}
	file, _ = os.ReadFile(WhitelistPath(s.home))
	if strings.Count(string(file), cache) != 1 {
		t.Errorf("whitelist file = %q, want one copy of %s", file, cache)
	}
	if got := s.UserWhitelistPaths(); !containsString(got, cache) {
		t.Errorf("UserWhitelistPaths = %v, want %s", got, cache)
	}

	if _, err := s.RemoveWhitelistEntry(cache); err != nil {
		t.Fatalf("RemoveWhitelistEntry: %v", err)
	}
	if s.Whitelisted(cache) {
		t.Error("the removed entry still protects the path")
	}
}

func TestRemoveWhitelistEntryEditsACompositeLine(t *testing.T) {
	s := newTestScanner(t)
	first := filepath.Join(s.home, "Library", "Caches")
	second := filepath.Join(s.home, "Library", "Logs")
	writeFile(t, WhitelistPath(s.home), first+" & "+second+"\n")

	if _, err := s.RemoveWhitelistEntry(first); err != nil {
		t.Fatalf("RemoveWhitelistEntry: %v", err)
	}
	file, _ := os.ReadFile(WhitelistPath(s.home))
	if strings.Contains(string(file), first) {
		t.Errorf("whitelist = %q, want %s gone", file, first)
	}
	if !strings.Contains(string(file), second) {
		t.Errorf("whitelist = %q, want %s kept", file, second)
	}
}

func TestWhitelistEditsWithoutAFileStartFromTheDefaults(t *testing.T) {
	s := newTestScanner(t)
	jetbrains := filepath.Join(s.home, "Library", "Caches", "JetBrains*")
	if !containsString(s.UserWhitelistPaths(), jetbrains) {
		t.Fatalf("UserWhitelistPaths = %v, want the default %s", s.UserWhitelistPaths(), jetbrains)
	}
	if _, err := s.RemoveWhitelistEntry(jetbrains); err != nil {
		t.Fatalf("RemoveWhitelistEntry: %v", err)
	}
	paths := s.UserWhitelistPaths()
	if containsString(paths, jetbrains) {
		t.Errorf("paths = %v, want the removed default gone", paths)
	}
	if !containsString(paths, filepath.Join(s.home, ".gradle", "caches", "*")) {
		t.Errorf("paths = %v, want the other defaults kept", paths)
	}

	spotlight := filepath.Join(s.home, "Library", "Caches", "com.apple.spotlight*")
	if containsString(paths, spotlight) {
		t.Errorf("paths = %v, want always-on safety entries kept out of the editable list", paths)
	}
	if _, err := s.RemoveWhitelistEntry(spotlight); err == nil {
		t.Error("removing a safety entry reported success although it is merged back on load")
	}
	if !s.Whitelisted(filepath.Join(s.home, "Library", "Caches", "com.apple.spotlight.index")) {
		t.Error("the safety entry stopped protecting its path")
	}
}

func TestUserWhitelistPathsSplitsCompositeEntriesAndDropsTheSentinel(t *testing.T) {
	s := newTestScanner(t)
	first := filepath.Join(s.home, "Library", "Caches")
	second := filepath.Join(s.home, "Library", "Logs")
	writeFile(t, WhitelistPath(s.home), "FINDER_METADATA\n"+first+" & "+second+"\n")

	paths := s.UserWhitelistPaths()
	if containsString(paths, "FINDER_METADATA") {
		t.Errorf("paths = %v, want the sentinel dropped", paths)
	}
	if !containsString(paths, first) || !containsString(paths, second) {
		t.Errorf("paths = %v, want both parts of the composite line", paths)
	}
}

func TestValidateWhitelistEntryRejectsTheDangerousOnes(t *testing.T) {
	s := newTestScanner(t)
	for _, entry := range []string{"", "/", "relative/path", "/System/Library"} {
		if _, err := s.AddWhitelistEntry(entry); err == nil {
			t.Errorf("AddWhitelistEntry(%q) accepted an entry mole would refuse", entry)
		}
	}
	if _, err := os.Stat(WhitelistPath(s.home)); !os.IsNotExist(err) {
		t.Errorf("a rejected entry still wrote the whitelist: %v", err)
	}
}

func TestWhitelistTrailingSlashDuplicateSafetyAndCleanWarnings(t *testing.T) {
	s := newTestScanner(t)
	dir := filepath.Join(s.home, "Documents", "KeepMe")
	if _, existed, err := s.AddWhitelistEntryWithStatus(dir + "/"); err != nil || existed {
		t.Fatalf("AddWhitelistEntryWithStatus(%q) = existed:%v err:%v", dir+"/", existed, err)
	}
	if _, existed, err := s.AddWhitelistEntryWithStatus(dir); err != nil || !existed {
		t.Fatalf("duplicate without trailing slash should report alreadyExists=true, got existed:%v err:%v", existed, err)
	}
	spotlight := filepath.Join(s.home, "Library", "Caches", "com.apple.spotlight*")
	if _, _, err := s.AddWhitelistEntryWithStatus(spotlight); err == nil {
		t.Error("adding an always-on safety pattern should return a clear error")
	}

	writeFile(t, WhitelistPath(s.home), "# comment\n"+dir+"\ncom.apple.Safari\nrelative/bad\nFINDER_METADATA\n")
	policy, removed, err := s.CleanWhitelistWarnings()
	if err != nil {
		t.Fatalf("CleanWhitelistWarnings: %v", err)
	}
	if removed != 2 {
		t.Fatalf("removed = %d, want 2", removed)
	}
	if len(policy.Warnings) != 0 {
		t.Fatalf("warnings after clean = %v, want empty", policy.Warnings)
	}
	if !s.Whitelisted(dir) || !policy.ProtectsFinderMetadata() {
		t.Fatal("valid entries and FINDER_METADATA must be preserved")
	}
}

func TestLiveTrashedPathsTracksCurrentTrashEntries(t *testing.T) {
	s := newTestScanner(t)
	target := filepath.Join(s.home, "Library", "Caches", "live-check.bin")
	writeFile(t, target, "hello")
	out := s.TrashPaths([]string{target})
	if len(out.Moved) != 1 {
		t.Fatalf("moved = %+v, want 1", out.Moved)
	}
	trashed := out.Moved[0].Trashed
	if got := s.LiveTrashedPaths(); !containsString(got, trashed) {
		t.Fatalf("LiveTrashedPaths = %v, want %s", got, trashed)
	}
	if err := os.Remove(trashed); err != nil {
		t.Fatalf("remove trashed: %v", err)
	}
	if got := s.LiveTrashedPaths(); containsString(got, trashed) {
		t.Fatalf("LiveTrashedPaths = %v, should not list emptied item %s", got, trashed)
	}
}

func TestTrashPathsExpandsTheTildeSoTheReceiptMatchesThePage(t *testing.T) {
	s := newTestScanner(t)
	writeFile(t, filepath.Join(s.home, "Library", "Caches", "some.app", "blob.bin"), "x")

	// The page hands over ~/… paths whenever homePath has not reached it yet;
	// the receipt must always carry the expanded original, otherwise the page
	// cannot match it back to the row it is waiting on.
	outcome := s.TrashPaths([]string{"~/Library/Caches/some.app"})
	if len(outcome.Moved) != 1 {
		t.Fatalf("moved %d, want 1 (failed %v, skipped %v)", len(outcome.Moved), outcome.Failed, outcome.Skipped)
	}
	want := filepath.Join(s.home, "Library", "Caches", "some.app")
	if got := outcome.Moved[0].Original; got != want {
		t.Errorf("original = %q, want the expanded path %q", got, want)
	}
	if strings.HasPrefix(outcome.Moved[0].Original, "~") {
		t.Error("receipt still contains a tilde path; the page cannot expand it back")
	}
	if outcome.Moved[0].Trashed == "" {
		t.Error("receipt has no trashed path, so restore cannot find the file")
	}
}

// The permission a failed move needs depends on what is being moved: another
// app goes through App Management, a protected Library folder through Full Disk
// Access. Sending the user to the wrong pane is the same as saying nothing.
func TestHumanizeTrashErrorPointsAtTheRightSettingsPane(t *testing.T) {
	denied := &os.PathError{Op: "rename", Path: "/x", Err: syscall.EPERM}

	cases := []struct {
		path string
		want string
		msg  string
	}{
		{"/Applications/Figma.app", "appManagement", "App 管理"},
		{"/Users/me/Library/Mail/1.emlx", "fullDiskAccess", "完全磁盘访问"},
		{"/Users/me/Library/Caches", "fullDiskAccess", "完全磁盘访问"},
		{"/private/var/db/sudo", "fullDiskAccess", "完全磁盘访问"},
		{"/Users/me/Downloads/report.pdf", "filesAndFolders", "文件与文件夹"},
		{"/Users/me/Documents/tax", "filesAndFolders", "文件与文件夹"},
		{"/Users/me/Desktop/shot.png", "filesAndFolders", "文件与文件夹"},
		{"/Users/me/Notes/todo.md", "", "权限不足"},
		// Another app's data container: the switch that unblocks it is the App
		// Data policy, and the pane that carries it is Full Disk Access.
		{"/Users/me/Library/Group Containers/6N38VWS5BX.ru.keepcoder.Telegram", "fullDiskAccess", "数据容器"},
		{"/Users/me/Library/Containers/com.docker.docker", "fullDiskAccess", "数据容器"},
	}
	for _, c := range cases {
		message, pane := humanizeTrashError(c.path, denied)
		if pane != c.want {
			t.Fatalf("%s: pane = %q, want %q", c.path, pane, c.want)
		}
		if !strings.Contains(message, c.msg) {
			t.Fatalf("%s: message %q does not mention %q", c.path, message, c.msg)
		}
	}

	// Non-permission failures carry no pane: there is nothing to grant.
	for _, err := range []error{syscall.ENOSPC, syscall.EXDEV, os.ErrNotExist} {
		if _, pane := humanizeTrashError("/Users/me/file", err); pane != "" {
			t.Fatalf("%v: unexpected pane %q", err, pane)
		}
	}

	s := &Scanner{home: t.TempDir()}
	failure := s.trashFailure("/Applications/Figma.app", denied)
	if failure.Path != "/Applications/Figma.app" || failure.Pane != "appManagement" {
		t.Fatalf("trashFailure = %+v", failure)
	}
	if failure := s.trashFailure("/Users/me/Library/Saved Application State/com.apple.Terminal.savedState", denied); failure.Pane != "fullDiskAccess" {
		t.Fatalf("without Full Disk Access the Library denial points at its pane: %+v", failure)
	}

	// Once Full Disk Access is on, a denial is not that switch: no pane, plain reason.
	if err := os.MkdirAll(filepath.Dir(s.tccDBPath()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.tccDBPath(), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/Users/me/Library/Saved Application State/com.apple.Terminal.savedState", "/Users/me/Downloads/report.pdf"} {
		if failure := s.trashFailure(path, denied); failure.Pane != "" || failure.Error != deniedDespiteFullDiskReason {
			t.Fatalf("%s: granted Full Disk Access must not prescribe it again: %+v", path, failure)
		}
	}
	if failure := s.trashFailure("/Applications/Figma.app", denied); failure.Pane != "appManagement" {
		t.Fatalf("App Management is a separate switch: %+v", failure)
	}
}

func TestAppBundleDetectionIgnoresCaseAndTrailingSlash(t *testing.T) {
	for _, path := range []string{"/Applications/Slack.app", "/Applications/Slack.App/", "/Users/me/Desktop/Thing.app"} {
		if !isAppBundle(path) {
			t.Fatalf("%s should be an app bundle", path)
		}
	}
	for _, path := range []string{"/Applications", "/Applications/.hidden", "/Users/me/app.txt"} {
		if isAppBundle(path) {
			t.Fatalf("%s should not be an app bundle", path)
		}
	}
}

func TestNeedsFullDiskAccessCoversProtectedTrees(t *testing.T) {
	protected := []string{
		"/Users/me/Library/Mail",
		"/Users/me/Library",
		"/Library/Application Support/Foo",
		"/private/var/folders/x",
	}
	for _, path := range protected {
		if !needsFullDiskAccess(path) {
			t.Fatalf("%s should need Full Disk Access", path)
		}
	}
	for _, path := range []string{"/Users/me/Notes", "/Applications/Slack.app", "/tmp/lib"} {
		if needsFullDiskAccess(path) {
			t.Fatalf("%s should not need Full Disk Access", path)
		}
	}
}

func TestNeedsFolderAccessCoversTheGuardedFolders(t *testing.T) {
	for _, path := range []string{"/Users/me/Downloads/x.bin", "/Users/me/Documents", "/Users/me/Desktop/a.png"} {
		if !needsFolderAccess(path) {
			t.Fatalf("%s should need Files and Folders access", path)
		}
	}
	for _, path := range []string{"/Users/me/Notes/x.md", "/Users/me/DownloadsArchive", "/Applications/Slack.app"} {
		if needsFolderAccess(path) {
			t.Fatalf("%s should not need Files and Folders access", path)
		}
	}
}

func TestMoveToTrashMovesAnIsolatedFilePromptly(t *testing.T) {
	dir := t.TempDir()
	trash := t.TempDir()
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	t.Setenv("MOLE_STUDIO_TRASH_DIR", trash)

	file := filepath.Join(dir, "prompt.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	trashed, err := moveToTrash(file)
	if err != nil {
		t.Fatalf("move failed: %v", err)
	}
	if elapsed := time.Since(started); elapsed > 3*time.Second {
		t.Fatalf("isolated file move took %v", elapsed)
	}
	if !exists(trashed) {
		t.Fatalf("trashed path %q does not exist", trashed)
	}
	if exists(file) {
		t.Fatal("original still exists after the move")
	}
}

func TestLogTrashOutcomeAppendsOneJSONLine(t *testing.T) {
	state := t.TempDir()
	t.Setenv("MOLE_STUDIO_STATE_DIR", state)

	logTrashOutcome("trash", TrashOutcome{
		Requested: 2,
		Moved:     []TrashEntry{{Original: "/Users/me/a.txt", Trashed: "/Users/me/.Trash/a.txt", At: 1}},
		Failed:    []TrashFailure{{Path: "/Users/me/b.app", Error: "拒绝", Pane: "appManagement"}},
	})

	raw, err := os.ReadFile(filepath.Join(state, "trash.log"))
	if err != nil {
		t.Fatalf("no audit log written: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 1 {
		t.Fatalf("want one line, got %d: %q", len(lines), string(raw))
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &record); err != nil {
		t.Fatalf("log line is not JSON: %v", err)
	}
	if record["action"] != "trash" || record["requested"] != float64(2) || record["moved"] != float64(1) {
		t.Fatalf("unexpected record: %v", record)
	}
}

// A move out of the read-only system volume fails with EXDEV, which is not a
// cross-volume problem the user can fix by hand — say what it really is.
func TestHumanizeTrashErrorExplainsTheReadOnlySystemVolume(t *testing.T) {
	crossDevice := &os.LinkError{Op: "rename", Old: "/System/x", New: "/Users/me/.Trash/x", Err: syscall.EXDEV}

	message, pane := humanizeTrashError("/System/Library/CoreServices/SystemVersion.plist", crossDevice)
	if pane != "" {
		t.Fatalf("read-only system file needs no permission grant, got pane %q", pane)
	}
	if !strings.Contains(message, "系统卷") {
		t.Fatalf("message %q does not mention the system volume", message)
	}

	message, _ = humanizeTrashError("/Volumes/USB/photo.jpg", crossDevice)
	if !strings.Contains(message, "跨卷") {
		t.Fatalf("a real cross-volume move should still say 跨卷, got %q", message)
	}
}

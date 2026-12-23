package scanner

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBuildFullScanPayloadSkipsPersonalLargeFileWalk(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read the denied traversal fixture")
	}
	s := moleTestScanner(t, "/sbin/launchd\n")
	s.appDirs = []string{filepath.Join(s.home, "Applications")}
	s.systemLibrary = filepath.Join(s.home, "system-library")
	s.systemTCCPath = filepath.Join(s.home, "no-tcc")
	s.installProbe = func(aiInstall) bool { return false }
	writeTestFile(t, filepath.Join(s.home, "Documents/personal/archive/movie.bin"), 16_000_000)
	// Installer discovery stops above this directory; only the removed deep walk reaches it.
	denied := fixtureDir(t, s.home, "Documents/personal/archive/locked", 4096)
	if err := os.Chmod(denied, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chmod(denied, 0o755)
		clearReadWarningsForRoots([]string{s.home})
	})
	clearReadWarningsForRoots([]string{s.home})
	if files := s.scanLargeFiles(); len(files) != 1 || files[0]["path"] != "~/Documents/personal/archive/movie.bin" {
		t.Fatalf("the independent large-file scan must still reach the fixture: %v", files)
	}
	found := false
	for _, warning := range scanReadWarnings(s.home) {
		if warning["path"] == denied && warning["kind"] == warnPermission {
			found = true
		}
	}
	if !found {
		t.Fatal("the deep-walk tripwire did not produce an actual read warning")
	}
	payload := s.BuildFullScanPayload()
	if payload.LargeFiles == nil || len(payload.LargeFiles) != 0 {
		t.Fatalf("full scans must leave large files to the space analyzer: %v", payload.LargeFiles)
	}
	data, err := json.Marshal(payload)
	if err != nil || !bytes.Contains(data, []byte(`"largeFiles":[]`)) {
		t.Fatalf("the payload must publish an empty array, not null: err=%v, payload=%s", err, data)
	}
	for _, warning := range payload.ReadWarnings {
		path, _ := warning["path"].(string)
		if withinPath(path, filepath.Join(s.home, "Documents")) {
			t.Fatalf("full scan recursed into personal documents: %v", warning)
		}
	}
}

func TestBuildFullScanPayloadPublishesAppsBeforeCompletion(t *testing.T) {
	s := moleTestScanner(t, "/sbin/launchd\n")
	s.appDirs = []string{filepath.Join(s.home, "Applications")}
	s.systemLibrary = filepath.Join(s.home, "system-library")
	s.systemTCCPath = filepath.Join(s.home, "no-tcc")
	s.installProbe = func(aiInstall) bool { return false }
	app := filepath.Join(s.appDirs[0], "Example.app")
	writeFile(t, filepath.Join(app, "Contents", "Info.plist"), `<plist><dict><key>CFBundleIdentifier</key><string>org.example.test</string><key>CFBundleShortVersionString</key><string>1.0</string></dict></plist>`)
	fixtureDir(t, s.home, "Library/Caches/org.example.test", 4096)
	// A real artifact's idle check holds another section until the test releases it.
	fixtureDir(t, s.home, "Projects/demo/node_modules", minArtifactBytes+4096)
	writeFile(t, filepath.Join(s.home, "Projects/demo/package.json"), `{}`)
	entered, release := make(chan struct{}), make(chan struct{})
	var blocked, released sync.Once
	unblock := func() { released.Do(func() { close(release) }) }
	defer unblock()
	s.builderProbe = func() ([]builderProc, error) {
		blocked.Do(func() { close(entered) })
		<-release
		return nil, nil
	}
	type appSnapshot struct {
		apps []map[string]any
		home string
	}
	ready, done := make(chan appSnapshot, 1), make(chan FullScanPayload, 1)
	var calls atomic.Int32
	go func() {
		done <- s.BuildFullScanPayloadWithAppsReady(func(apps []map[string]any, home string) {
			calls.Add(1)
			ready <- appSnapshot{apps, home}
		})
	}()
	var early appSnapshot
	select {
	case early = <-ready:
	case <-time.After(10 * time.Second):
		t.Fatal("apps were not published before the blocked section")
	}
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("fixture did not block another scan section")
	}
	select {
	case <-done:
		t.Fatal("full scan completed before its blocked section")
	default:
	}
	if early.home != s.home || len(early.apps) != 1 || early.apps[0]["id"] != app {
		t.Fatalf("early apps snapshot: %#v", early)
	}
	expected, err := json.Marshal(early.apps)
	if err != nil {
		t.Fatal(err)
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
			}
			early.apps[0]["name"] = "callback-owned copy"
			early.apps[0]["subpaths"].([]map[string]any)[0]["checked"] = true
		}
	}()
	unblock()
	var payload FullScanPayload
	select {
	case payload = <-done:
	case <-time.After(10 * time.Second):
		close(stop)
		<-stopped
		t.Fatal("full scan did not finish after release")
	}
	actual, err := json.Marshal(payload.AppsList)
	close(stop)
	<-stopped
	if err != nil || !bytes.Equal(actual, expected) || payload.HomePath != early.home || calls.Load() != 1 {
		t.Fatalf("callback snapshot must be independent and match final apps: calls=%d, err=%v\nwant %s\ngot %s", calls.Load(), err, expected, actual)
	}
}

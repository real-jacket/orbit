package scanner

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestFullScanSectionsUseTwoBackgroundWorkers(t *testing.T) {
	const count = 9
	var active, maximum, completed atomic.Int32
	var calls [count]atomic.Int32
	entered := make(chan struct{}, count)
	release := make(chan struct{})
	var sections []func()
	for i := range count {
		sections = append(sections, func() {
			calls[i].Add(1)
			n := active.Add(1)
			for old := maximum.Load(); n > old; old = maximum.Load() {
				if maximum.CompareAndSwap(old, n) {
					break
				}
			}
			entered <- struct{}{}
			<-release
			active.Add(-1)
			completed.Add(1)
		})
	}
	done := make(chan struct{})
	go func() { runScanSections(sections); close(done) }()
	for range 2 {
		select {
		case <-entered:
		case <-time.After(2 * time.Second):
			close(release)
			t.Fatal("section worker did not start")
		}
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("section workers did not finish")
	}
	if maximum.Load() != 2 || completed.Load() != count || active.Load() != 0 {
		t.Fatalf("worker pool: maximum=%d, completed=%d, active=%d", maximum.Load(), completed.Load(), active.Load())
	}
	for i := range calls {
		if calls[i].Load() != 1 {
			t.Errorf("section %d ran %d times", i, calls[i].Load())
		}
	}
}

func TestScanTraversalsShareTheDirectoryBudget(t *testing.T) {
	if cap(walkSlots) != 2 || cap(walkWorkers) != 1 {
		t.Fatal("directory concurrency exceeds the background budget")
	}
	s := newTestScanner(t)
	root := filepath.Join(s.home, "Downloads/project")
	writeFile(t, filepath.Join(root, "package.json"), "{}")
	walkSlots <- struct{}{}
	walkSlots <- struct{}{}
	started, done := make(chan struct{}, 4), make(chan struct{}, 4)
	for _, walk := range []func(){
		func() { s.fastDirectorySize(root, 0) },
		func() { inspectArtifactContent(root, time.Now().Add(time.Second), false) },
		func() { var out []artifactCandidate; s.walkArtifacts(root, time.Now().Add(time.Second), &out) },
		func() { s.scanLargeFiles() },
	} {
		go func() { started <- struct{}{}; walk(); done <- struct{}{} }()
	}
	for range 4 {
		<-started
	}
	select {
	case <-done:
		t.Error("a disk traversal bypassed the shared slots")
	case <-time.After(20 * time.Millisecond):
	}
	<-walkSlots
	<-walkSlots
	for range 4 {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("disk traversal did not finish after releasing slots")
		}
	}
}

func TestArtifactContentChecksAuthorshipAndEditsInOneWalk(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(root, "dependency/index.js"), "code")
	writeFile(t, filepath.Join(root, ".cache/private-keypair.json"), "secret")
	writeFile(t, filepath.Join(root, ".cache/generated.js"), "generated")
	writeFile(t, filepath.Join(root, ".package-lock.json"), "record")
	writeFile(t, filepath.Join(outside, ".git/HEAD"), "outside repository")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for name, stamp := range map[string]int64{"dependency/index.js": 100, ".cache/private-keypair.json": 300, ".cache/generated.js": 300, ".package-lock.json": 300} {
		time := time.Unix(stamp, 0)
		if err := os.Chtimes(filepath.Join(root, name), time, time); err != nil {
			t.Fatal(err)
		}
	}
	facts := inspectArtifactContent(root, time.Now().Add(time.Second), false)
	if !facts.complete || !facts.authored || facts.newest != 100 {
		t.Fatalf("combined content facts = %+v", facts)
	}
	if err := os.Remove(filepath.Join(root, ".cache/private-keypair.json")); err != nil {
		t.Fatal(err)
	}
	facts = inspectArtifactContent(root, time.Now().Add(time.Second), false)
	if facts.authored {
		t.Fatal("followed a link to an external repository")
	}
	if facts := inspectArtifactContent(root, time.Now().Add(-time.Second), false); facts.complete {
		t.Fatal("expired content scan claimed a complete result")
	}
}

func TestArtifactContentStopsOnAuthoredButNewerFileStillScans(t *testing.T) {
	for _, marker := range []string{"dependency/.git/edited", "dependency/private-keypair.json"} {
		t.Run(marker, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, marker)
			writeFile(t, file, "authored")
			stamp := time.Unix(300, 0)
			if err := os.Chtimes(file, stamp, stamp); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(time.Second)
			facts := inspectArtifactContent(root, deadline, true)
			if !facts.authored || !facts.complete || facts.newest != 0 {
				t.Fatalf("authored marker did not stop content inspection immediately: %+v", facts)
			}
			if found, complete := hasAuthoredMarker(root, deadline); !found || !complete {
				t.Fatal("author-only inspection lost its positive result")
			}
			if found, complete := hasNewerFile(root, 200, deadline); !found || !complete {
				t.Fatal("newer-file inspection stopped at an authored marker")
			}
			if marker == "dependency/.git/edited" {
				restrictFixture(t, filepath.Dir(file), 0)
				facts = inspectArtifactContent(root, deadline, true)
				if !facts.authored || !facts.complete {
					t.Fatalf("author-only inspection entered the unreadable repository: %+v", facts)
				}
				if found, complete := hasNewerFile(root, 200, deadline); found || complete {
					t.Fatal("newer-file inspection skipped an unreadable repository")
				}
			}
		})
	}
}

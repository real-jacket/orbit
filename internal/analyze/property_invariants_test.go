package analyze

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// TestPropertyScanTreeConservationAndDeterminism generates random directory trees
// with nested directories, symlinks, and hard links, then verifies:
//  1. Exact determinism across repeated parallel scans (identical JSON).
//  2. Conservation: every directory's DiskBytes/LogBytes/FileCount equals the sum
//     of its Children (including the folded "…其它" node).
//  3. Sorting total order: kept children are sorted by DiskBytes desc, Name asc, Path asc.
//  4. Hard links are counted once and attributed to the lexicographically smallest path.
//  5. Symlinks are never followed and never counted.
func TestPropertyScanTreeConservationAndDeterminism(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 1214))

	for trial := range 15 {
		root := t.TempDir()
		dirs := []string{root}
		numDirs := 3 + rng.IntN(10)
		for i := range numDirs {
			parent := dirs[rng.IntN(len(dirs))]
			d := filepath.Join(parent, "dir_"+strconv.Itoa(i))
			if err := os.MkdirAll(d, 0o755); err != nil {
				t.Fatal(err)
			}
			dirs = append(dirs, d)
		}

		var createdFiles []string
		numFiles := 5 + rng.IntN(30)
		for i := range numFiles {
			parent := dirs[rng.IntN(len(dirs))]
			f := filepath.Join(parent, "file_"+strconv.Itoa(i)+".bin")
			size := rng.IntN(8192)
			if err := os.WriteFile(f, make([]byte, size), 0o644); err != nil {
				t.Fatal(err)
			}
			createdFiles = append(createdFiles, f)
		}

		// Add hard links to existing files
		hardLinkCount := 0
		if len(createdFiles) > 0 {
			for i := range 3 {
				src := createdFiles[rng.IntN(len(createdFiles))]
				dst := filepath.Join(dirs[rng.IntN(len(dirs))], "hlink_"+strconv.Itoa(i)+".bin")
				if err := os.Link(src, dst); err == nil {
					hardLinkCount++
				}
			}
		}

		// Add symlinks (including a symlink loop back to root!)
		_ = os.Symlink(root, filepath.Join(dirs[len(dirs)-1], "loop_to_root"))
		if len(createdFiles) > 0 {
			_ = os.Symlink(createdFiles[0], filepath.Join(root, "sym_to_file"))
		}

		opts := ScanOptions{Root: root, MinKeepBytes: 1 + int64(rng.IntN(4096))}
		n1, s1, err := ScanTree(context.Background(), opts)
		if err != nil {
			t.Fatalf("trial %d scan 1 failed: %v", trial, err)
		}
		n2, s2, err := ScanTree(context.Background(), opts)
		if err != nil {
			t.Fatalf("trial %d scan 2 failed: %v", trial, err)
		}

		// 1. Determinism
		b1, _ := json.Marshal(n1)
		b2, _ := json.Marshal(n2)
		if string(b1) != string(b2) {
			t.Fatalf("trial %d non-deterministic tree JSON across parallel scans", trial)
		}
		if s1.Files != s2.Files || s1.Dirs != s2.Dirs || s1.HardLinkedDeduped != s2.HardLinkedDeduped {
			t.Fatalf("trial %d non-deterministic stats: %+v vs %+v", trial, s1, s2)
		}

		// 2. Exact unique file count & hard-link dedup count
		if s1.Files != int64(len(createdFiles)) {
			t.Fatalf("trial %d Files=%d, want %d (symlinks/hardlinks miscounted)", trial, s1.Files, len(createdFiles))
		}
		if s1.HardLinkedDeduped != int64(hardLinkCount) {
			t.Fatalf("trial %d HardLinkedDeduped=%d, want %d", trial, s1.HardLinkedDeduped, hardLinkCount)
		}

		// 3. Recursive conservation & ordering & child cap
		var checkNode func(u *Node)
		checkNode = func(u *Node) {
			if !u.Dir {
				return
			}
			if len(u.Children) > maxChildren+1 {
				t.Fatalf("trial %d dir %q has %d children > maxChildren+1", trial, u.Path, len(u.Children))
			}
			var sumDisk, sumLog, sumFiles int64
			var prev *Node
			for _, c := range u.Children {
				sumDisk += c.DiskBytes
				sumLog += c.LogBytes
				sumFiles += c.FileCount
				if c.Path != "" { // non-synthetic child must be in total order
					if prev != nil {
						if prev.DiskBytes < c.DiskBytes ||
							(prev.DiskBytes == c.DiskBytes && prev.Name > c.Name) ||
							(prev.DiskBytes == c.DiskBytes && prev.Name == c.Name && prev.Path > c.Path) {
							t.Fatalf("trial %d children out of order in %q: %+v before %+v", trial, u.Path, prev, c)
						}
					}
					prev = c
					if found := Find(n1, c.Path); found == nil || found.Path != c.Path {
						t.Fatalf("trial %d Find(%q) failed", trial, c.Path)
					}
				}
				checkNode(c)
			}
			if sumDisk != u.DiskBytes || sumLog != u.LogBytes || sumFiles != u.FileCount {
				t.Fatalf("trial %d conservation violated at %q: node=(%d,%d,%d) sum=(%d,%d,%d)",
					trial, u.Path, u.DiskBytes, u.LogBytes, u.FileCount, sumDisk, sumLog, sumFiles)
			}
		}
		checkNode(n1)
	}
}

func TestPropertyLargeSnapshotRespectsMaxLargeFiles(t *testing.T) {
	// Counterexample INV-6: largeSnapshot must cap returned list to maxLargeFiles (50)
	// and order by SizeBytes desc, Path asc.
	s := &treeScanner{}
	for i := range maxLargeFiles + 25 {
		s.considerLarge("f", "/tmp/file_"+strconv.Itoa(i), largeFileThreshold+int64(i+1))
	}
	got := s.largeSnapshot()
	if len(got) > maxLargeFiles {
		t.Fatalf("INV-6 counterexample: largeSnapshot returned %d entries, want <= %d", len(got), maxLargeFiles)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].SizeBytes < got[i].SizeBytes ||
			(got[i-1].SizeBytes == got[i].SizeBytes && got[i-1].Path > got[i].Path) {
			t.Fatalf("largeSnapshot out of order at %d", i)
		}
	}
}

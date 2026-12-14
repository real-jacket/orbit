package analyze

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func BenchmarkScanTree5000Files(b *testing.B) {
	root := b.TempDir()
	// Create 100 directories x 50 files = 5,000 files
	payload := make([]byte, 4096)
	for d := range 100 {
		dir := filepath.Join(root, "dir_"+strconv.Itoa(d))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		for f := range 50 {
			p := filepath.Join(dir, "file_"+strconv.Itoa(f)+".dat")
			if err := os.WriteFile(p, payload, 0o644); err != nil {
				b.Fatal(err)
			}
		}
	}
	opts := ScanOptions{Root: root, MinKeepBytes: 1 << 20}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		node, stats, err := ScanTree(context.Background(), opts)
		if err != nil || stats.Files != 5000 || node == nil {
			b.Fatalf("unexpected result: err=%v files=%d", err, stats.Files)
		}
	}
}

package scanner

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func BenchmarkMoleProtectedName(b *testing.B) {
	names := []string{
		"com.apple.Safari",
		"com.example.harmless.cache",
		"Cursor",
		"random-non-matching-app-name-xyz",
		"com.1password.1password",
		"my-custom-electron-app",
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, n := range names {
			_ = moleProtectedName(n)
		}
	}
}

func BenchmarkMatchMoleGlobTypical(b *testing.B) {
	pat := "/users/tester/library/caches/com.jetbrains.*"
	target := "/users/tester/library/caches/com.jetbrains.goland"
	miss := "/users/tester/library/caches/com.other.app"
	b.ReportAllocs()
	for b.Loop() {
		_ = matchMoleGlob(pat, target)
		_ = matchMoleGlob(pat, miss)
	}
}

func BenchmarkMatchMoleGlobAdversarial(b *testing.B) {
	// Smaller than 40 so baseline finishes within seconds while still showing the blowup.
	pat := "*a*a*a*a*a*a*b"
	target := strings.Repeat("a", 24)
	b.ReportAllocs()
	for b.Loop() {
		_ = matchMoleGlob(pat, target)
	}
}

func BenchmarkBuiltinCleanupProtection(b *testing.B) {
	home := "/Users/tester"
	paths := []string{
		home + "/Library/Caches/com.example.app",
		home + "/Library/Caches/ms-playwright",
		home + "/Documents",
		home + "/Projects/demo/node_modules",
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range paths {
			_, _ = builtinCleanupProtection(p, home, nil)
		}
	}
}

func BenchmarkWhitelistProtection(b *testing.B) {
	home := "/Users/tester"
	w := LoadWhitelist(b.TempDir())
	paths := []string{
		home + "/Library/Caches/com.example.app",
		home + "/Library/Caches/JetBrains2026",
		home + "/Library/Caches/com.apple.Safari",
		home + "/Projects/foo/dist",
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, p := range paths {
			_, _ = w.Protection(p)
		}
	}
}

func BenchmarkBuildFullScanPayload(b *testing.B) {
	home := b.TempDir()
	appDir := b.TempDir()
	b.Setenv("MOLE_STUDIO_STATE_DIR", b.TempDir())

	// Populate a realistic synthetic home with caches, logs, apps, and project artifacts.
	payload := make([]byte, 4096)
	dirs := []string{
		"Library/Caches/com.example.alpha",
		"Library/Caches/com.example.beta",
		"Library/Caches/com.example.gamma",
		"Library/Logs/ExampleApp",
		"Library/Application Support/Google/Chrome/Default/Code Cache",
		"Library/Application Support/Cursor/Cache",
		"Projects/demo/node_modules",
		"Projects/demo2/target",
	}
	for _, rel := range dirs {
		d := filepath.Join(home, rel)
		if err := os.MkdirAll(d, 0o755); err != nil {
			b.Fatal(err)
		}
		for i := range 10 {
			if err := os.WriteFile(filepath.Join(d, "f"+strconv.Itoa(i)+".bin"), payload, 0o644); err != nil {
				b.Fatal(err)
			}
		}
	}
	// Create a whitelist file with 15 entries
	wlDir := filepath.Join(home, ".config", "mole")
	_ = os.MkdirAll(wlDir, 0o755)
	_ = os.WriteFile(filepath.Join(wlDir, "whitelist"), []byte("~/Library/Caches/keep-me\n~/Projects/keep\n"), 0o644)

	s := &Scanner{
		home:          home,
		appDirs:       []string{appDir},
		processProbe:  func() (string, error) { return "launchd\n", nil },
		handleProbe:   func(string) (bool, error) { return false, nil },
		builderProbe:  func() ([]builderProc, error) { return nil, nil },
		installProbe:  func(aiInstall) bool { return false },
		systemTCCPath: filepath.Join(home, "no-tcc"),
		processTTL:    2 * time.Second,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		p := s.BuildFullScanPayload()
		if p.HomePath != home {
			b.Fatalf("unexpected HomePath %q", p.HomePath)
		}
	}
}

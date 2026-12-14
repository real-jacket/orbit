package scanner

import (
	"strings"
	"testing"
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

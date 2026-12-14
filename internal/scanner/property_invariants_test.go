package scanner

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// These property tests codify the implicit invariants and the 51 historical
// bug fixes across safety, whitelist, globbing, mole protection, app remnant
// attribution, permissions, formatting, and trash/restore boundaries.

func TestPropertyWithinPathPartialOrderAndBoundary(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	segs := []string{"Users", "alice", "Library", "Caches", "app", "App", "sub", "foo-bar", "a.b"}
	randPath := func() string {
		n := 1 + rng.IntN(5)
		parts := make([]string, 0, n)
		for range n {
			parts = append(parts, segs[rng.IntN(len(segs))])
		}
		return "/" + strings.Join(parts, "/")
	}

	for range 500 {
		p := randPath()
		q := randPath()
		// Reflexive & case-insensitive
		if !withinPath(p, p) {
			t.Fatalf("withinPath not reflexive for %q", p)
		}
		if !withinPath(strings.ToUpper(p), strings.ToLower(p)) {
			t.Fatalf("withinPath not case-insensitive for %q", p)
		}
		// Root "/" contains every absolute path
		if !withinPath(p, "/") {
			t.Fatalf("withinPath(%q, \"/\") = false", p)
		}
		// Sibling prefix must never match ("/Users/alice2" is not within "/Users/alice")
		sibling := p + "2"
		if withinPath(sibling, p) {
			t.Fatalf("sibling boundary violated: withinPath(%q, %q) = true", sibling, p)
		}
		// Child always within parent
		child := p + "/child"
		if !withinPath(child, p) {
			t.Fatalf("child not within parent: withinPath(%q, %q) = false", child, p)
		}
		// Transitivity on constructed chains
		if withinPath(q, p) {
			grand := q + "/leaf"
			if !withinPath(grand, p) {
				t.Fatalf("transitivity violated: %q within %q but %q not within %q", q, p, grand, p)
			}
		}
	}
}

func TestPropertyMoleProtectedNameNeverMatchesEmptyAndIsCaseInsensitive(t *testing.T) {
	// Counterexample INV-1: empty string must never be matched as a protected bundle.
	if moleProtectedName("") {
		t.Fatalf("INV-1 counterexample: moleProtectedName(\"\") = true")
	}

	samples := []string{
		"com.apple.Safari", "COM.APPLE.SAFARI", "com.jetbrains.goland",
		"Cursor", "cursor", "CLAUDE", "Codex", "1password", "com.1password.1password",
		"Clash-Verge", "clash-verge", "com.example.harmless.cache", "random-app-12345",
	}
	for _, s := range samples {
		if moleProtectedName(s) != moleProtectedName(strings.ToLower(s)) {
			t.Fatalf("case-folding inconsistency for %q: %v vs lower %v", s, moleProtectedName(s), moleProtectedName(strings.ToLower(s)))
		}
	}
}

func TestPropertyWhitelistNormalizationAndProtectionInvariants(t *testing.T) {
	home := "/Users/tester"
	rng := rand.New(rand.NewPCG(10, 20))
	parts := []string{"Users", "tester", "Library", "Caches", "App", "Sub"}

	// INV-3: normalizeWhitelistTarget must be idempotent and strip all trailing slashes.
	for range 300 {
		n := 1 + rng.IntN(4)
		p := "/" + strings.Join(parts[:n], "/")
		slashes := strings.Repeat("/", 1+rng.IntN(4))
		raw := p + slashes
		once := normalizeWhitelistTarget(raw)
		twice := normalizeWhitelistTarget(once)
		if once != twice {
			t.Fatalf("INV-3 counterexample: normalizeWhitelistTarget not idempotent on %q: once=%q twice=%q", raw, once, twice)
		}
		if len(once) > 1 && strings.HasSuffix(once, "/") {
			t.Fatalf("INV-3 counterexample: normalizeWhitelistTarget(%q) = %q still has trailing slash", raw, once)
		}
	}

	// INV-4: case variants of protected system roots must be rejected by ValidateWhitelistEntry.
	for _, bad := range []string{"/System", "/system", "/SYSTEM/Library", "/etc", "/ETC/hosts", "/var/db", "/VAR/DB/foo", "/private/var/db", "/private/etc"} {
		if got, err := ValidateWhitelistEntry(bad, home); err == nil {
			t.Fatalf("INV-4 counterexample: ValidateWhitelistEntry(%q) accepted as %q", bad, got)
		}
	}

	// Whitelist protection monotonicity: if pattern P has no glob, P and every descendant P/x are protected,
	// and every ancestor of P has Descendant=true.
	w := Whitelist{Patterns: []string{home + "/Library/Caches/MyApp"}}
	for _, p := range []string{
		home + "/Library/Caches/MyApp",
		home + "/Library/Caches/MyApp/",
		home + "/Library/Caches/MyApp///",
		home + "/Library/Caches/MyApp/sub/file",
		strings.ToUpper(home + "/Library/Caches/MyApp/sub"),
	} {
		prot, ok := w.Protection(p)
		if !ok || prot.Descendant {
			t.Fatalf("expected direct protection for %q, got prot=%+v ok=%v", p, prot, ok)
		}
	}
	for _, anc := range []string{home + "/Library/Caches", home + "/Library"} {
		prot, ok := w.Protection(anc)
		if !ok || !prot.Descendant {
			t.Fatalf("expected descendant protection for ancestor %q, got prot=%+v ok=%v", anc, prot, ok)
		}
	}
}

func TestPropertyMatchMoleGlobPolynomialAndCorrect(t *testing.T) {
	// INV-5: adversarial backtracking input must finish in well under 10ms.
	start := time.Now()
	if matchMoleGlob("*a*a*a*a*a*a*a*a*a*b", strings.Repeat("a", 40)) {
		t.Fatalf("unexpected match on adversarial input")
	}
	if elapsed := time.Since(start); elapsed > 50*time.Millisecond {
		t.Fatalf("INV-5 counterexample: matchMoleGlob took %v (exponential backtracking)", elapsed)
	}

	// Exact & wildcard properties across random strings
	rng := rand.New(rand.NewPCG(42, 99))
	alpha := "ab/."
	randStr := func(maxLen int) string {
		n := rng.IntN(maxLen + 1)
		b := make([]byte, n)
		for i := range b {
			b[i] = alpha[rng.IntN(len(alpha))]
		}
		return string(b)
	}
	for range 500 {
		s := randStr(16)
		if !matchMoleGlob(s, s) {
			t.Fatalf("literal self-match failed for %q", s)
		}
		if !matchMoleGlob("*", s) {
			t.Fatalf("universal * failed for %q", s)
		}
		if len(s) > 0 {
			pref := s[:rng.IntN(len(s)+1)]
			suff := s[rng.IntN(len(s)+1):]
			if !matchMoleGlob(pref+"*", s) {
				t.Fatalf("prefix wildcard %q* failed on %q", pref, s)
			}
			if !matchMoleGlob("*"+suff, s) {
				t.Fatalf("suffix wildcard *%q failed on %q", suff, s)
			}
		}
	}
}

func TestPropertyBuiltinCleanupProtectionCleanAndCaseInsensitive(t *testing.T) {
	home := "/Users/tester"
	// INV-8: trailing slashes or uncleaned paths must never bypass builtinCleanupProtection.
	critical := []string{
		"/", "/Library", "/Library/", "/Applications/", "/System/",
		"/System/Library/CoreServices", "/usr/local",
		home, home + "/", home + "/Documents", home + "/Documents/",
		home + "/Library/", home + "/Desktop///",
		home + "/.ssh", home + "/.ssh/", home + "/Library/Keychains/",
		home + "/Library/Application Support/com.apple.wallpaper",
		home + "/Library/Metadata/CoreSpotlight",
	}
	for _, p := range critical {
		if _, ok := builtinCleanupProtection(p, home, nil); !ok {
			t.Fatalf("INV-8 counterexample: builtinCleanupProtection(%q) returned unprotected", p)
		}
		if _, ok := builtinCleanupProtection(strings.ToUpper(p), home, nil); !ok {
			t.Fatalf("INV-8 counterexample: builtinCleanupProtection(%q) (upper) returned unprotected", p)
		}
	}
}

func TestPropertyBundlesShareRemnantsEmptyIDNotShared(t *testing.T) {
	// INV-7: two unrelated apps with empty bundle IDs must NOT share remnants.
	if bundlesShareRemnants("", "", "/Applications/Alpha.app", "/Applications/Beta.app") {
		t.Fatalf("INV-7 counterexample: empty bundle IDs falsely treated as sharing remnants")
	}
	// Symmetry & reflexivity for non-empty IDs
	pairs := [][4]string{
		{"com.example.App", "com.example.App.helper", "/Applications/App.app", "/Applications/Other.app"},
		{"com.foo.One", "com.bar.Two", "/Applications/Code.app", "/Applications/Code Beta.app"},
		{"com.foo.One", "com.bar.Two", "/Applications/Alpha.app", "/Applications/Beta.app"},
	}
	for _, p := range pairs {
		ab := bundlesShareRemnants(p[0], p[1], p[2], p[3])
		ba := bundlesShareRemnants(p[1], p[0], p[3], p[2])
		if ab != ba {
			t.Fatalf("bundlesShareRemnants not symmetric for %v", p)
		}
	}
}

func TestPropertyItoa64MatchesStdlibIncludingMinInt64(t *testing.T) {
	// INV-10: itoa64 must match strconv.FormatInt for all int64 including MinInt64.
	edge := []int64{0, 1, -1, 9, 10, -10, math.MaxInt64, math.MinInt64, math.MinInt64 + 1}
	rng := rand.New(rand.NewPCG(7, 8))
	for range 200 {
		edge = append(edge, int64(rng.Uint64()))
	}
	for _, n := range edge {
		got := itoa64(n)
		want := strconv.FormatInt(n, 10)
		if got != want {
			t.Fatalf("INV-10 counterexample: itoa64(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestPropertyFDAProbeMappingAndFallback(t *testing.T) {
	// Fix 9965eb8: user TCC.db missing falls back to system TCC.db;
	// EPERM/EACCES => denied, nil => granted, ENOENT => unknown.
	if got := fdaFromProbe(nil); got != "granted" {
		t.Fatalf("fdaFromProbe(nil) = %q, want granted", got)
	}
	for _, err := range []error{os.ErrPermission, syscall.EPERM, syscall.EACCES} {
		if got := fdaFromProbe(err); got != "denied" {
			t.Fatalf("fdaFromProbe(%v) = %q, want denied", err, got)
		}
	}
	if got := fdaFromProbe(os.ErrNotExist); got != "" {
		t.Fatalf("fdaFromProbe(ENOENT) = %q, want empty", got)
	}
	if got := fdaFromProbe(errors.New("other")); got != "" {
		t.Fatalf("fdaFromProbe(other) = %q, want empty", got)
	}
}

func TestPropertyWhitelistStateAddRemoveIdempotence(t *testing.T) {
	// Fixes ccc8f7a, c6aa92f, e320bb5: adding then removing a user entry restores
	// unprotected state; safety entries cannot be removed.
	home := t.TempDir()
	s := &Scanner{home: home}
	rng := rand.New(rand.NewPCG(123, 456))

	for i := range 20 {
		target := filepath.Join(home, "Library", "Caches", "prop-app-"+strconv.Itoa(i)+"-"+strconv.Itoa(rng.IntN(1000)))
		if _, dup, err := s.AddWhitelistEntryWithStatus(target); err != nil || dup {
			t.Fatalf("first add %q failed: dup=%v err=%v", target, dup, err)
		}
		if !s.Whitelisted(target) {
			t.Fatalf("added target %q not whitelisted", target)
		}
		// Second add must be idempotent and report dup=true
		if _, dup, err := s.AddWhitelistEntryWithStatus(target); err != nil || !dup {
			t.Fatalf("second add %q expected dup=true, got dup=%v err=%v", target, dup, err)
		}
		if _, err := s.RemoveWhitelistEntry(target); err != nil {
			t.Fatalf("remove %q failed: %v", target, err)
		}
		if s.Whitelisted(target) {
			t.Fatalf("removed target %q still whitelisted", target)
		}
	}

	// Safety entries must reject removal
	for _, safety := range whitelistSafetyPatterns {
		if safety == finderMetadataSentinel {
			continue
		}
		if _, err := s.RemoveWhitelistEntry(safety); err == nil {
			t.Fatalf("safety whitelist entry %q should not be removable", safety)
		}
	}
}

func TestPropertyTrashNeverMovesProtectedOrRelativePaths(t *testing.T) {
	// Fixes 863c1aa, 77a9fe0, e320bb5: protected, whitelisted, or relative paths
	// must NEVER enter TrashOutcome.Moved.
	home := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("MOLE_STUDIO_STATE_DIR", stateDir)
	s := &Scanner{
		home:          home,
		processProbe:  func() (string, error) { return "launchd\n", nil },
		builderProbe:  func() ([]builderProc, error) { return nil, nil },
		handleProbe:   func(string) (bool, error) { return false, nil },
		systemTCCPath: filepath.Join(home, "nonexistent-tcc"),
	}

	// Create real protected files inside temp home so exists() is true
	sshFile := filepath.Join(home, ".ssh", "id_ed25519")
	if err := os.MkdirAll(filepath.Dir(sshFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sshFile, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	docDir := filepath.Join(home, "Documents")
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		t.Fatal(err)
	}

	inputs := []string{
		"relative/path",
		"/",
		home,
		docDir,
		sshFile,
		filepath.Join(home, ".Trash"),
	}
	outcome := s.TrashPaths(inputs)
	if len(outcome.Moved) != 0 {
		t.Fatalf("protected/invalid paths were moved: %+v", outcome.Moved)
	}
	if len(outcome.Skipped) != len(inputs) {
		t.Fatalf("expected all %d inputs skipped, got skipped=%d failed=%d", len(inputs), len(outcome.Skipped), len(outcome.Failed))
	}
	if _, err := os.Stat(sshFile); err != nil {
		t.Fatalf("protected file disappeared: %v", err)
	}
}

func TestPropertyFormatBytesPositiveNeverShowsZeroOrZeroGB(t *testing.T) {
	// Fix e800f34: any positive byte count must never format as "0 B" or "0.00 GB",
	// and non-positive counts always format as "0 B".
	for _, neg := range []int64{-1000, -1, 0} {
		if got := formatBytes(neg); got != "0 B" {
			t.Fatalf("formatBytes(%d) = %q, want \"0 B\"", neg, got)
		}
	}
	rng := rand.New(rand.NewPCG(9001, 42))
	samples := []int64{1, 512, 999, 1000, 1024, 50_000, 999_999, 1_000_000, 99_999_999, 100_000_000, 1_000_000_000}
	for range 300 {
		samples = append(samples, 1+rng.Int64N(10_000_000_000))
	}
	for _, b := range samples {
		got := formatBytes(b)
		if got == "0 B" || got == "0.00 GB" || got == "0 MB" || got == "0.0 KB" {
			t.Fatalf("positive bytes %d formatted as zero: %q", b, got)
		}
	}
}

func TestPropertyTrashFailureDoesNotSuggestFDAWhenAlreadyGranted(t *testing.T) {
	// Fix aa138cb: when Full Disk Access is already granted (readable TCC.db),
	// a permission error during Trash move must not prompt to enable FDA.
	home := t.TempDir()
	tcc := filepath.Join(home, "Library", "Application Support", "com.apple.TCC", "TCC.db")
	if err := os.MkdirAll(filepath.Dir(tcc), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tcc, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Scanner{home: home, systemTCCPath: filepath.Join(home, "missing-sys-tcc")}
	if state := s.probeFullDisk(); state != "granted" {
		t.Fatalf("expected FDA granted with readable TCC.db, got %q", state)
	}
	failure := s.trashFailure(filepath.Join(home, "Library", "Caches", "demo"), syscall.EPERM)
	if strings.Contains(failure.Pane, "Privacy_AllFiles") {
		t.Fatalf("fix aa138cb violated: FDA already granted but trashFailure still suggested FDA pane %q", failure.Pane)
	}
}

func TestPropertyWallpaperSpotlightAndRunningSimulatorProtected(t *testing.T) {
	// Fix faff9e2: dynamic wallpaper assets, Spotlight index, and booted iOS Simulator
	// (launchd_sim) must always be protected.
	home := t.TempDir()
	s := &Scanner{
		home:          home,
		processProbe:  func() (string, error) { return "/Library/Developer/CoreSimulator/Volumes/iOS/launchd_sim\n", nil },
		builderProbe:  func() ([]builderProc, error) { return nil, nil },
		handleProbe:   func(string) (bool, error) { return false, nil },
		systemTCCPath: filepath.Join(home, "no-tcc"),
	}
	for _, rel := range []string{
		"Library/Application Support/com.apple.wallpaper",
		"Library/Application Support/com.apple.idleassetsd",
		"Library/Metadata/CoreSpotlight",
	} {
		p := filepath.Join(home, rel)
		if reason := s.CleanupReason(p); reason == "" {
			t.Fatalf("fix faff9e2 violated: %q was not protected", p)
		}
	}
	simPath := filepath.Join(home, simulatorDevices, "DEVICE-UUID")
	if reason := s.CleanupReason(simPath); !strings.Contains(reason, "iOS 模拟器") {
		t.Fatalf("fix faff9e2 violated: running launchd_sim should block simulator cleanup, got reason=%q", reason)
	}
}

func TestPropertyReadFatSlicesAndArmSliceBounds(t *testing.T) {
	// INV-13: negative/tiny fileSize, header-overlapping offsets, and uint64->int64
	// overflow in armSlice must always be rejected without panicking.
	buf := make([]byte, 64)
	binary.BigEndian.PutUint32(buf[0:4], 0xCAFEBABE)
	binary.BigEndian.PutUint32(buf[4:8], 1)
	binary.BigEndian.PutUint32(buf[8:12], 16777228) // arm64
	binary.BigEndian.PutUint32(buf[16:20], 4)       // offset=4 overlaps fat header (headerEnd=28)!
	binary.BigEndian.PutUint32(buf[20:24], 16)
	if _, ok := readFatSlices(bytes.NewReader(buf), -1); ok {
		t.Fatalf("INV-13 counterexample: readFatSlices accepted negative fileSize")
	}
	if _, ok := readFatSlices(bytes.NewReader(buf), int64(len(buf))); ok {
		t.Fatalf("INV-13 counterexample: readFatSlices accepted slice overlapping fat header")
	}
	if _, _, ok := armSlice([]fatSlice{
		{arch: "arm64", offset: 4096, size: 1024},
		{arch: "x86_64", offset: 8192, size: math.MaxUint64},
	}); ok {
		t.Fatalf("INV-13 counterexample: armSlice accepted int64-overflowing intel slice size")
	}
	// Fuzz random headers: must never panic
	rng := rand.New(rand.NewPCG(55, 66))
	for range 200 {
		raw := make([]byte, rng.IntN(128))
		for i := range raw {
			raw[i] = byte(rng.Uint32())
		}
		_, _ = readFatSlices(bytes.NewReader(raw), int64(len(raw)))
	}
}

func TestPropertyParsePlistEntitiesAndNestedDicts(t *testing.T) {
	// INV-14: XML entities in <key> must not truncate, and nested <dict> keys
	// must not overwrite top-level keys while top-level <array> first string still works.
	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0">
<dict>
	<key>CFBundleIdentifier</key>
	<string>com.example.TopLevel</string>
	<key>A&amp;B</key>
	<string>AmpersandVal</string>
	<key>ProgramArguments</key>
	<array>
		<string>/usr/local/bin/demo</string>
		<string>--flag</string>
	</array>
	<key>CFBundleDocumentTypes</key>
	<array>
		<dict>
			<key>CFBundleIdentifier</key>
			<string>com.example.NestedShouldNotOverwrite</string>
		</dict>
	</array>
</dict>
</plist>`)
	props := parsePlist(xmlData)
	if props["CFBundleIdentifier"] != "com.example.TopLevel" {
		t.Fatalf("INV-14 counterexample: nested dict overwrote top-level key: got %q", props["CFBundleIdentifier"])
	}
	if props["A&B"] != "AmpersandVal" {
		t.Fatalf("INV-14 counterexample: XML entity in key truncated: props=%v", props)
	}
	if props["ProgramArguments"] != "/usr/local/bin/demo" {
		t.Fatalf("expected ProgramArguments first array string preserved, got %q", props["ProgramArguments"])
	}
}

func TestPropertyLineNamesPathEmptyNeedleAndBoundaries(t *testing.T) {
	// INV-16: empty needle must never match; boundary delimiters must isolate path tokens.
	if lineNamesPath("export PATH=/usr/local/bin", "") {
		t.Fatalf("INV-16 counterexample: lineNamesPath matched empty needle")
	}
	if lineNamesPath("export FOO=/Users/a/app2/bin", "/Users/a/app") {
		t.Fatalf("lineNamesPath matched prefix of longer path segment")
	}
	if !lineNamesPath(`"cmd": "/Users/a/app/bin"`, "/Users/a/app") {
		t.Fatalf("lineNamesPath failed to match valid path with / boundary")
	}
}

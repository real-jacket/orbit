package scanner

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestV178SafetyHardProtectionsAndRuleNarrowing(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// Visual Intelligence, mediaanalysisd, SiriEntityCache, Suggestions, daemons, tool stores, Dew Accounts, Grok, OMZ completions, Homebrew api.
	protectedRel := []string{
		"Library/Suggestions/entities.db",
		"Library/Containers/com.apple.mediaanalysisd/Data/Library/Caches/cache.bin",
		"Library/Containers/com.apple.mediaanalysisd/Data/tmp/work.tmp",
		"Library/Caches/SiriEntityCache/index",
		"Library/Caches/com.apple.visualintelligence.models/ocr.bin",
		"Library/Caches/Homebrew/api/formula_names.txt",
		"Library/Caches/cua-driver/state.db",
		"Library/Caches/docker-secrets-engine/state",
		"Library/Caches/org.zellij-contributors.zellij/permissions.kdl",
		"Library/Caches/Coursier/arc/jdk",
		"Library/Caches/pdm/packages/pkg",
		"Library/Caches/pdm/plugins/plugin",
		"Library/Caches/mbx/shims",
		"Library/Caches/Dew/Accounts/session.db",
		"Library/Caches/ms-playwright-go/chromium",
		".oh-my-zsh/cache/completions/_brew",
		".grok/sessions/s1.json",
		"Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.com.apple.systemsettings.sfl3",
	}
	for _, rel := range protectedRel {
		p := filepath.Join(home, rel)
		writeFile(t, p, "data")
		if reason := s.cleanupReason(p, true); reason == "" {
			t.Errorf("expected protected reason for %s", rel)
		}
	}

	// Ensure Suggestions, mediaanalysisd, and .wget-hsts are no longer offered by moleGroups.
	writeFile(t, filepath.Join(home, ".wget-hsts"), "hsts")
	writeFile(t, filepath.Join(home, ".kube/cache/discovery/api"), "d")
	writeFile(t, filepath.Join(home, ".kube/cache/http/req"), "h")
	writeFile(t, filepath.Join(home, ".kube/cache/kubelogin/token"), "secret")
	writeFile(t, filepath.Join(home, ".sonar/cache/a"), "c")
	writeFile(t, filepath.Join(home, ".sonar/ssl/truststore.p12"), "cert")
	writeFile(t, filepath.Join(home, ".oh-my-zsh/cache/completions/_git"), "comp")
	writeFile(t, filepath.Join(home, ".oh-my-zsh/cache/zcompdump"), "dump")
	writeFile(t, filepath.Join(home, "Library/Caches/pdm/wheels/a.whl"), "w")

	groups := s.scanCleanGroups()
	hasPath := func(suffix string) bool {
		for _, g := range groups {
			subs, _ := g["subpaths"].([]map[string]any)
			for _, sub := range subs {
				if p, _ := sub["path"].(string); strings.HasSuffix(p, suffix) {
					return true
				}
			}
		}
		return false
	}
	for _, forbidden := range []string{".wget-hsts", "kubelogin", ".sonar/ssl", "Library/Suggestions", "com.apple.mediaanalysisd", ".oh-my-zsh/cache/completions"} {
		if hasPath(forbidden) {
			t.Errorf("forbidden path %q must not appear in clean groups", forbidden)
		}
	}
	for _, expected := range []string{".kube/cache/discovery", ".kube/cache/http", ".sonar/cache", ".oh-my-zsh/cache/zcompdump", "Library/Caches/pdm/wheels"} {
		if !hasPath(expected) {
			t.Errorf("expected narrowed safe path %q in clean groups", expected)
		}
	}
}

func TestV177UserCacheSocketAndRelocatedToolHomeProtection(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// Keep socket path short (macOS sun_path <= 104 bytes).
	sockDir := filepath.Join(home, "Library/Caches/sock-daemon/sub")
	if err := os.MkdirAll(sockDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sockPath := filepath.Join(sockDir, "a.sock")
	if len(sockPath) < 100 {
		ln, err := net.Listen("unix", sockPath)
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		if reason := s.cleanupReason(filepath.Join(home, "Library/Caches/sock-daemon"), true); !strings.Contains(reason, "套接字") {
			t.Fatalf("expected socket protection reason, got %q", reason)
		}
	}

	// Relocated CARGO_HOME under ~/Library/Caches must be protected.
	relocated := filepath.Join(home, "Library/Caches/my-cargo")
	writeFile(t, filepath.Join(relocated, "bin/cargo"), "bin")
	t.Setenv("CARGO_HOME", relocated)
	if reason := s.cleanupReason(relocated, true); !strings.Contains(reason, "CARGO_HOME") {
		t.Fatalf("expected CARGO_HOME protection, got %q", reason)
	}
}

func TestV177WhitelistDSStoreGlobParentChildCaseClassAndAtomicWrite(t *testing.T) {
	home := fixtureHome(t)
	wlPath := WhitelistPath(home)
	if err := os.MkdirAll(filepath.Dir(wlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	// Create a symlink whitelist target with 0o600 perms to verify atomic symlink-preserving writes.
	realWL := filepath.Join(home, "real-whitelist")
	initial := "# mole_whitelist_format=2\nFINDER_METADATA\nDS_STORE\n~/Library/Caches/ms-playwright*\n~/Projects/*/keep\n~/Code/[!A-Z]*\n"
	if err := os.WriteFile(realWL, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(realWL, wlPath); err != nil {
		t.Fatal(err)
	}

	wl := LoadWhitelist(home)
	if len(wl.Warnings) != 0 {
		t.Fatalf("DS_STORE and valid patterns should produce no warnings, got %v", wl.Warnings)
	}
	if !wl.ProtectsFinderMetadata() {
		t.Fatal("expected ProtectsFinderMetadata to be true")
	}
	for _, u := range wl.UserspacePatterns() {
		if u == dsStoreSentinel || u == finderMetadataSentinel {
			t.Fatalf("sentinel %q leaked into UserspacePatterns", u)
		}
	}
	// Legacy ms-playwright* should narrow to ms-playwright on load, while PDM safety patterns are merged.
	if wl.Protects(filepath.Join(home, "Library/Caches/ms-playwright-mcp/mcp-1/Default/Cache")) {
		t.Fatal("narrowed ms-playwright default should not block ms-playwright-mcp cache leaf via whitelist")
	}
	if !wl.Protects(filepath.Join(home, "Library/Caches/pdm/packages/pkg-a")) {
		t.Fatal("safety whitelist must protect pdm/packages*")
	}

	// Glob parent & descendant protection: ~/Projects/*/keep
	if p, ok := wl.Protection(filepath.Join(home, "Projects/alpha/keep")); !ok || p.Descendant {
		t.Fatalf("expected direct match on Projects/alpha/keep, got (%+v, %v)", p, ok)
	}
	if p, ok := wl.Protection(filepath.Join(home, "Projects/alpha/keep/nested/file")); !ok || p.Descendant {
		t.Fatalf("expected descendant match under Projects/alpha/keep, got (%+v, %v)", p, ok)
	}
	if p, ok := wl.Protection(filepath.Join(home, "Projects/alpha")); !ok || !p.Descendant {
		t.Fatalf("expected ancestor protection (Descendant=true) on Projects/alpha, got (%+v, %v)", p, ok)
	}

	// Character class segment preserves exact case: ~/Code/[!A-Z]*
	if !wl.Protects(filepath.Join(home, "code/lower")) {
		t.Fatal("expected folded prefix + lowercase segment to match ~/Code/[!A-Z]*")
	}
	if wl.Protects(filepath.Join(home, "code/Upper")) {
		t.Fatal("expected [!A-Z]* NOT to match Upper")
	}

	// Atomic write through symlink preserves symlink, DS_STORE, and 0o600 mode.
	s := policyScanner(home)
	if _, _, err := s.AddWhitelistEntryWithStatus("~/KeepMe"); err != nil {
		t.Fatalf("AddWhitelistEntryWithStatus failed: %v", err)
	}
	if info, err := os.Lstat(wlPath); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("whitelist symlink should be preserved after atomic write")
	}
	if info, err := os.Stat(realWL); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("whitelist mode should remain 0600, got %v (%v)", info.Mode().Perm(), err)
	}
	saved, _ := os.ReadFile(realWL)
	if !strings.Contains(string(saved), "DS_STORE") || !strings.Contains(string(saved), filepath.Join(home, "KeepMe")) {
		t.Fatalf("expected DS_STORE and KeepMe in saved whitelist, got:\n%s", string(saved))
	}
	// CleanWhitelistWarnings must not drop DS_STORE.
	if _, removed, err := s.CleanWhitelistWarnings(); err != nil || removed != 0 {
		t.Fatalf("CleanWhitelistWarnings must keep DS_STORE, removed=%d err=%v", removed, err)
	}
}

func TestV177PlaywrightMCPNestedSingletonSWDomainsAndProcessGuards(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// 1. Playwright MCP idle leaf cleanable, running --user-data-dir= blocked, Default root stays protected.
	mcpProfile := filepath.Join(home, "Library/Caches/ms-playwright-mcp/mcp-chrome")
	mcpCache := filepath.Join(mcpProfile, "Default/Cache")
	writeFile(t, filepath.Join(mcpCache, "f"), "bytes")
	if reason := s.cleanupReason(filepath.Join(mcpProfile, "Default"), true); reason == "" {
		t.Fatal("Playwright MCP Default root must stay protected")
	}
	if reason := s.cleanupReason(mcpCache, true); reason != "" {
		t.Fatalf("idle Playwright MCP cache leaf should be cleanable, got %q", reason)
	}
	s.processProbe = func() (string, error) {
		return "/Applications/Chrome.app/Contents/MacOS/Chrome --user-data-dir=" + mcpProfile + " --headless\n", nil
	}
	if reason := s.cleanupReason(mcpCache, true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("active Playwright MCP profile must be protected, got %q", reason)
	}
	s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }

	// 2. Nested 2-level SingletonLock (Dia/User Data) & BraveSoftware cache mirror SingletonLock.
	diaUserData := filepath.Join(home, "Library/Application Support/Dia/User Data")
	diaLeaf := filepath.Join(diaUserData, "Default/GPUCache")
	writeFile(t, filepath.Join(diaLeaf, "data"), "x")
	if err := os.Symlink(fmt.Sprintf("host-%d", os.Getpid()), filepath.Join(diaUserData, "SingletonLock")); err != nil {
		t.Fatal(err)
	}
	if reason := s.cleanupReason(diaLeaf, true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("2-level nested SingletonLock must protect Dia cache, got %q", reason)
	}

	braveSupport := filepath.Join(home, "Library/Application Support/BraveSoftware/Brave-Browser")
	braveCache := filepath.Join(home, "Library/Caches/BraveSoftware/Brave-Browser")
	writeFile(t, filepath.Join(braveSupport, "Default/Preferences"), "{}")
	writeFile(t, filepath.Join(braveCache, "Cache/f"), "x")
	if err := os.Symlink(fmt.Sprintf("host-%d", os.Getpid()), filepath.Join(braveSupport, "SingletonLock")); err != nil {
		t.Fatal(err)
	}
	if reason := s.cleanupReason(filepath.Join(home, "Library/Caches/BraveSoftware"), false); !strings.Contains(reason, "正在运行") {
		t.Fatalf("BraveSoftware cache mirror SingletonLock must protect cache, got %q", reason)
	}

	// 3. Service Worker index.txt protected domain vs cleanable domain.
	swBase := filepath.Join(home, "Library/Application Support/Google/Chrome/Default/Service Worker/CacheStorage")
	protOrigin := filepath.Join(swBase, "origin-gh/cache-1")
	safeOrigin := filepath.Join(swBase, "origin-blog/cache-2")
	writeFile(t, filepath.Join(swBase, "origin-gh/index.txt"), "https://github.com/my-repo\n")
	writeFile(t, filepath.Join(protOrigin, "data"), "123")
	writeFile(t, filepath.Join(swBase, "origin-blog/index.txt"), "https://example.org/\n")
	writeFile(t, filepath.Join(safeOrigin, "data"), "123")
	if reason := s.cleanupReason(protOrigin, true); reason == "" {
		t.Fatal("github.com Service Worker cache must be protected")
	}
	if reason := s.cleanupReason(safeOrigin, true); reason != "" {
		t.Fatalf("example.org Service Worker cache should be cleanable, got %q", reason)
	}

	// 4. Rustup & Corepack & TypeScript active process guards.
	rustupDL := filepath.Join(home, ".rustup/downloads")
	writeFile(t, filepath.Join(rustupDL, "pkg"), "x")
	s.processProbe = func() (string, error) { return "/Users/me/.cargo/bin/rustup\n", nil }
	if reason := s.cleanupReason(rustupDL, true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("rustup running must protect .rustup/downloads, got %q", reason)
	}
	s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
	tsCache := filepath.Join(home, ".cache/typescript")
	writeFile(t, filepath.Join(tsCache, "types"), "x")
	s.builderProbe = func() ([]builderProc, error) {
		return []builderProc{{pid: 99, args: "node /usr/local/lib/node_modules/typescript/lib/tsserver.js"}}, nil
	}
	if reason := s.cleanupReason(tsCache, true); !strings.Contains(reason, "正在运行") {
		t.Fatalf("tsserver running must protect .cache/typescript, got %q", reason)
	}
}

func TestV177PurgeGuardsAndLaunchAgentProtection(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// 1. Bare CACHEDIR.TAG (restic/borg) must NOT prove build output; cargo CACHEDIR.TAG does.
	bareDir := filepath.Join(home, "Code/my-vm-backups")
	writeFile(t, filepath.Join(bareDir, "CACHEDIR.TAG"), cacheDirTagSig+"\n# backup exclusion\n")
	if cacheDirTagProvesBuildOutput(bareDir) {
		t.Fatal("bare CACHEDIR.TAG must not prove build output")
	}
	cargoDir := filepath.Join(home, "Code/custom-target")
	writeFile(t, filepath.Join(cargoDir, "CACHEDIR.TAG"), cacheDirTagSig+"\n# This file is a cache directory tag created by cargo.\n")
	if !cacheDirTagProvesBuildOutput(cargoDir) {
		t.Fatal("cargo CACHEDIR.TAG should prove build output")
	}

	// 2. Source project named "build" with top-level go.mod must be protected.
	srcBuild := filepath.Join(home, "Code/build")
	writeFile(t, filepath.Join(srcBuild, "go.mod"), "module example.com/build\n")
	c := artifactCandidate{path: srcBuild, name: "build"}
	guardArtifactAtPriority(&c, time.Now().Add(2*time.Second))
	if c.protect == "" {
		t.Fatal("source project named build with top-level go.mod must be protected")
	}

	// 3. Sync folders and CloudStorage symlinks are excluded from suggestedPurgeRoots.
	writeFile(t, filepath.Join(home, "Dropbox/app/package.json"), "{}")
	writeFile(t, filepath.Join(home, "坚果云/app/go.mod"), "module x\n")
	writeFile(t, filepath.Join(home, "Workspace/app/go.mod"), "module y\n")
	suggested := s.suggestedPurgeRoots(nil)
	for _, p := range suggested {
		if strings.Contains(p, "Dropbox") || strings.Contains(p, "坚果云") {
			t.Fatalf("sync folder %q must not be suggested", p)
		}
	}

	// 4. LaunchAgent referencing project protects its runtime artifacts.
	proj := filepath.Join(home, "Code/daemon-svc")
	writeFile(t, filepath.Join(proj, "package.json"), "{}")
	nm := filepath.Join(proj, "node_modules")
	writeFile(t, filepath.Join(nm, "pkg/index.js"), "x")
	agentPlist := filepath.Join(home, "Library/LaunchAgents/com.example.daemon.plist")
	writeFile(t, agentPlist, fmt.Sprintf(`{"ProgramArguments":["/usr/local/bin/node","%s/index.js"],"WorkingDirectory":"%s"}`, proj, proj))
	s.optimizeRun = func(_ context.Context, _, name string, args ...string) (string, error) {
		if filepath.Base(name) == "plutil" {
			b, err := os.ReadFile(args[len(args)-1])
			return string(b), err
		}
		return "", nil
	}
	if reason := s.launchAgentArtifactReason(nm); reason == "" {
		t.Fatal("node_modules of LaunchAgent-referenced project must be protected")
	}
	if reason := s.cleanupReason(nm, true); reason == "" {
		t.Fatal("live cleanupReason must enforce LaunchAgent protection")
	}

	// 5. .DS_Store does not bump fastDirectorySize.modified.
	oldDir := filepath.Join(home, "Code/old-proj/dist")
	oldFile := filepath.Join(oldDir, "bundle.js")
	writeFile(t, oldFile, "old")
	oldTime := time.Now().Add(-60 * 24 * time.Hour)
	_ = os.Chtimes(oldFile, oldTime, oldTime)
	writeFile(t, filepath.Join(oldDir, ".DS_Store"), "finder")
	sz := s.fastDirectorySize(oldDir, 0)
	if sz.modified > oldTime.Unix()+5 {
		t.Fatalf(".DS_Store must not advance directory modified time: got %d vs old %d", sz.modified, oldTime.Unix())
	}
}

func TestV178UninstallBoundaryHoldbackSymlinkDedupAndSystemExtensions(t *testing.T) {
	home := fixtureHome(t)
	appDir := filepath.Join(home, "Apps")
	s := policyScanner(home)
	s.appDirs = []string{appDir}

	// 1. Sibling hyphenated app com.foo.app-pro must not be claimed by com.foo.app.
	makeApp := func(name, id string) string {
		p := filepath.Join(appDir, name+".app")
		writeFile(t, filepath.Join(p, "Contents/Info.plist"),
			fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>%s</string><key>CFBundleName</key><string>%s</string></dict></plist>`, id, name))
		return p
	}
	realApp := makeApp("Foo", "com.foo.app")
	_ = makeApp("FooPro", "com.foo.app-pro")
	writeFile(t, filepath.Join(home, "Library/Application Support/com.foo.app-pro/db"), "pro")
	writeFile(t, filepath.Join(home, "Library/Caches/com.foo.app-pro/c"), "pro")
	writeFile(t, filepath.Join(home, "Library/Caches/com.foo.app/c"), "base")
	// Add a symlink to Foo.app inside the same appDir; it must be deduplicated.
	if err := os.Symlink(realApp, filepath.Join(appDir, "FooAlias.app")); err != nil {
		t.Fatal(err)
	}
	// Helium browser with WebKit/HTTPStorages holdback.
	_ = makeApp("Helium", "net.imput.helium")
	writeFile(t, filepath.Join(home, "Library/WebKit/net.imput.helium/data"), "browser")
	// Bitdefender VPN official uninstaller vs App Store iOS VPN.
	_ = makeApp("Bitdefender VPN", "com.bitdefender.vpn")
	_ = makeApp("Bitdefender Mobile", "com.bitdefender.iosvpn")

	apps := s.scanInstalledApps(appDir)
	fooCount := 0
	for _, row := range apps {
		id, _ := row["bundleId"].(string)
		switch id {
		case "com.foo.app":
			fooCount++
			for _, sub := range row["subpaths"].([]map[string]any) {
				p, _ := sub["path"].(string)
				if strings.Contains(p, "com.foo.app-pro") {
					t.Errorf("com.foo.app must not claim com.foo.app-pro path %s", p)
				}
			}
		case "net.imput.helium":
			for _, sub := range row["subpaths"].([]map[string]any) {
				p, _ := sub["path"].(string)
				if strings.Contains(p, "WebKit/net.imput.helium") {
					if sub["kind"] != "config" || sub["holdback"] != true || sub["checked"] != false {
						t.Errorf("Helium WebKit must be unchecked holdback config, got %+v", sub)
					}
				}
			}
		case "com.bitdefender.vpn":
			sub0 := row["subpaths"].([]map[string]any)[0]
			if sub0["tier"] != "protected" {
				t.Errorf("Bitdefender VPN must be protected by official uninstaller rule, got %+v", sub0)
			}
		case "com.bitdefender.iosvpn":
			sub0 := row["subpaths"].([]map[string]any)[0]
			if sub0["tier"] == "protected" {
				t.Errorf("App Store com.bitdefender.iosvpn must not be blocked by official uninstaller rule")
			}
		}
	}
	if fooCount != 1 {
		t.Fatalf("symlinked FooAlias.app should be deduplicated, got fooCount=%d", fooCount)
	}

	// 2. Read-only system extension detection.
	extRoot := filepath.Join(home, "SysExt")
	extBundle := filepath.Join(extRoot, "UUID-1/com.vendor.driver.dext")
	if err := os.MkdirAll(extBundle, 0o755); err != nil {
		t.Fatal(err)
	}
	found := findRemainingSystemExtensions("com.vendor.driver", extRoot)
	if len(found) != 1 || found[0] != extBundle {
		t.Fatalf("expected system extension %s, got %v", extBundle, found)
	}

	// 3. Office licensing helper V3/V10+ regex.
	if !officeLicensingHelperPattern.MatchString("com.microsoft.office.licensingv2.helper") ||
		!officeLicensingHelperPattern.MatchString("com.microsoft.office.licensingv3.helper") ||
		!officeLicensingHelperPattern.MatchString("com.microsoft.office.licensingv10.helper") {
		t.Fatal("officeLicensingHelperPattern must match V2, V3 and V10+")
	}
}

func TestV178OptimizeStrictPlutilExit1BisectAndProtectedSharedFileLists(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// 1. Strict exit code 1: exit status 2 or 127 must NOT condemn files and must report lintFailed.
	p1 := filepath.Join(home, "Library/Preferences/com.example.ok.plist")
	writeFile(t, p1, "<plist/>")
	s.optimizeRun = func(_ context.Context, _, _ string, _ ...string) (string, error) {
		return "", errors.New("exit status 127: command not found")
	}
	diag := diagBrokenPrefs(s, context.Background())
	if diag.status != OptimizeUnavailable {
		t.Fatalf("exit 127 must return OptimizeUnavailable, got %+v", diag)
	}
	rcpt, _ := runBrokenPrefs(s, context.Background())
	if rcpt.Outcome != OutcomeFailed {
		t.Fatalf("exit 127 must return OutcomeFailed, got %+v", rcpt)
	}

	// 2. Bisect efficiency: 1 broken file in 128 files should take <= 20 plutil calls.
	var files []string
	for i := 0; i < 128; i++ {
		f := filepath.Join(home, fmt.Sprintf("Library/Preferences/com.example.p%03d.plist", i))
		body := "<plist/>"
		if i == 77 {
			body = "BROKEN"
		}
		writeFile(t, f, body)
		files = append(files, f)
	}
	calls := 0
	s.optimizeRun = func(_ context.Context, _, _ string, args ...string) (string, error) {
		calls++
		for _, a := range args[1:] {
			if b, err := os.ReadFile(a); err == nil && strings.Contains(string(b), "BROKEN") {
				return "", errors.New("exit status 1: corrupt")
			}
		}
		return "", nil
	}
	broken, partial, failed := s.lintPlistsChecked(context.Background(), files)
	if len(broken) != 1 || partial || failed {
		t.Fatalf("expected 1 broken file via bisect, got broken=%d partial=%v failed=%v", len(broken), partial, failed)
	}
	if calls > 20 {
		t.Fatalf("bisect should take <= 20 plutil calls for 128 files, got %d", calls)
	}

	// 3. Shared file list: skips com.apple.LSSharedFileList.ApplicationRecentDocuments and refuses to report healthy when protected sfl is corrupt.
	sflDir := filepath.Join(home, "Library/Application Support/com.apple.sharedfilelist")
	recentSfl := filepath.Join(sflDir, "com.apple.LSSharedFileList.ApplicationRecentDocuments/app.sfl3")
	protSfl := filepath.Join(sflDir, "com.apple.LSSharedFileList.com.apple.systemsettings.sfl3")
	writeFile(t, recentSfl, "BROKEN")
	writeFile(t, protSfl, "BROKEN")
	sfDiag := diagSharedFileLists(s, context.Background())
	if sfDiag.status != OptimizeUnavailable {
		t.Fatalf("corrupt protected sfl must not report healthy, got %+v", sfDiag)
	}
	sfRcpt, _ := runSharedFileLists(s, context.Background())
	if sfRcpt.Outcome != OutcomeFailed || len(sfRcpt.Failed) != 1 {
		t.Fatalf("corrupt protected sfl must fail rather than report unchanged, got %+v", sfRcpt)
	}
	if _, err := os.Stat(protSfl); err != nil {
		t.Fatal("protected corrupt sfl must remain on disk untouched")
	}
}

func TestV178AdversarialReviewRegressions(t *testing.T) {
	home := fixtureHome(t)
	s := policyScanner(home)

	// 1. Non-ASCII uppercase glob segment matches consistently on Darwin.
	wl := Whitelist{Patterns: []string{filepath.Join(home, "Über/*")}}
	if !wl.Protects(filepath.Join(home, "Über/secret.txt")) || !wl.Protects(filepath.Join(home, "über/secret.txt")) {
		t.Fatal("non-ASCII uppercase glob segment must protect matching paths")
	}

	// 2. Legacy ms-playwright* can be cleanly removed via RemoveWhitelistEntry.
	wlPath := WhitelistPath(home)
	writeFile(t, wlPath, "~/Library/Caches/ms-playwright*\n~/KeepOther\n")
	if _, err := s.RemoveWhitelistEntry(filepath.Join(home, "Library/Caches/ms-playwright")); err != nil {
		t.Fatalf("RemoveWhitelistEntry failed: %v", err)
	}
	after, _ := os.ReadFile(wlPath)
	if strings.Contains(string(after), "ms-playwright") {
		t.Fatalf("legacy ms-playwright* line should have been removed, got:\n%s", string(after))
	}

	// 3. Circular symlink whitelist fails closed instead of overwriting the symlink.
	loopHome := fixtureHome(t)
	loopWL := WhitelistPath(loopHome)
	if err := os.MkdirAll(filepath.Dir(loopWL), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(loopWL, loopWL); err != nil {
		t.Fatal(err)
	}
	if err := writeWhitelistAtomic(loopWL, []byte("~/x\n")); err == nil {
		t.Fatal("circular symlink whitelist must return error")
	}
	if info, err := os.Lstat(loopWL); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatal("circular symlink must not be overwritten")
	}

	// 4. XML LaunchAgent plist with <date>, <data>, and non-string EnvironmentVariables still protects artifacts.
	proj := filepath.Join(home, "Code/xml-agent-proj")
	writeFile(t, filepath.Join(proj, "package.json"), "{}")
	nm := filepath.Join(proj, "node_modules")
	writeFile(t, filepath.Join(nm, "a/index.js"), "x")
	xmlPlist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
  <key>Label</key><string>com.example.xmlagent</string>
  <key>CreatedAt</key><date>2026-12-01T00:00:00Z</date>
  <key>Opaque</key><data>AQID</data>
  <key>ProgramArguments</key><array><string>/usr/local/bin/node</string><string>%s/server.js</string></array>
  <key>EnvironmentVariables</key><dict><key>DEBUG</key><true/><key>PORT</key><integer>3000</integer><key>NODE_PATH</key><string>%s</string></dict>
</dict></plist>`, proj, nm)
	writeFile(t, filepath.Join(home, "Library/LaunchAgents/com.example.xmlagent.plist"), xmlPlist)
	if reason := s.launchAgentArtifactReason(nm); reason == "" {
		t.Fatal("XML LaunchAgent with <date>/<data>/<integer>/<true/> must still protect referenced node_modules")
	}

	// 5. com.apple.sharedfilelist parent directory is protected from whole-folder removal.
	sflParent := filepath.Join(home, "Library/Application Support/com.apple.sharedfilelist")
	if p, ok := builtinCleanupProtection(sflParent, home, nil); !ok || !p.Descendant {
		t.Fatalf("com.apple.sharedfilelist parent must have Descendant protection, got (%+v, %v)", p, ok)
	}

	// 6. Service Worker CacheStorage root and <origin> dir are protected when a protected domain exists inside.
	swStorage := filepath.Join(home, "Library/Application Support/Google/Chrome/Default/Service Worker/CacheStorage")
	ghOrigin := filepath.Join(swStorage, "origin-gh")
	writeFile(t, filepath.Join(ghOrigin, "index.txt"), "https://github.com/\n")
	if reason := s.cleanupReason(swStorage, true); reason == "" {
		t.Fatal("CacheStorage root containing github.com origin must be protected")
	}
	if reason := s.cleanupReason(ghOrigin, true); reason == "" {
		t.Fatal("CacheStorage/<origin> containing github.com must be protected")
	}

	// 7. userDataDirRunning handles trailing slash and multiple matches on one command line.
	mcpDir := filepath.Join(home, "Library/Caches/ms-playwright-mcp/mcp-chrome")
	s.processProbe = func() (string, error) {
		return fmt.Sprintf("chrome --other=--user-data-dir=%s-2 --user-data-dir=%s/\n", mcpDir, mcpDir), nil
	}
	if running, known := s.userDataDirRunning(mcpDir, true); !known || !running {
		t.Fatalf("expected userDataDirRunning to match second arg with trailing slash, got running=%v known=%v", running, known)
	}

	// 8. officialUninstallerVendor blocks TrashPaths move boundary on the .app bundle.
	bdApp := filepath.Join(home, "Apps/Bitdefender VPN.app")
	writeFile(t, filepath.Join(bdApp, "Contents/Info.plist"),
		`<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>com.bitdefender.vpn</string><key>CFBundleName</key><string>Bitdefender VPN</string></dict></plist>`)
	s.processProbe = func() (string, error) { return "/sbin/launchd\n", nil }
	if reason := s.cleanupReason(bdApp, true); !strings.Contains(reason, "Bitdefender") {
		t.Fatalf("expected officialUninstallerVendor protection at move boundary, got %q", reason)
	}

	// 9. AI version shows concrete launcher path when installed, and unlocks to review once launcher & app are gone.
	appDir := filepath.Join(home, "EmptyApps")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	vs := &Scanner{
		home:         home,
		appDirs:      []string{appDir},
		processProbe: func() (string, error) { return "/sbin/launchd\n", nil },
		handleProbe:  func(string) (bool, error) { return false, nil },
	}
	verPath := fixtureDir(t, home, ".local/share/cursor-agent/versions/2025.09.18-7ae6800", 4096)
	writeFile(t, filepath.Join(verPath, "cursor-agent"), "bin")
	launcherPath := filepath.Join(home, ".local/bin/cursor-agent")
	if err := os.MkdirAll(filepath.Dir(launcherPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(verPath, "cursor-agent"), launcherPath); err != nil {
		t.Fatal(err)
	}
	if reason := vs.cleanupReason(verPath, true); !strings.Contains(reason, "~/.local/bin/cursor-agent") {
		t.Fatalf("active version protection must name concrete launcher path, got %q", reason)
	}
	if err := os.Remove(launcherPath); err != nil {
		t.Fatal(err)
	}
	if reason := vs.cleanupReason(verPath, true); reason != "" {
		t.Fatalf("uninstalled cursor-agent version should be cleanable after launcher removal, got %q", reason)
	}
	rows := rowsByID(vs.scanAIVersions(&catalogClaims{}))
	row := rows["ai_version:"+verPath]
	if row == nil || row["tier"] != "review" || row["uninstalled"] != true {
		t.Fatalf("expected uninstalled cursor-agent version as review row, got %+v", row)
	}
}

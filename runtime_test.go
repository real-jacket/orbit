package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func TestRuntimeIdentityDoesNotPresentGoRunAsAnApp(t *testing.T) {
	executable := "/tmp/go-build123/b001/exe/mole-studio"
	status := runtimeIdentity(executable)
	if status["packaged"] != false || status["identifier"] != "" || status["appPath"] != executable {
		t.Fatalf("temporary identity = %v", status)
	}
}

func TestRuntimeIdentityReadsTheExactBundle(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "orbit.app")
	if err := os.MkdirAll(filepath.Join(bundle, "Contents"), 0o700); err != nil {
		t.Fatal(err)
	}
	data := `<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>com.mymoles.mole-studio</string></dict></plist>`
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	status := runtimeIdentity(filepath.Join(bundle, "Contents", "MacOS", "orbit"))
	if status["packaged"] != true || status["appPath"] != bundle {
		t.Fatalf("packaged identity = %v", status)
	}
	if runtime.GOOS == "darwin" && status["identifier"] != "com.mymoles.mole-studio" {
		t.Fatalf("bundle identifier = %v", status["identifier"])
	}
}

func TestParseCodeSignatureTellsAdHocFromCertificateBuilds(t *testing.T) {
	cert := "Identifier=x\nAuthority=orbit Self-Signed\ndesignated => identifier \"com.mymoles.mole-studio\" and certificate leaf = H\"aa\"\n"
	id, adhoc := parseCodeSignature("/Applications/orbit.app", cert)
	if adhoc || id != "/Applications/orbit.app|identifier \"com.mymoles.mole-studio\" and certificate leaf = H\"aa\"" {
		t.Fatalf("certificate build: %q adhoc=%v", id, adhoc)
	}
	local := "Signature=adhoc\nTeamIdentifier=not set\n# designated => cdhash H\"bb\"\n"
	id, adhoc = parseCodeSignature("/tmp/orbit.app", local)
	if !adhoc || id != "/tmp/orbit.app|cdhash H\"bb\"" {
		t.Fatalf("ad-hoc build: %q adhoc=%v", id, adhoc)
	}
	if id, _ := parseCodeSignature("/tmp/a.app", ""); id != "/tmp/a.app|unsigned" {
		t.Fatalf("no codesign output: %q", id)
	}
}

func TestBundleReplacedOnDiskDetectsUpdaterInstall(t *testing.T) {
	bundle := filepath.Join(t.TempDir(), "orbit.app")
	execPath := filepath.Join(bundle, "Contents", "MacOS", "orbit")
	plistPath := filepath.Join(bundle, "Contents", "Info.plist")
	if err := os.MkdirAll(filepath.Dir(execPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(execPath, []byte("v1"), 0o700); err != nil {
		t.Fatal(err)
	}
	plist := func(v string) []byte {
		return []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundleShortVersionString</key><string>` + v + `</string></dict></plist>`)
	}
	if err := os.WriteFile(plistPath, plist("0.3.34"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(execPath)
	if err != nil {
		t.Fatal(err)
	}
	st := info.Sys().(*syscall.Stat_t)
	snap := execSnapshot{path: execPath, dev: uint64(st.Dev), ino: st.Ino, hasStat: true}

	if bundleReplacedOnDisk(snap, "0.3.34") {
		t.Fatal("unchanged bundle must not report replaced")
	}
	if bundleReplacedOnDisk(execSnapshot{path: "/tmp/go-build123/b001/exe/mole-studio"}, "0.3.34") {
		t.Fatal("non-.app executable must not report replaced")
	}
	// Version bump on disk (updater installed a newer version).
	if err := os.WriteFile(plistPath, plist("0.3.36"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !bundleReplacedOnDisk(snap, "0.3.34") {
		t.Fatal("version bump in Info.plist must report replaced")
	}
	// Restore version string, then replace the binary atomically (new inode).
	if err := os.WriteFile(plistPath, plist("0.3.34"), 0o600); err != nil {
		t.Fatal(err)
	}
	tmpBin := execPath + ".new"
	if err := os.WriteFile(tmpBin, []byte("v2"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmpBin, execPath); err != nil {
		t.Fatal(err)
	}
	if !bundleReplacedOnDisk(snap, "0.3.34") {
		t.Fatal("replaced executable inode must report replaced")
	}
	// Launching via an external symlink to Contents/MacOS/orbit must also resolve the bundle.
	linkPath := filepath.Join(t.TempDir(), "orbit")
	if err := os.Symlink(execPath, linkPath); err != nil {
		t.Fatal(err)
	}
	linkSnap := resolveExecutableSnapshot(linkPath)
	if bundleReplacedOnDisk(linkSnap, "0.3.34") {
		t.Fatal("unchanged symlink-launched bundle must not report replaced")
	}
	if err := os.WriteFile(plistPath, plist("0.3.37"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !bundleReplacedOnDisk(linkSnap, "0.3.34") {
		t.Fatal("symlink-launched bundle must detect version bump on disk")
	}
}

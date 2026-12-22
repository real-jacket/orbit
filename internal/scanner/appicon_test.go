package scanner

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// testPNG builds a valid PNG of the given size so the ICNS fixtures hold real
// image data instead of magic bytes.
func testPNG(t *testing.T, size int) []byte {
	t.Helper()
	// 不能是纯色：纯色会被 pngLooksBlank 判成占位方块（这正是线上 Adobe 那个 bug）。
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{R: uint8(0xd9 - x%32), G: uint8(0x77 + y%32), B: uint8(0x57 + (x+y)%48), A: 0xff})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode fixture png: %v", err)
	}
	return buffer.Bytes()
}

// testICNS assembles an ICNS container from type → payload pairs.
func testICNS(chunks ...[2]any) []byte {
	var body bytes.Buffer
	for _, chunk := range chunks {
		kind := chunk[0].(string)
		payload := chunk[1].([]byte)
		var size [4]byte
		binary.BigEndian.PutUint32(size[:], uint32(len(payload)+8))
		body.WriteString(kind)
		body.Write(size[:])
		body.Write(payload)
	}
	total := uint32(body.Len() + 8)
	out := make([]byte, 8, int(total))
	copy(out, "icns")
	binary.BigEndian.PutUint32(out[4:], total)
	return append(out, body.Bytes()...)
}

// testFlatPNG builds a single-colour opaque square: the placeholder artwork some
// installers ship in one rep while the real icon lives in another.
func testFlatPNG(t *testing.T, size int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, c)
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode flat png: %v", err)
	}
	return buffer.Bytes()
}

// testDetailedPNG builds artwork that is not a flat colour, so the blank check
// treats it as real.
func testDetailedPNG(t *testing.T, size int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 7), G: uint8(y * 13), B: uint8((x + y) * 3), A: 0xff})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("encode detailed png: %v", err)
	}
	return buffer.Bytes()
}

// TestICNSPNGPrefersTheLargerRealArtwork pins the current policy: the biggest
// non-blank rep wins, because a 38 px row at 2× still benefits from 256 px and
// some bundles only carry the real icon in the larger reps.
func TestICNSPNGPrefersTheLargerRealArtwork(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "AppIcon.icns")
	large := testDetailedPNG(t, 64)
	small := testDetailedPNG(t, 16)
	if err := os.WriteFile(path, testICNS([2]any{"ic09", large}, [2]any{"ic07", small}), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := icnsPNG(path); !bytes.Equal(got, large) {
		t.Fatalf("expected the larger ic09 payload, got %d bytes (small=%d large=%d)", len(got), len(small), len(large))
	}
}

// TestICNSPNGSkipsBlankingRepresentations covers the Adobe cleaner-tool case: the
// preferred 256 px rep is a flat white square, so the real artwork further down
// the list must win instead.
func TestICNSPNGSkipsBlankRepresentations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "AppIcon.icns")
	blank := testFlatPNG(t, 32, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	real := testDetailedPNG(t, 16)
	// ic08 (rank 0, preferred) is blank; ic07 (rank 4) carries the artwork.
	if err := os.WriteFile(path, testICNS([2]any{"ic08", blank}, [2]any{"ic07", real}), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := icnsPNG(path); !bytes.Equal(got, real) {
		t.Fatalf("expected the non-blank ic07 payload, got %d bytes", len(got))
	}
}

// TestPNGLooksBlank pins the detector's two triggers: no opaque pixel at all, and
// a canvas that is one flat colour.
func TestPNGLooksBlank(t *testing.T) {
	if !pngLooksBlank(testFlatPNG(t, 16, color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff})) {
		t.Fatal("a flat square should read as blank")
	}
	if pngLooksBlank(testDetailedPNG(t, 24)) {
		t.Fatal("varying pixels should read as artwork")
	}
	clear := image.NewRGBA(image.Rect(0, 0, 16, 16))
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, clear); err != nil {
		t.Fatal(err)
	}
	if !pngLooksBlank(buffer.Bytes()) {
		t.Fatal("a fully transparent canvas should read as blank")
	}
}

// TestICNSPNGSkipsNonPNGRepresentations makes sure an old RLE icon does not get
// base64'd into the payload as if it were a PNG.
func TestICNSPNGSkipsNonPNGRepresentations(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "AppIcon.icns")
	if err := os.WriteFile(path, testICNS([2]any{"ic04", []byte{0x00, 0x01, 0x02, 0x03}}), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := icnsPNG(path); got != nil {
		t.Fatalf("expected no PNG, got %d bytes", len(got))
	}
}

// TestICNSPNGRejectsGarbage covers a truncated or foreign file.
func TestICNSPNGRejectsGarbage(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		"empty.icns":     {},
		"short.icns":     []byte("icns"),
		"noticns.icns":   []byte("RIFF....WAVEfmt "),
		"truncated.icns": append([]byte("icns\x00\x00\x00\x40"), []byte("ic07\x00\x00\x00\x20")...),
	} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := icnsPNG(path); got != nil {
			t.Fatalf("%s: expected nil, got %d bytes", name, len(got))
		}
	}
}

// TestExtractAppIconReadsTheBundlesOwnArtwork is the end-to-end path: a bundle
// whose Info.plist names the icon file yields a data URL of the real PNG.
func TestExtractAppIconReadsTheBundlesOwnArtwork(t *testing.T) {
	app := t.TempDir()
	resources := filepath.Join(app, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
  <key>CFBundleIdentifier</key><string>com.example.orbit</string>
  <key>CFBundleIconFile</key><string>Orbit</string>
</dict></plist>`
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testPNG(t, 16)
	if err := os.WriteFile(filepath.Join(resources, "Orbit.icns"), testICNS([2]any{"ic07", payload}), 0o644); err != nil {
		t.Fatal(err)
	}
	got := extractAppIcon(app)
	if !isPNG(got) {
		t.Fatalf("expected png bytes, got %d bytes", len(got))
	}
}

// TestIconHandlerServesOnlyExtractedIcons: the scheme serves the PNG behind an
// issued URL and nothing else, so the page cannot read arbitrary files.
func TestIconHandlerServesOnlyExtractedIcons(t *testing.T) {
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	app := t.TempDir()
	resources := filepath.Join(app, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "a.icns"), testICNS([2]any{"ic08", testPNG(t, 12)}), 0o644); err != nil {
		t.Fatal(err)
	}
	url := appIconURL(app)
	if !strings.HasPrefix(url, IconScheme+"://localhost/") || len(url) > 64 {
		t.Fatalf("expected a short icon URL, got %q", url)
	}
	get := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		IconHandler().ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		return rec
	}
	if rec := get(url); rec.Code != 200 || !isPNG(rec.Body.Bytes()) {
		t.Fatalf("issued URL: %d, %d bytes", rec.Code, rec.Body.Len())
	}
	for _, bad := range []string{"/etc/passwd", "/../../etc/passwd", "/" + filepath.Join(resources, "a.icns"), "/0000000000000000.png"} {
		if rec := get(bad); rec.Code != 404 {
			t.Errorf("%s: want 404, got %d", bad, rec.Code)
		}
	}
}

func TestIconHandlerReusesDiskCacheAfterRestart(t *testing.T) {
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	app := t.TempDir()
	resources := filepath.Join(app, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	data := testPNG(t, 20)
	if err := os.WriteFile(filepath.Join(resources, "icon.icns"), testICNS([2]any{"ic08", data}), 0o644); err != nil {
		t.Fatal(err)
	}
	url := appIconURL(app)
	appIconMu.Lock()
	appIconPNGs = map[string][]byte{}
	appIconMu.Unlock()
	rec := httptest.NewRecorder()
	IconHandler().ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("disk cache: status=%d, bytes=%d", rec.Code, rec.Body.Len())
	}
	id := strings.TrimSuffix(strings.TrimPrefix(url, IconScheme+"://localhost/"), ".png")
	appIconMu.Lock()
	cached := appIconPNGs[id]
	appIconMu.Unlock()
	if !bytes.Equal(cached, data) {
		t.Fatal("disk hit did not refill memory")
	}
}

func TestIconDiskCacheRejectsUnsafeFiles(t *testing.T) {
	const id = "abcdef0123456789"
	data := testPNG(t, 20)
	for _, kind := range []string{"symlink", "directory", "oversize", "dirty", "cache-symlink"} {
		t.Run(kind, func(t *testing.T) {
			t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
			dir := filepath.Join(StateDir(), "icon-cache")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, id+".png")
			var err error
			switch kind {
			case "symlink":
				target := filepath.Join(t.TempDir(), "real.png")
				if err = os.WriteFile(target, data, 0o600); err == nil {
					err = os.Symlink(target, path)
				}
			case "directory":
				err = os.Mkdir(path, 0o700)
			case "oversize":
				err = os.WriteFile(path, append(data, make([]byte, appIconDiskMaxBytes)...), 0o600)
			case "dirty":
				err = os.WriteFile(path, []byte("not a PNG"), 0o600)
			case "cache-symlink":
				target := t.TempDir()
				if err = os.WriteFile(filepath.Join(target, id+".png"), data, 0o600); err == nil {
					if err = os.Remove(dir); err == nil {
						err = os.Symlink(target, dir)
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()
			IconHandler().ServeHTTP(rec, httptest.NewRequest("GET", "/"+id+".png", nil))
			if rec.Code != 404 {
				t.Fatalf("unsafe cache: status=%d", rec.Code)
			}
		})
	}
	for _, bad := range []string{"", "ABCDEF0123456789", "abcdef012345678", "abcdef01234567890", "abcdef012345678g", "../../etc/passwd", "/etc/passwd"} {
		if isValidIconID(bad) || loadAppIconDisk(bad) != nil {
			t.Errorf("accepted invalid icon ID %q", bad)
		}
	}
}

func TestIconDiskCacheBoundsAndWriteErrors(t *testing.T) {
	t.Setenv("MOLE_STUDIO_STATE_DIR", t.TempDir())
	dir := filepath.Join(StateDir(), "icon-cache")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data := testPNG(t, 16)
	for i := range appIconDiskMaxFiles {
		path := filepath.Join(dir, fmt.Sprintf("%016x.png", i))
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(int64(i), 0)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	saveAppIconDisk("ffffffffffffffff", data)
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != appIconDiskMaxFiles {
		t.Fatalf("bounded cache: count=%d, err=%v", len(files), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "0000000000000000.png")); !os.IsNotExist(err) {
		t.Fatal("oldest icon was not evicted")
	}
	for _, invalid := range []struct {
		id   string
		data []byte
	}{
		{"../../bad", data}, {"1111111111111111", []byte("dirty")}, {"2222222222222222", append(data, make([]byte, appIconDiskMaxBytes)...)},
	} {
		saveAppIconDisk(invalid.id, invalid.data)
	}
	files, _ = os.ReadDir(dir)
	if len(files) != appIconDiskMaxFiles {
		t.Fatal("invalid writes changed the cache")
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("blocked"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MOLE_STUDIO_STATE_DIR", blocked)
	saveAppIconDisk("ffffffffffffffff", data) // Disk failures must be harmless.
}

// TestExtractAppIconFallsBackToAnyICNS covers bundles whose plist names an icon
// that is not there, which happens with repackaged apps.
func TestExtractAppIconFallsBackToAnyICNS(t *testing.T) {
	app := t.TempDir()
	resources := filepath.Join(app, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte("<plist><dict></dict></plist>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "whatever.icns"), testICNS([2]any{"ic08", testPNG(t, 12)}), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := extractAppIcon(app); !isPNG(got) {
		t.Fatalf("expected the fallback icon, got %d bytes", len(got))
	}
}

// TestAppIconURLIsEmptyForBareBundles keeps the page's fallback icon in play
// when there is no artwork at all.
func TestAppIconURLIsEmptyForBareBundles(t *testing.T) {
	if got := appIconURL(t.TempDir()); got != "" {
		t.Fatalf("expected no icon for an empty directory, got %q", got)
	}
}

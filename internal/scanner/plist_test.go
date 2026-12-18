package scanner

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestPlistStringArraysKeepAllArgumentsAndTopLevelOwnership(t *testing.T) {
	props := parsePlistArrays([]byte(`<?xml version="1.0"?><!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd"><plist version="1.0"><dict><key>Nested</key><dict><key>CFBundleIdentifier</key><string>org.wrong.app</string></dict><key>ProgramArguments</key><array><string>/bin/sh</string><string>/Applications/Example.app/Contents/launcher</string><string>--flag</string></array><key>AssociatedBundleIdentifiers</key><array><string>org.example.app</string><string>org.example.app.helper</string></array><key>CFBundleIdentifier</key><string>org.example.app</string><key>RunAtLoad</key><true/></dict></plist>`))
	if !reflect.DeepEqual(props["ProgramArguments"], []string{"/bin/sh", "/Applications/Example.app/Contents/launcher", "--flag"}) || !reflect.DeepEqual(props["AssociatedBundleIdentifiers"], []string{"org.example.app", "org.example.app.helper"}) || props["CFBundleIdentifier"][0] != "org.example.app" {
		t.Fatalf("lost array or used nested ownership: %v", props)
	}
}

func TestPlistRejectsMalformedAndDuplicateOwnership(t *testing.T) {
	for _, xml := range []string{`garbage`, `<plist><dict><key>A</key></dict></plist>`, `<plist><dict><key>A</key><string>x</string><key>A</key><string>y</string></dict></plist>`, `<plist><dict><string>orphan</string></dict></plist>`, `<plist><dict></plist>`, `<plist><dict/></plist><plist><dict/></plist>`, `<plist><dict><key>com.apple.security.application-groups</key><array><dict><key>hidden</key><string>group.org.shared.app</string></dict></array></dict></plist>`} {
		if props := parsePlistArrays([]byte(xml)); props != nil {
			t.Errorf("accepted invalid plist: %s: %v", xml, props)
		}
	}
}

func TestPlistArraysFileXMLControlCompatibility(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
		want map[string][]string
	}{
		{
			name: "copyright control byte",
			data: "<?xml version=\"1.0\"?><plist><dict><key>CFBundleIdentifier</key><string>com.apple.NeptuneOneWallpaper</string><key>CFBundleName</key><string>NeptuneOneWallpaper</string><key>NSHumanReadableCopyright</key><string>\x03© Apple Inc. 2025</string></dict></plist>",
			want: map[string][]string{
				"CFBundleIdentifier":       {"com.apple.NeptuneOneWallpaper"},
				"CFBundleName":             {"NeptuneOneWallpaper"},
				"NSHumanReadableCopyright": {"\ufffd© Apple Inc. 2025"},
			},
		},
		{
			name: "identifier retains replacement separator",
			data: "<plist><dict><key>CFBundleIdentifier</key><string>com.foo\x03.bar</string></dict></plist>",
			want: map[string][]string{"CFBundleIdentifier": {"com.foo\ufffd.bar"}},
		},
		{name: "NUL", data: "<plist><dict><key>CFBundleIdentifier</key><string>com.foo\x03\x00.bar</string></dict></plist>"},
		{name: "malformed XML", data: "<plist><dict><key>CFBundleIdentifier</key><string>com.foo\x03.bar</string></plist>"},
		{name: "duplicate key", data: "<plist><dict><key>CFBundleIdentifier</key><string>com.foo\x03.bar</string><key>CFBundleIdentifier</key><string>com.other.app</string></dict></plist>"},
		{name: "non XML", data: "garbage\x03<plist><dict><key>A</key><string>x</string></dict></plist>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Info.plist")
			if err := os.WriteFile(path, []byte(test.data), 0600); err != nil {
				t.Fatal(err)
			}
			props, err := parsePlistArraysFile(path)
			if test.want == nil {
				if err == nil || props != nil {
					t.Fatalf("accepted invalid plist: props=%v err=%v", props, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(props, test.want) {
				t.Fatalf("props=%v err=%v, want %v", props, err, test.want)
			}
		})
	}
}

func TestPlistArraysStillRejectsIllegalControlBytes(t *testing.T) {
	for _, data := range []string{
		"<plist><dict><key>CFBundleIdentifier</key><string>com.example.app</string><key>NSHumanReadableCopyright</key><string>\x03© Apple</string></dict></plist>",
		"<plist><dict><key>com.apple.security.application-groups</key><array><string>group.com.foo\x03.bar</string></array></dict></plist>",
	} {
		if props := parsePlistArrays([]byte(data)); props != nil {
			t.Fatalf("strict parser accepted illegal control byte: %v", props)
		}
	}
}

func TestPlistArraysFileConvertedXMLControlCompatibility(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("binary plist conversion requires macOS plutil")
	}
	path := filepath.Join(t.TempDir(), "Info.plist")
	data := []byte("<plist><dict><key>CFBundleIdentifier</key><string>com.example.app</string><key>NSHumanReadableCopyright</key><string>\x03© Apple</string></dict></plist>")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("plutil", "-convert", "binary1", "--", path).CombinedOutput(); err != nil {
		t.Fatalf("convert binary plist: %v: %s", err, output)
	}
	props, err := parsePlistArraysFile(path)
	want := map[string][]string{"CFBundleIdentifier": {"com.example.app"}, "NSHumanReadableCopyright": {"\ufffd© Apple"}}
	if err != nil || !reflect.DeepEqual(props, want) {
		t.Fatalf("props=%v err=%v, want %v", props, err, want)
	}
}

func TestReplaceIllegalXMLControlBytes(t *testing.T) {
	for _, test := range []struct {
		name, data, want string
		changed          bool
	}{
		{name: "valid UTF-8 and whitespace", data: "© Apple\t\n\r"},
		{name: "NUL after illegal byte", data: "a\x03b\x00c"},
		{name: "illegal control boundaries", data: "a\x01\x08\t\n\x0b\x0c\r\x0e\x1fb", want: "a\ufffd\ufffd\t\n\ufffd\ufffd\r\ufffd\ufffdb", changed: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := []byte(test.data)
			cleaned, changed := replaceIllegalXMLControlBytes(data)
			if changed != test.changed || string(cleaned) != test.want || !changed && cleaned != nil {
				t.Fatalf("cleaned=%q changed=%v, want %q changed=%v", cleaned, changed, test.want, test.changed)
			}
			if string(data) != test.data {
				t.Fatal("modified input bytes")
			}
		})
	}
	data := []byte("<plist>© Apple\t\n\r</plist>")
	if allocations := testing.AllocsPerRun(100, func() {
		replaceIllegalXMLControlBytes(data)
	}); allocations != 0 {
		t.Fatalf("valid XML allocated %v times", allocations)
	}
}

package scanner

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func signedAppExecutable(groups ...string) []byte {
	xml := `<plist><dict><key>com.apple.security.application-groups</key><array>`
	for _, group := range groups {
		xml += `<string>` + group + `</string>`
	}
	xml += `</array></dict></plist>`
	blob := make([]byte, 28+len(xml))
	for offset, value := range map[int]uint32{0: 0xfade0cc0, 4: uint32(len(blob)), 8: 1, 12: 5, 16: 20, 20: 0xfade7171, 24: uint32(8 + len(xml))} {
		binary.BigEndian.PutUint32(blob[offset:], value)
	}
	copy(blob[28:], xml)
	image := make([]byte, 48+len(blob))
	for offset, value := range map[int]uint32{0: 0xfeedfacf, 4: 0x0100000c, 12: 2, 16: 1, 20: 16, 32: 0x1d, 36: 16, 40: 48, 44: uint32(len(blob))} {
		binary.LittleEndian.PutUint32(image[offset:], value)
	}
	copy(image[48:], blob)
	return image
}

func appBundleFixture(t *testing.T, s *Scanner, name, id string, groups ...string) string {
	t.Helper()
	app := filepath.Join(s.home, "Applications", name+".app")
	writeFile(t, filepath.Join(app, "Contents/Info.plist"), `<plist><dict><key>CFBundleIdentifier</key><string>`+id+`</string><key>CFBundleDisplayName</key><string>`+name+`</string><key>CFBundleExecutable</key><string>ExampleLauncher</string></dict></plist>`)
	writeFile(t, filepath.Join(app, "Contents/MacOS/ExampleLauncher"), string(signedAppExecutable(groups...)))
	return app
}

func TestMachOAppGroupsThinAndFat(t *testing.T) {
	thin := signedAppExecutable("group.org.example.exclusive", "group.org.example.exclusive", "com.apple.protected", "../escape")
	x86 := bytes.Clone(thin)
	binary.LittleEndian.PutUint32(x86[4:], 0x01000007)
	fat := make([]byte, 48+len(thin)+len(x86))
	binary.BigEndian.PutUint32(fat, 0xcafebabe)
	binary.BigEndian.PutUint32(fat[4:], 2)
	for i, image := range [][]byte{thin, x86} {
		entry := fat[8+i*20:]
		offset := 48 + i*len(thin)
		binary.BigEndian.PutUint32(entry[8:], uint32(offset))
		binary.BigEndian.PutUint32(entry[12:], uint32(len(image)))
		copy(fat[offset:], image)
	}
	fat64 := make([]byte, 40+len(thin))
	binary.BigEndian.PutUint32(fat64, 0xcafebabf)
	binary.BigEndian.PutUint32(fat64[4:], 1)
	binary.BigEndian.PutUint64(fat64[16:], 40)
	binary.BigEndian.PutUint64(fat64[24:], uint64(len(thin)))
	copy(fat64[40:], thin)
	for name, image := range map[string][]byte{"arm64": thin, "x86_64": x86, "universal": fat, "fat64": fat64} {
		t.Run(name, func(t *testing.T) {
			groups, err := machOAppGroups(io.NewSectionReader(bytes.NewReader(image), 0, int64(len(image))), false)
			if err != nil || !reflect.DeepEqual(groups, []string{"group.org.example.exclusive"}) {
				t.Fatalf("groups=%v, err=%v", groups, err)
			}
		})
	}
}

func TestMachOAppGroupsRejectUntrustedBoundsAndEntitlements(t *testing.T) {
	valid := signedAppExecutable("group.org.example.app")
	cases := map[string][]byte{}
	mutate := func(name string, change func([]byte)) {
		image := bytes.Clone(valid)
		change(image)
		cases[name] = image
	}
	mutate("commands", func(b []byte) { binary.LittleEndian.PutUint32(b[16:], 4097) })
	mutate("command-size", func(b []byte) { binary.LittleEndian.PutUint32(b[36:], 7) })
	mutate("signature-offset", func(b []byte) { binary.LittleEndian.PutUint32(b[40:], 1<<31) })
	mutate("signature-size", func(b []byte) { binary.LittleEndian.PutUint32(b[44:], maxAppCodeSignature+1) })
	mutate("signature-index", func(b []byte) { binary.BigEndian.PutUint32(b[64:], 1<<31) })
	mutate("DER-only", func(b []byte) { binary.BigEndian.PutUint32(b[68:], 0xfade7172) })
	mutate("invalid-XML", func(b []byte) { b[76] = '!' })
	for name, image := range cases {
		t.Run(name, func(t *testing.T) {
			if groups, err := machOAppGroups(io.NewSectionReader(bytes.NewReader(image), 0, int64(len(image))), false); err == nil {
				t.Fatalf("accepted %s: %v", name, groups)
			}
		})
	}
	oversized := signedAppExecutable(strings.Repeat("a", maxAppEntitlements))
	if _, err := machOAppGroups(io.NewSectionReader(bytes.NewReader(oversized), 0, int64(len(oversized))), false); err == nil {
		t.Fatal("accepted oversized XML")
	}
	fat := make([]byte, 28)
	binary.BigEndian.PutUint32(fat, 0xcafebabe)
	binary.BigEndian.PutUint32(fat[4:], 1)
	binary.BigEndian.PutUint32(fat[16:], ^uint32(0))
	binary.BigEndian.PutUint32(fat[20:], 64)
	if _, err := machOAppGroups(io.NewSectionReader(bytes.NewReader(fat), 0, int64(len(fat))), false); err == nil {
		t.Fatal("accepted fat range overflow")
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	writeFile(t, filepath.Join(dir, "image"), string(valid))
	if err := os.Symlink(filepath.Join(dir, "image"), link); err != nil {
		t.Fatal(err)
	}
	if _, err := readMachOAppGroups(link); err == nil {
		t.Fatal("followed an executable symlink")
	}
}

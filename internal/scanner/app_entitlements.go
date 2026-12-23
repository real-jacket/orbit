package scanner

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxMachOLoadCommands = 4 << 20
	maxAppCodeSignature  = 16 << 20
	maxAppEntitlements   = 1 << 20
)

// Read only bounded Mach-O load commands and the embedded XML entitlement blob.
// No codesign process or signature-sized allocation proportional to the executable.
func readMachOAppGroups(path string) ([]string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("app executable is not a regular file")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return machOAppGroups(io.NewSectionReader(file, 0, info.Size()), false)
}

func machOAppGroups(file *io.SectionReader, inFat bool) ([]string, error) {
	if file.Size() < 4 {
		return nil, nil
	}
	var header [32]byte
	if _, err := file.ReadAt(header[:4], 0); err != nil {
		return nil, err
	}
	magic := binary.BigEndian.Uint32(header[:4])
	var order binary.ByteOrder = binary.BigEndian
	if magic == 0xbebafeca || magic == 0xbfbafeca || magic == 0xcefaedfe || magic == 0xcffaedfe {
		order = binary.LittleEndian
	}
	if magic == 0xcafebabe || magic == 0xbebafeca || magic == 0xcafebabf || magic == 0xbfbafeca {
		if inFat {
			return nil, errors.New("nested fat Mach-O")
		}
		if _, err := file.ReadAt(header[:8], 0); err != nil {
			return nil, err
		}
		count, stride := order.Uint32(header[4:8]), uint32(20)
		if magic == 0xcafebabf || magic == 0xbfbafeca {
			stride = 32
		}
		if count == 0 || count > 32 || int64(8+count*stride) > file.Size() {
			return nil, errors.New("invalid fat Mach-O architecture table")
		}
		table := make([]byte, count*stride)
		if _, err := file.ReadAt(table, 8); err != nil {
			return nil, err
		}
		var groups []string
		for i := uint32(0); i < count; i++ {
			entry := table[i*stride : (i+1)*stride]
			offset, size := uint64(order.Uint32(entry[8:12])), uint64(order.Uint32(entry[12:16]))
			if stride == 32 {
				offset, size = order.Uint64(entry[8:16]), order.Uint64(entry[16:24])
			}
			if offset < uint64(8+count*stride) || offset > uint64(file.Size()) || size > uint64(file.Size())-offset {
				return nil, errors.New("fat Mach-O architecture outside executable")
			}
			found, err := machOAppGroups(io.NewSectionReader(file, int64(offset), int64(size)), true)
			if err != nil {
				return nil, err
			}
			groups = append(groups, found...)
		}
		return uniqueAppGroups(groups), nil
	}
	headerSize := int64(28)
	switch magic {
	case 0xfeedfacf, 0xcffaedfe:
		headerSize = 32
	case 0xfeedface, 0xcefaedfe:
	default:
		return nil, nil // scripts and unsigned non-Mach-O launchers have no embedded groups
	}
	if _, err := file.ReadAt(header[:headerSize], 0); err != nil {
		return nil, err
	}
	count, size := order.Uint32(header[16:20]), order.Uint32(header[20:24])
	if count > 4096 || size > maxMachOLoadCommands || count > size/8 || int64(size) > file.Size()-headerSize {
		return nil, errors.New("invalid Mach-O load command bounds")
	}
	commands := make([]byte, size)
	if _, err := file.ReadAt(commands, headerSize); err != nil {
		return nil, err
	}
	var groups []string
	for i, cursor := uint32(0), uint32(0); i < count; i++ {
		if cursor > size || size-cursor < 8 {
			return nil, errors.New("truncated Mach-O load command")
		}
		command, length := order.Uint32(commands[cursor:]), order.Uint32(commands[cursor+4:])
		if length < 8 || length > size-cursor {
			return nil, errors.New("invalid Mach-O load command size")
		}
		if command == 0x1d { // LC_CODE_SIGNATURE
			if length < 16 {
				return nil, errors.New("truncated Mach-O code signature command")
			}
			offset, blobSize := order.Uint32(commands[cursor+8:]), order.Uint32(commands[cursor+12:])
			if int64(offset) < headerSize+int64(size) || blobSize > maxAppCodeSignature || int64(offset) > file.Size() || int64(blobSize) > file.Size()-int64(offset) {
				return nil, errors.New("invalid Mach-O code signature bounds")
			}
			blob := make([]byte, blobSize)
			if _, err := file.ReadAt(blob, int64(offset)); err != nil {
				return nil, err
			}
			found, err := codeSignatureAppGroups(blob)
			if err != nil {
				return nil, err
			}
			groups = append(groups, found...)
		}
		cursor += length
	}
	return uniqueAppGroups(groups), nil
}

func codeSignatureAppGroups(blob []byte) ([]string, error) {
	if len(blob) < 12 || binary.BigEndian.Uint32(blob) != 0xfade0cc0 {
		return nil, errors.New("invalid embedded code signature")
	}
	length, count := binary.BigEndian.Uint32(blob[4:]), binary.BigEndian.Uint32(blob[8:])
	if length > uint32(len(blob)) || count > 2048 || length < 12 || count > (length-12)/8 {
		return nil, errors.New("invalid embedded code signature index")
	}
	blob = blob[:length]
	var groups []string
	xmlEntitlements, derEntitlements := false, false
	for i := uint32(0); i < count; i++ {
		offset := binary.BigEndian.Uint32(blob[16+i*8:])
		if offset < 12+count*8 || offset > length || length-offset < 8 {
			return nil, errors.New("code signature blob outside index")
		}
		entry := blob[offset:]
		entrySize := binary.BigEndian.Uint32(entry[4:])
		if entrySize < 8 || entrySize > uint32(len(entry)) {
			return nil, errors.New("invalid code signature blob size")
		}
		if binary.BigEndian.Uint32(entry) != 0xfade7171 { // CSMAGIC_EMBEDDED_ENTITLEMENTS
			derEntitlements = derEntitlements || binary.BigEndian.Uint32(entry) == 0xfade7172
			continue
		}
		xmlEntitlements = true
		if entrySize-8 > maxAppEntitlements {
			return nil, errors.New("app entitlements exceed size limit")
		}
		props := parsePlistArrays(entry[8:entrySize])
		if props == nil {
			return nil, errors.New("invalid app entitlement XML")
		}
		groups = append(groups, props["com.apple.security.application-groups"]...)
	}
	if derEntitlements && !xmlEntitlements {
		return nil, errors.New("DER-only app entitlements cannot be verified")
	}
	return uniqueAppGroups(groups), nil
}

func uniqueAppGroups(groups []string) []string {
	seen := map[string]bool{}
	var unique []string
	for _, group := range groups {
		lower := strings.ToLower(group)
		if len(group) <= 255 && reverseDNS.MatchString(group) && !strings.Contains(lower, "apple.") && !seen[lower] {
			seen[lower] = true
			unique = append(unique, group)
		}
	}
	return unique
}

type appBundleMetadata struct {
	info   bundleInfo
	ids    []string
	groups []string
	known  bool
}

func readAppBundleMetadata(path string) appBundleMetadata {
	meta := appBundleMetadata{info: readBundleInfo(path), known: true}
	if strings.HasPrefix(strings.ToLower(meta.info.identifier), "com.apple.") {
		return meta
	}
	read := func(bundle string, info bundleInfo) {
		if strings.HasPrefix(strings.ToLower(info.identifier), "com.apple.") {
			return
		}
		if info.err != nil {
			meta.known = false
		}
		if appResidualID(info.identifier) {
			meta.ids = append(meta.ids, info.identifier)
		}
		if !appDataComponent(info.executable) {
			return
		}
		executable := filepath.Join(bundle, "Contents/MacOS", info.executable)
		if _, err := os.Lstat(executable); os.IsNotExist(err) {
			executable = filepath.Join(bundle, info.executable)
		}
		groups, err := readMachOAppGroups(executable)
		if err != nil {
			meta.known = false
			if isPermissionErr(err) {
				recordReadError(executable, err)
			}
		}
		meta.groups = append(meta.groups, groups...)
	}
	read(path, meta.info)
	for parent, extension := range map[string]string{"Contents/PlugIns": ".appex", "Contents/Library/LoginItems": ".app", "Contents/XPCServices": ".xpc", "Contents/Helpers": ".app"} {
		entries, err := readDirEntries(filepath.Join(path, parent))
		if err != nil && !os.IsNotExist(err) {
			meta.known = false
		}
		for _, entry := range entries {
			if entry.IsDir() && entry.Type()&os.ModeSymlink == 0 && strings.EqualFold(filepath.Ext(entry.Name()), extension) {
				bundle := filepath.Join(path, parent, entry.Name())
				read(bundle, readBundleInfo(bundle))
			}
		}
	}
	meta.groups = uniqueAppGroups(meta.groups)
	return meta
}

type appMetadataInventory struct {
	bundles map[string]appBundleMetadata
	groups  map[string]map[string]bool
	ids     map[string]map[string]bool
	known   bool
}

func (s *Scanner) appMetadataInventory(appDirs []string) appMetadataInventory {
	dirs := append(append([]string(nil), appDirs...), s.defaultAppDirs()...)
	if machineWide && s.appDirs == nil {
		dirs = append(dirs, s.appInventoryDirs(s.home)...)
	}
	var thirdPartyDirs []string
	for _, dir := range uniqueAppPaths(dirs) {
		if !withinPath(dir, "/System/Applications") {
			thirdPartyDirs = append(thirdPartyDirs, dir)
		}
	}
	index := appMetadataInventory{bundles: map[string]appBundleMetadata{}, groups: map[string]map[string]bool{}, ids: map[string]map[string]bool{}, known: true}
	for _, path := range findAppBundles(thirdPartyDirs) {
		if withinPath(path, "/System/Applications") {
			continue
		}
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 && symlinkTargetListedIn(path, thirdPartyDirs) {
			continue
		}
		key := strings.ToLower(filepath.Clean(path))
		if _, loaded := index.bundles[key]; loaded {
			continue
		}
		meta := readAppBundleMetadata(path)
		if strings.HasPrefix(strings.ToLower(meta.info.identifier), "com.apple.") {
			continue
		}
		index.bundles[key] = meta
		index.known = index.known && meta.known
		for _, pair := range []struct {
			values []string
			owners map[string]map[string]bool
		}{{meta.ids, index.ids}, {meta.groups, index.groups}} {
			for _, value := range pair.values {
				value = strings.ToLower(value)
				if pair.owners[value] == nil {
					pair.owners[value] = map[string]bool{}
				}
				pair.owners[value][key] = true
			}
		}
	}
	// Bundle metadata tracks its own failures; unrelated size/protection warnings do not invalidate ownership.
	for _, warning := range scanReadWarningsForRoots(thirdPartyDirs) {
		path := strings.ToLower(warning["path"].(string))
		if !isAppBundle(path) && !strings.Contains(path, ".app/") {
			index.known = false
		}
	}
	return index
}

const unverifiedAppGroupReason = "无法完整核验其他应用的 App Group 声明，保持原状"

func (index appMetadataInventory) groupReason(group string, app uninstallApp, removing map[string]uninstallApp) string {
	group = strings.ToLower(group)
	for owner := range index.groups[group] {
		selected := strings.EqualFold(owner, app.path)
		for path := range removing {
			selected = selected || strings.EqualFold(owner, path)
		}
		if !selected {
			return sharedRemnantsReason
		}
	}
	// Exact bundle/team matches remain usable when an unrelated app has unverifiable entitlements.
	for _, id := range append(append([]string(nil), app.ids...), app.bundleID) {
		if appResidualID(id) && appTeamEntry(group, strings.ToLower(id)) {
			return ""
		}
	}
	if !index.known {
		return unverifiedAppGroupReason
	}
	return ""
}

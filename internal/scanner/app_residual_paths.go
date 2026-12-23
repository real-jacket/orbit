package scanner

import (
	"os"
	"path/filepath"
	"strings"
)

var appLibraryParents = []string{
	"Caches", "Caches/CrashReporter", "Application Support", "Preferences", "Preferences/ByHost",
	"SyncedPreferences", "Containers", "Group Containers", "Application Scripts", "HTTPStorages",
	"Cookies", "WebKit", "Saved Application State", "Logs", "Logs/DiagnosticReports",
	"Application Support/CrashReporter", "Application Support/FileProvider", "Autosave Information",
	"Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments",
	"Services", "PreferencePanes", "QuickLook", "Spotlight", "Internet Plug-Ins", "Screen Savers", "Input Methods",
}

func (s *Scanner) systemLibraryRoot() string {
	if s.systemLibrary != "" {
		return s.systemLibrary
	}
	return "/Library"
}

func (s *Scanner) preloadAppDirectories(appDirs []string) {
	s.appDirectories = map[string][]os.DirEntry{}
	parents := append([]string(nil), appDirs...)
	for _, parent := range appLibraryParents {
		parents = append(parents, filepath.Join(s.home, "Library", parent))
	}
	for _, parent := range []string{"Application Support", "Caches", "Preferences", "PrivilegedHelperTools"} {
		parents = append(parents, filepath.Join(s.systemLibraryRoot(), parent))
	}
	for _, parent := range parents {
		parent = filepath.Clean(parent)
		if _, loaded := s.appDirectories[parent]; !loaded {
			entries, _ := readDirEntries(parent)
			s.appDirectories[parent] = entries
		}
	}
}

func (s *Scanner) appDirectoryEntries(parent string) ([]os.DirEntry, error) {
	if entries, loaded := s.appDirectories[filepath.Clean(parent)]; loaded {
		return entries, nil
	}
	return readDirEntries(parent)
}

func (s *Scanner) matchingAppPaths(parent string, directories bool, match func(string) bool) []string {
	entries, err := s.appDirectoryEntries(parent)
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range entries {
		if entry.Type()&os.ModeSymlink == 0 && (!directories || entry.IsDir()) && match(strings.ToLower(entry.Name())) {
			paths = append(paths, filepath.Join(parent, entry.Name()))
		}
	}
	return paths
}

func appResidualID(id string) bool {
	lower := strings.ToLower(id)
	return appDataComponent(id) && reverseDNS.MatchString(id) && strings.Count(id, ".") >= 2 &&
		!strings.HasPrefix(lower, "local.app.") && !strings.HasPrefix(lower, "com.apple.")
}

func appIDEntry(name, id string) bool {
	return name == id || strings.HasPrefix(name, id+".") || strings.HasPrefix(name, id+"-")
}

// appIDDataEntry avoids matching a distinct hyphenated sibling product such as
// com.foo.app-pro under data roots while still matching exact id, dotted sub-ids
// / release channels (com.qoder.app.stable), and explicit -updater cache folders.
// Ported from tw93/Mole V1.78.0 lib/core/app_protection.sh
func appIDDataEntry(name, id string, allowUpdater bool) bool {
	if name == id || strings.HasPrefix(name, id+".") {
		return true
	}
	return allowUpdater && name == id+"-updater"
}

func appTeamEntry(name, id string) bool {
	if name == id || strings.HasPrefix(name, id+".") {
		return true
	}
	_, tail, found := strings.Cut(name, "."+id)
	return found && (tail == "" || strings.HasPrefix(tail, "."))
}

func (s *Scanner) extraAppCacheCandidates(name, bundleID string) []string {
	var paths []string
	add := func(parent string, match func(string) bool) {
		paths = append(paths, s.matchingAppPaths(filepath.Join(s.home, "Library", parent), false, match)...)
	}
	if appResidualID(bundleID) && strings.EqualFold(name, bundleID) {
		id := strings.ToLower(bundleID)
		add("Caches", func(entry string) bool { return appIDDataEntry(entry, id, true) })
		for _, parent := range []string{"HTTPStorages", "WebKit", "Saved Application State", "Logs", "Logs/DiagnosticReports", "Application Support/CrashReporter",
			"Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments"} {
			add(parent, func(entry string) bool { return appIDDataEntry(entry, id, false) })
		}
		for _, container := range s.matchingAppPaths(filepath.Join(s.home, "Library/Containers"), true, func(entry string) bool { return entry == id || strings.HasPrefix(entry, id+".") }) {
			paths = append(paths, filepath.Join(container, "Data/Library/Caches"))
		}
	}
	if len(name) >= 4 && appDataAlias(name, bundleID) && !strings.EqualFold(name, bundleID) {
		lower := strings.ToLower(name)
		add("Caches", func(entry string) bool { return entry == lower+".shipit" })
		add("WebKit", func(entry string) bool { return entry == lower })
		add("Logs", func(entry string) bool { return entry == lower || strings.HasPrefix(entry, lower+".") })
		for _, parent := range []string{"Caches/CrashReporter", "Logs/DiagnosticReports", "Application Support/CrashReporter"} {
			add(parent, func(entry string) bool {
				return strings.HasPrefix(entry, lower+"_") || strings.HasPrefix(entry, lower+"-")
			})
		}
	}
	return paths
}

func (s *Scanner) extraAppConfigCandidates(name, bundleID string) []string {
	var paths []string
	add := func(parent string, dirs bool, match func(string) bool) {
		paths = append(paths, s.matchingAppPaths(filepath.Join(s.home, "Library", parent), dirs, match)...)
	}
	if appResidualID(bundleID) && strings.EqualFold(name, bundleID) {
		id := strings.ToLower(bundleID)
		for _, parent := range []string{"Application Support", "Containers", "Cookies", "Application Support/FileProvider"} {
			add(parent, false, func(entry string) bool { return appIDDataEntry(entry, id, false) })
		}
		for _, parent := range []string{"Preferences", "Preferences/ByHost", "SyncedPreferences"} {
			add(parent, false, func(entry string) bool { return appIDEntry(entry, id) })
		}
		for _, parent := range []string{"Application Scripts", "Group Containers"} {
			add(parent, true, func(entry string) bool { return appTeamEntry(entry, id) })
		}
		add("Autosave Information", false, func(entry string) bool {
			start := strings.Index(entry, id)
			if start < 0 || start > 0 && !strings.ContainsRune(" .-_", rune(entry[start-1])) {
				return false
			}
			tail := entry[start+len(id):]
			return tail == "" || strings.ContainsRune(" .-_", rune(tail[0]))
		})
	}
	if len(name) >= 4 && appDataAlias(name, bundleID) && !strings.EqualFold(name, bundleID) {
		lower := strings.ToLower(name)
		add("Preferences", false, func(entry string) bool { return entry == lower+".plist" })
		add("Application Support", true, func(entry string) bool { return entry == lower+"shipit" })
		for parent, suffix := range map[string]string{"QuickLook": ".qlgenerator", "Spotlight": ".mdimporter", "Screen Savers": ".saver", "Input Methods": ".app"} {
			add(parent, false, func(entry string) bool { return entry == lower+suffix })
		}
		add("Internet Plug-Ins", false, func(entry string) bool {
			return entry == lower || strings.HasPrefix(entry, lower+".") || strings.HasPrefix(entry, lower+" ") || strings.HasPrefix(entry, lower+"-")
		})
	}
	return paths
}

func (s *Scanner) systemAppCandidates(name, bundleID string) []string {
	if !appResidualID(bundleID) {
		return nil
	}
	root, id := s.systemLibraryRoot(), strings.ToLower(bundleID)
	paths := []string{filepath.Join(root, "Application Support", bundleID), filepath.Join(root, "Caches", bundleID)}
	if len(name) >= 4 && appDataAlias(name, bundleID) && !strings.EqualFold(name, bundleID) {
		paths = append(paths, filepath.Join(root, "Application Support", name))
	}
	paths = append(paths, s.matchingAppPaths(filepath.Join(root, "Preferences"), false, func(entry string) bool { return appIDEntry(entry, id) && strings.HasSuffix(entry, ".plist") })...)
	paths = append(paths, s.matchingAppPaths(filepath.Join(root, "PrivilegedHelperTools"), false, func(entry string) bool { return appIDEntry(entry, id) })...)
	return paths
}

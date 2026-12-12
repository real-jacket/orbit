package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const orphanCandidateLimit = 60

// scanOrphanedLeftovers lists the directories of apps that are gone, plus the
// directories under ~/Library that no installed app claims.
func (s *Scanner) scanOrphanedLeftovers() []map[string]any {
	home := s.home
	installedNames, installedBundleIDs := s.installedAppIndex(home)
	desktopNames, desktopBundleIDs := s.installedDesktopAppIndex(home)
	orphans := []map[string]any{}
	// Directories a catalog row already reports must not be offered a second
	// time as an orphan (S-08).
	claimedPaths := map[string]struct{}{}
	for _, root := range s.catalogRoots() {
		claimedPaths[root] = struct{}{}
	}
	usedIDs := map[string]struct{}{}

	for _, signature := range AllSignatures(home) {
		// When the desktop app itself is still installed, its caches and config
		// belong in the Installed Apps tab rather than Uninstalled Leftovers.
		if signatureStillInstalled(signature, desktopNames, desktopBundleIDs) {
			continue
		}
		type candidate struct {
			path        string
			kind        string
			sharedTools []string
		}
		candidates := make([]candidate, 0, len(signature.FixedPaths)+4)
		for _, fixed := range signature.FixedPaths {
			candidates = append(candidates, candidate{path: fixed.Path, kind: fixed.Kind, sharedTools: fixed.SharedTools})
		}
		for _, wildcard := range signature.Wildcards {
			for _, matched := range s.matchingWildcardPaths(wildcard.Parent, wildcard.Prefix) {
				candidates = append(candidates, candidate{path: matched, kind: wildcard.Kind})
			}
		}

		var subpaths []map[string]any
		var totalBytes int64
		partial := false
		for _, candidate := range candidates {
			if claimed(claimedPaths, candidate.path) {
				continue
			}
			if !exists(candidate.path) {
				continue
			}
			if s.sharedToolPresent(home, candidate.sharedTools, installedNames, installedBundleIDs) {
				continue
			}
			if _, protected := s.scanProtection(candidate.path); protected {
				continue
			}
			size := s.fastDirectorySize(candidate.path, orphanFileCap)
			if size.bytes <= 0 && !size.partial {
				continue
			}
			claimedPaths[candidate.path] = struct{}{}
			totalBytes += size.bytes
			partial = partial || size.partial
			// An absent bundle does not prove its data is disposable.
			subpaths = append(subpaths, map[string]any{
				"path":    s.relativize(candidate.path),
				"kind":    candidate.kind,
				"size":    formatBytes(size.bytes),
				"sizeGb":  plainGB(size.bytes),
				"checked": false,
				"partial": size.partial,
			})
			if size.partial && size.bytes == 0 {
				subpaths[len(subpaths)-1]["size"], subpaths[len(subpaths)-1]["sizeGb"] = "未读取", nil
			}
		}

		if len(subpaths) == 0 {
			continue
		}
		statusText := "未发现主程序 · 签名残留候选"
		leftoverGB := plainGB(totalBytes)
		row := map[string]any{
			"id":             uniqueOrphanID(usedIDs, signature.ID),
			"name":           signature.Name,
			"category":       signature.Category,
			"bundleId":       signature.BundleID,
			"statusText":     statusText,
			"leftoverSizeGb": leftoverGB,
			"checked":        false,
			"impact":         signature.Impact,
			"subpaths":       subpaths,
			"partial":        partial,
		}
		s.applyCleanupProtection(row)
		orphans = append(orphans, row)
	}

	containerOrphans := s.scanUnclaimedContainers(home, claimedPaths, installedNames, installedBundleIDs, usedIDs)
	orphans = append(orphans, containerOrphans...)
	orphans = append(orphans, s.scanClaudeVMOrphans(usedIDs)...)

	sort.SliceStable(orphans, func(i, j int) bool {
		return floatOf(orphans[i]["leftoverSizeGb"]) > floatOf(orphans[j]["leftoverSizeGb"])
	})
	return orphans
}

// signatureStillInstalled reports whether a signature's app is still present.
func signatureStillInstalled(
	signature OrphanSignature,
	installedNames, installedBundleIDs map[string]struct{},
) bool {
	for _, keyword := range signature.AppKeywords {
		for name := range installedNames {
			if strings.Contains(name, keyword) {
				return true
			}
		}
	}
	if _, ok := installedBundleIDs[strings.ToLower(signature.BundleID)]; ok {
		return true
	}
	return false
}

// installedDesktopAppIndex indexes only actual installed .app bundles (without
// Homebrew CLI formulas), so an installed CLI binary like /opt/homebrew/bin/docker
// is not mistaken for Docker.app, while an installed desktop app keeps its
// directories out of the Uninstalled Leftovers list.
func (s *Scanner) installedDesktopAppIndex(home string) (names, bundleIDs map[string]struct{}) {
	names = map[string]struct{}{}
	bundleIDs = map[string]struct{}{}
	var dirs []string
	if s.appDirs != nil {
		dirs = s.appDirs
	} else if !machineWide {
		dirs = []string{filepath.Join(home, "Applications")}
	} else {
		dirs = s.appInventoryDirs(home)
	}
	for _, path := range findAppBundles(dirs) {
		names[strings.ToLower(strings.TrimSuffix(baseName(path), filepath.Ext(path)))] = struct{}{}
		info := readBundleInfo(path)
		for _, value := range []string{info.identifier, info.displayName, info.bundleName} {
			if value != "" {
				bundleIDs[strings.ToLower(value)] = struct{}{}
			}
		}
	}
	return names, bundleIDs
}

// sharedToolPresent reports whether a CLI tool or alternative runtime that
// shares a dotdir (such as ~/.docker with docker CLI or OrbStack) is present.
func (s *Scanner) sharedToolPresent(home string, tools []string, installedNames, installedBundleIDs map[string]struct{}) bool {
	for _, tool := range tools {
		lower := strings.ToLower(tool)
		if _, ok := installedNames[lower]; ok {
			return true
		}
		for name := range installedNames {
			if strings.Contains(name, lower) {
				return true
			}
		}
		for bid := range installedBundleIDs {
			if strings.Contains(bid, lower) {
				return true
			}
		}
		// Alternative container runtimes (OrbStack / Colima) also keep their own
		// state dir in home even when installed outside standard app dirs.
		if (lower == "orbstack" || lower == "colima") && exists(filepath.Join(home, "."+lower)) {
			return true
		}
	}
	return false
}

// claimed reports whether path is already taken by, or contains, a path the
// scan already counted.
func claimed(claimedPaths map[string]struct{}, path string) bool {
	for existing := range claimedPaths {
		if withinPath(path, existing) || withinPath(existing, path) {
			return true
		}
	}
	return false
}

// uniqueOrphanID keeps row ids unique even when two directories share a name,
// by adding the root that found them before the name (S-12).
func uniqueOrphanID(used map[string]struct{}, id string) string {
	if _, exists := used[id]; !exists {
		used[id] = struct{}{}
		return id
	}
	for index := 2; ; index++ {
		candidate := id + "_" + itoa64(int64(index))
		if _, exists := used[candidate]; !exists {
			used[candidate] = struct{}{}
			return candidate
		}
	}
}

// ignoredPrefixes are the directories under ~/Library that belong to macOS or
// to an app the scanner would rather not call abandoned.
var ignoredPrefixes = []string{
	"com.apple.", "group.com.apple.", "apple", "cloudkit", "knowledge", "caches",
	"crashreporter", "geoservices", "addressbook", "facetime", "homekit", "safari",
	"spotlight", "google", "jetbrains", "mozilla", "microsoft",
	// macOS data, not leftovers: MobileSync, sync services, system agents and
	// the support folders the OS itself keeps under Application Support.
	"mobilesync", "syncservices", "appplaceholdersyncd", "contactsd",
	"icloud", "icdd", "icloudmailagent", "identityservicesd",
	"locationaccessstored", "networkserviceproxy", "privatecloudcomputed",
	"stickersd", "tipsd", "animoji", "app store", "appexit", "askpermission",
	"callhistorydb", "callhistorytransactions", "clouddocs", "controlcenter",
	"differentialprivacy", "dock", "fileprovider", "findmy", "firestore",
	"gk", "homeenergyd", "intelligenceflow", "isolatedstorage", "lifecycle",
	"passwords", "siritts", "stocks", "suggestions", "trial", "wallet", // ggignore: 目录名，不是密码
	"com.apple", "default.store", "devcert", "crash", "diagnosticreports",
	"cookies", "httpstorages", "saved application state", "preferences",
}

// ignored reports whether a directory belongs to macOS or to an app the
// scanner keeps.
func ignored(lower string) bool {
	for _, prefix := range ignoredPrefixes {
		if lower == prefix || strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	// Group containers are prefixed with the developer team id, e.g.
	// 243LU875E5.groups.com.apple.podcasts: the ".apple." marker identifies
	// Apple's own containers whatever the team id is.
	return strings.Contains(lower, ".apple.")
}

// scanUnclaimedContainers lists Library directories without a known owner.
// Name and bundle-id matching alone cannot establish that an app was removed.
func (s *Scanner) scanUnclaimedContainers(
	home string,
	claimedPaths map[string]struct{},
	installedNames, installedBundleIDs map[string]struct{},
	usedIDs map[string]struct{},
) []map[string]any {
	targets := []struct {
		path     string
		kind     string
		category string
		key      string
		minBytes int64
	}{
		{home + "/Library/Application Scripts", "config", "未归属应用脚本", "application_scripts", 0},
		{home + "/Library/WebKit", "config", "未归属 Web 数据", "webkit", 0},
		{home + "/Library/HTTPStorages", "config", "未归属网络存储", "httpstorages", 0},
		{home + "/Library/Cookies", "config", "未归属 Cookie", "cookies", 0},
		{home + "/Library/Preferences/ByHost", "config", "未归属偏好设置", "preferences_byhost", 0},
		{home + "/Library/Saved Application State", "cache", "未归属窗口状态", "saved_application_state", 0},
		{home + "/Library/LaunchAgents", "config", "未归属启动项", "launch_agents", 0},
		{home + "/Library/Logs/DiagnosticReports", "cache", "未归属诊断报告", "diagnostic_reports", 0},
		{home + "/Library/Application Support/CrashReporter", "cache", "未归属崩溃报告", "crash_reporter", 0},
		{home + "/Library/Application Support/com.apple.sharedfilelist/com.apple.LSSharedFileList.ApplicationRecentDocuments", "cache", "未归属最近项目", "recent_documents", 0},
		{home + "/Library/Containers", "config", "未归属沙盒数据", "containers", 15_000_000},
		{home + "/Library/Group Containers", "config", "未归属沙盒数据", "group_containers", 15_000_000},
		{home + "/Library/Application Support", "config", "未归属应用数据", "application_support", 15_000_000},
		{home + "/Library/Caches", "cache", "未归属缓存", "caches", 15_000_000},
	}

	found := []map[string]any{}
	claimedNow := make(map[string]struct{}, len(claimedPaths))
	for path := range claimedPaths {
		claimedNow[path] = struct{}{}
	}
	for _, target := range targets {
		added := 0
		entries := readDir(target.path)
		for _, entry := range entries {
			item := entry.name
			if strings.HasPrefix(item, ".") {
				continue
			}
			lower := strings.ToLower(item)
			if ignored(lower) || isSensitiveOrphan(lower) {
				continue
			}
			fullPath := filepath.Join(target.path, item)
			// A claimed parent (a catalog root, for example) claims its whole
			// subtree too, or the same bytes appear in both sections.
			if claimed(claimedNow, fullPath) {
				continue
			}
			if _, protected := s.scanProtection(fullPath); protected {
				continue
			}
			if s.matchesInstalled(lower, installedNames, installedBundleIDs) {
				continue
			}
			// Support and cache roots often group app data under the developer's
			// name (for example Citro Labs/ego lite). A parent directory cannot
			// be abandoned while an app's product directory beneath it is owned.
			if (target.key == "application_support" || target.key == "caches") && entry.isDir && s.hasInstalledSupportChild(fullPath, installedNames, installedBundleIDs) {
				continue
			}
			size := s.fastDirectorySize(fullPath, orphanFileCap)
			if size.bytes <= 0 && !size.partial || size.bytes < target.minBytes && !size.partial {
				continue
			}
			claimedNow[fullPath] = struct{}{}
			leftoverGB := plainGB(size.bytes)
			row := map[string]any{
				// Two roots can hold a directory with the same name, so the
				// root is part of the id (S-12).
				"id":              uniqueOrphanID(usedIDs, "orphan_"+target.key+"_"+item),
				"name":            item,
				"category":        target.category,
				"bundleId":        item,
				"statusText":      "归属未确认 · 待核对",
				"ownershipStatus": "unclaimed",
				"leftoverSizeGb":  leftoverGB,
				// A directory without a signature match is only a candidate:
				// it is shown, but the user has to select it (S-06).
				"checked": false,
				"impact":  "未匹配到已安装应用的名称或标识；目录可能属于共享厂商数据、外置卷或自定义安装位置，仅列为待核对候选，不能证明应用已卸载或数据已经弃用。",
				"partial": size.partial,
				"subpaths": []map[string]any{{
					"path":    s.relativize(fullPath),
					"kind":    target.kind,
					"size":    formatBytes(size.bytes),
					"sizeGb":  plainGB(size.bytes),
					"checked": false,
					"partial": size.partial,
				}},
			}
			if size.partial && size.bytes == 0 {
				sp := row["subpaths"].([]map[string]any)[0]
				sp["size"], sp["sizeGb"] = "未读取", nil
			}
			s.applyCleanupProtection(row)
			found = append(found, row)
			added++
			if added >= 18 || len(found) >= orphanCandidateLimit {
				break
			}
		}
		if len(found) >= orphanCandidateLimit {
			return found
		}
	}
	return found
}

// hasInstalledSupportChild checks known product paths and one directory level
// by exact app name or bundle identifier; a prefix does not establish ownership.
// An unreadable vendor folder cannot establish that its data is abandoned.
func (s *Scanner) hasInstalledSupportChild(path string, installedNames, installedBundleIDs map[string]struct{}) bool {
	// Stable product paths still identify the owner when its app bundle or
	// display name changes. Only a product directory that actually exists
	// beneath this vendor can establish ownership of the vendor parent.
	for bundleID := range installedBundleIDs {
		for _, root := range appSupportRoots(s.home, "", bundleID) {
			if !withinPath(root, path) {
				continue
			}
			info, err := os.Lstat(root)
			if err == nil && info.IsDir() {
				return true
			}
			if err != nil && !os.IsNotExist(err) {
				return true // an unreadable product cannot be ruled out
			}
		}
	}
	entries, err := readDirEntries(path)
	if err != nil {
		return true
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		lower := strings.ToLower(entry.Name())
		_, nameMatch := installedNames[lower]
		_, bundleMatch := installedBundleIDs[lower]
		if nameMatch || bundleMatch {
			return true
		}
	}
	return false
}

// matchesInstalled reports whether a directory name belongs to an installed
// app, by bundle identifier or, for a name long enough to be meaningful, by
// name. Matching is exact or a dotted/dashed prefix: the old bidirectional
// substring match treated every directory containing "app" as installed.
func (s *Scanner) matchesInstalled(
	lower string,
	installedNames, installedBundleIDs map[string]struct{},
) bool {
	if _, ok := installedBundleIDs[lower]; ok {
		return true
	}
	if _, ok := installedNames[lower]; ok {
		return true
	}
	for bundleID := range installedBundleIDs {
		if strings.HasPrefix(lower, bundleID+".") || strings.HasPrefix(lower, bundleID+"-") {
			return true
		}
		if strings.Contains(bundleID, ".") && strings.HasSuffix(lower, "."+bundleID) {
			return true
		}
		if vendor := bundleVendor(bundleID); vendor != "" && strings.HasPrefix(lower, vendor+".") {
			return true
		}
	}
	for name := range installedNames {
		if len(name) < 4 {
			continue
		}
		if strings.HasPrefix(lower, name+".") || strings.HasPrefix(lower, name+"-") || strings.HasPrefix(lower, name+"_") {
			return true
		}
	}
	return false
}

func bundleVendor(id string) string {
	parts := strings.Split(id, ".")
	if len(parts) < 3 {
		return ""
	}
	return strings.Join(parts[:2], ".")
}

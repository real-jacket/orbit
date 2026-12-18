package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mymoles/mole-studio/internal/fsread"
)

// Only product-owned support roots and app containers can absorb their partitions.
func (s *Scanner) safeAppCollapseRoot(root string, app uninstallApp, live bool) bool {
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	aliases := app.aliases
	if len(aliases) == 0 {
		aliases = []string{app.name, app.bundleID, strings.TrimSuffix(filepath.Base(app.path), filepath.Ext(app.path))}
	}
	owned := false
	for _, alias := range aliases {
		for _, candidate := range appSupportRoots(s.home, alias, app.bundleID) {
			owned = owned || strings.EqualFold(root, candidate)
		}
	}
	for _, id := range append(append([]string(nil), app.ids...), app.bundleID) {
		if !appResidualID(id) {
			continue
		}
		for _, parent := range []string{"Library/Containers", "Library/Application Support"} {
			if filepath.Dir(root) == filepath.Join(s.home, parent) && appIDEntry(strings.ToLower(filepath.Base(root)), strings.ToLower(id)) {
				owned = true
			}
		}
	}
	return owned && appDataAlias(filepath.Base(root), app.bundleID) && s.cleanupReasonAs(root, live, s.ownerRelaxFor(app)) == ""
}

// Rebuild partitions from disk at the move boundary. An omitted ordinary child,
// any protection or an identity check keeps the original selection unchanged.
func (s *Scanner) collapseUninstallPaths(raw []string, identities map[string]FileIdentity, plan *uninstallPlan) []string {
	plan.collapsedRoots = map[string]bool{}
	paths := make([]string, len(raw))
	for i, path := range raw {
		paths[i] = filepath.Clean(s.expand(path))
	}
	selected := func(path string) bool {
		for _, choice := range paths {
			if withinPath(path, choice) {
				return true
			}
		}
		return false
	}
	var roots []string
	for _, app := range plan.apps {
		if bundleNeedsAdmin(app.path) || s.cleanupReasonAs(app.path, true, nil) != "" || plan.sharedRemnants[app.path] {
			continue
		}
		var existingCaches []string
		for _, cache := range app.caches {
			if info, err := os.Lstat(cache); err == nil && (info.IsDir() || info.Mode().IsRegular()) && info.Mode()&os.ModeSymlink == 0 {
				existingCaches = append(existingCaches, cache)
			}
		}
		for _, root := range app.candidates {
			if selected(root) || !s.safeAppCollapseRoot(root, app, true) {
				continue
			}
			_, complete := partitionAppConfigChecked(root, existingCaches)
			if !complete {
				continue
			}
			covered := s.appCollapseTreeCovered(root, selected, s.ownerRelaxFor(app))
			for path := range identities {
				if withinPath(s.expand(path), root) {
					covered = false
				}
			}
			if covered {
				roots = append(roots, root)
			}
		}
	}
	if len(roots) == 0 {
		return raw
	}
	sort.Strings(roots)
	roots = uniqueAppPaths(roots)
	for _, root := range roots {
		plan.collapsedRoots[strings.ToLower(root)] = true
	}
	merged := make([]string, 0, len(paths))
	for i, path := range paths {
		covered := false
		for _, root := range roots {
			covered = covered || withinPath(path, root)
		}
		if !covered {
			merged = append(merged, raw[i])
		}
	}
	return append(merged, roots...)
}

func (p *uninstallPlan) validate(path string) string {
	for _, app := range p.apps {
		if withinPath(path, app.path) {
			continue
		}
		related := false
		for _, root := range app.candidates {
			related = related || withinPath(path, root)
		}
		if !related {
			continue
		}
		if p.sharedRemnants[app.path] {
			return sharedRemnantsReason
		}
		groupRoot := filepath.Join(p.s.home, "Library/Group Containers")
		if withinPath(path, groupRoot) && len(path) > len(groupRoot) {
			group := strings.SplitN(path[len(groupRoot)+1:], "/", 2)[0]
			if p.metadata == nil {
				return unverifiedAppGroupReason
			}
			if reason := p.metadata.groupReason(group, app, p.apps); reason != "" {
				return reason
			}
		}
		if !p.collapsedRoots[strings.ToLower(filepath.Clean(path))] {
			continue
		}
		selected := func(child string) bool {
			for _, raw := range p.paths {
				if withinPath(child, filepath.Clean(p.s.expand(raw))) {
					return true
				}
			}
			return false
		}
		if !p.s.appCollapseTreeCovered(path, selected, p.s.ownerRelaxFor(app)) {
			return "其中有未选中或受保护项目，或目录状态无法完整核验，保持原状"
		}
	}
	return ""
}

func (s *Scanner) appCollapseTreeCovered(root string, selected func(string) bool, relax func(string) bool) bool {
	var entries int
	var pacer fsread.ScanPacer
	var visit func(string, int) bool
	visit = func(path string, depth int) bool {
		entries++
		if entries > 100_000 || depth > 128 {
			return false
		}
		info, err := os.Lstat(path)
		if err != nil {
			return false
		}
		if _, protected := s.scanProtectionAs(path, relax); protected {
			return false
		}
		if appEntrySystemProtected(path, info) {
			return false
		}
		// Preserve links as opaque directory entries; their targets never move.
		if info.Mode()&os.ModeSymlink != 0 {
			return true
		}
		if !info.IsDir() {
			return info.Mode().IsRegular() && selected(path)
		}
		pacer.Pace()
		children, err := os.ReadDir(path)
		if err != nil {
			return false
		}
		if len(children) == 0 {
			return selected(path)
		}
		ordinaryChild := false
		for _, child := range children {
			ordinaryChild = ordinaryChild || child.Type()&os.ModeSymlink == 0
			if !visit(filepath.Join(path, child.Name()), depth+1) {
				return false
			}
		}
		// A link-only partition still needs selection, just like an empty directory.
		return ordinaryChild || selected(path)
	}
	covered := false
	fsread.WithBackgroundPriority(func() { covered = visit(root, 0) })
	return covered
}

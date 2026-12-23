package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The whitelist is scanner input, not a UI decoration: every place that decides
// what may be deleted asks for it here. It is cached between scans because the
// payload builders walk thousands of paths, and refreshed whenever the user
// edits it in the app.

// whitelistMu guards the cached policy; Shared is used from several goroutines
// (the window, the tray flyout, the 1.5s ticker).
var whitelistMu sync.RWMutex

// cachedWhitelist holds the last loaded policy per scanner home directory.
var cachedWhitelist = map[string]Whitelist{}

// whitelist returns the protection policy for this scanner's home.
func (s *Scanner) whitelist() Whitelist {
	whitelistMu.RLock()
	policy, ok := cachedWhitelist[s.home]
	whitelistMu.RUnlock()
	if ok {
		return policy
	}
	return s.refreshWhitelist()
}

// refreshWhitelist reloads the policy from disk and caches it.
func (s *Scanner) refreshWhitelist() Whitelist {
	policy := LoadWhitelist(s.home)
	whitelistMu.Lock()
	cachedWhitelist[s.home] = policy
	whitelistMu.Unlock()
	return policy
}

// Whitelisted reports whether path is protected by the current policy.
func (s *Scanner) Whitelisted(path string) bool {
	return s.whitelist().Protects(path)
}

// UserWhitelistPaths lists the entries the user can edit: the FINDER_METADATA
// sentinel is an instruction rather than a path, the safety patterns are merged
// back on every load so removing them could never stick, and composite "a & b"
// lines are split so the app can show and remove each path on its own.
func (s *Scanner) UserWhitelistPaths() []string {
	policy := s.whitelist()
	paths := []string{}
	for _, pattern := range policy.UserspacePatterns() {
		for _, part := range strings.Split(pattern, " & ") {
			part = strings.TrimSpace(part)
			if part != "" && !s.isSafetyWhitelistPattern(part) {
				paths = append(paths, part)
			}
		}
	}
	return paths
}

func (s *Scanner) isSafetyWhitelistPattern(pattern string) bool {
	for _, safety := range whitelistSafetyPatterns {
		if expandWhitelistPattern(safety, s.home) == pattern {
			return true
		}
	}
	return false
}

// readWhitelistFile returns the file mole reads. Without one, mole protects its
// default patterns, so the first edit starts from those instead of an empty
// list: otherwise adding one path would drop every default, and removing a
// default would change nothing.
func (s *Scanner) readWhitelistFile() (string, error) {
	data, err := os.ReadFile(WhitelistPath(s.home))
	if os.IsNotExist(err) {
		return strings.Join(whitelistDefaultPatterns, "\n") + "\n", nil
	}
	return string(data), err
}

// AddWhitelistEntry validates path and appends it to mole's whitelist file, so
// both the app and `mo` stop offering it as cleanable. The file keeps mole's
// one-path-per-line format.
func (s *Scanner) AddWhitelistEntry(raw string) (Whitelist, error) {
	policy, _, err := s.AddWhitelistEntryWithStatus(raw)
	return policy, err
}

// AddWhitelistEntryWithStatus behaves like AddWhitelistEntry and also reports
// whether the normalized entry was already present in the whitelist file.
func (s *Scanner) AddWhitelistEntryWithStatus(raw string) (Whitelist, bool, error) {
	entry, err := ValidateWhitelistEntry(raw, s.home)
	if err != nil {
		return s.whitelist(), false, err
	}
	if isWhitelistSentinel(entry) {
		if entry == finderMetadataSentinel {
			if err := s.ensureSafetyWhitelist(); err != nil {
				return s.whitelist(), false, err
			}
			return s.refreshWhitelist(), false, nil
		}
	}
	if s.isSafetyWhitelistPattern(entry) {
		return s.whitelist(), false, fmt.Errorf("这是保护 macOS 自身的条目，始终生效，无需重复添加")
	}
	path := WhitelistPath(s.home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return s.whitelist(), false, err
	}
	content, readErr := s.readWhitelistFile()
	if readErr != nil {
		return s.whitelist(), false, readErr
	}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		for _, part := range strings.Split(trimmed, " & ") {
			candidate, _, ok := normalizeWhitelistEntry(part, s.home)
			if ok && candidate == entry {
				return s.refreshWhitelist(), true, nil
			}
		}
	}
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += entry + "\n"
	if err := writeWhitelistAtomic(path, []byte(content)); err != nil {
		return s.whitelist(), false, err
	}
	return s.refreshWhitelist(), false, nil
}

// CleanWhitelistWarnings removes lines that fail mole's validation rules while
// preserving all valid entries, comments, blank lines and FINDER_METADATA.
func (s *Scanner) CleanWhitelistWarnings() (Whitelist, int, error) {
	path := WhitelistPath(s.home)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s.refreshWhitelist(), 0, nil
	}
	if err != nil {
		return s.whitelist(), 0, err
	}
	lines := strings.Split(string(data), "\n")
	kept := make([]string, 0, len(lines))
	removed := 0
	for _, line := range lines {
		_, warning, ok := normalizeWhitelistEntry(line, s.home)
		if !ok && warning != "" {
			removed++
			continue
		}
		kept = append(kept, line)
	}
	if removed == 0 {
		return s.refreshWhitelist(), 0, nil
	}
	content := strings.Join(kept, "\n")
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := writeWhitelistAtomic(path, []byte(content)); err != nil {
		return s.whitelist(), 0, err
	}
	return s.refreshWhitelist(), removed, nil
}

// RemoveWhitelistEntry deletes path from the whitelist file, including when it
// is one part of a composite "a & b" line.
func (s *Scanner) RemoveWhitelistEntry(raw string) (Whitelist, error) {
	entry, err := ValidateWhitelistEntry(raw, s.home)
	if err != nil {
		return s.whitelist(), err
	}
	if s.isSafetyWhitelistPattern(entry) {
		return s.whitelist(), fmt.Errorf("这是保护 macOS 自身的条目，始终生效，不能移除")
	}
	path := WhitelistPath(s.home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return s.whitelist(), err
	}
	data, readErr := s.readWhitelistFile()
	if readErr != nil {
		return s.whitelist(), readErr
	}
	lines := strings.Split(data, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			kept = append(kept, line)
			continue
		}
		parts := strings.Split(trimmed, " & ")
		remaining := make([]string, 0, len(parts))
		for _, part := range parts {
			candidate, _, ok := normalizeWhitelistEntry(part, s.home)
			if ok && candidate == entry {
				continue
			}
			remaining = append(remaining, strings.TrimSpace(part))
		}
		if len(remaining) == 0 {
			continue // the whole line went away
		}
		kept = append(kept, strings.Join(remaining, " & "))
	}
	content := strings.Join(kept, "\n")
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	if err := writeWhitelistAtomic(path, []byte(content)); err != nil {
		return s.whitelist(), err
	}
	return s.refreshWhitelist(), nil
}

// ensureSafetyWhitelist writes the always-on safety entries into the file, so
// they survive a user who replaced the file with their own list.
func (s *Scanner) ensureSafetyWhitelist() error {
	path := WhitelistPath(s.home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	content := string(data)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	added := false
	for _, pattern := range whitelistSafetyPatterns {
		expanded := expandWhitelistPattern(pattern, s.home)
		found := false
		for _, line := range strings.Split(content, "\n") {
			candidate, _, ok := normalizeWhitelistEntry(line, s.home)
			if ok && candidate == expanded {
				found = true
				break
			}
		}
		if !found {
			content += expanded + "\n"
			added = true
		}
	}
	if !added {
		return nil
	}
	return writeWhitelistAtomic(path, []byte(content))
}

// resolveWhitelistWriteTarget resolves a symlink chain for atomic replacement.
// Existing targets resolve via EvalSymlinks; dangling symlinks resolve hop by
// hop against the physical parent directory (capped at 40 hops). Loop or
// permission errors fail closed instead of overwriting the symlink.
func resolveWhitelistWriteTarget(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, nil
		}
		return "", err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return path, nil
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil && resolved != "" {
		return resolved, nil
	}
	if !os.IsNotExist(err) {
		return "", err
	}
	cur := path
	for hop := 0; hop < 40; hop++ {
		st, lerr := os.Lstat(cur)
		if os.IsNotExist(lerr) {
			return cur, nil
		}
		if lerr != nil {
			return "", lerr
		}
		if st.Mode()&os.ModeSymlink == 0 {
			return cur, nil
		}
		link, rerr := os.Readlink(cur)
		if rerr != nil {
			return "", rerr
		}
		if filepath.IsAbs(link) {
			cur = filepath.Clean(link)
			continue
		}
		parent := filepath.Dir(cur)
		if physParent, perr := filepath.EvalSymlinks(parent); perr == nil && physParent != "" {
			parent = physParent
		}
		cur = filepath.Clean(filepath.Join(parent, link))
	}
	return "", fmt.Errorf("符号链接层级过多：%s", path)
}

// writeWhitelistAtomic replaces the whitelist file atomically, writing through
// a symlink target when path is a symlink and preserving existing permissions.
// Ported from tw93/Mole V1.77.0 lib/manage/whitelist.sh
func writeWhitelistAtomic(path string, data []byte) error {
	target, err := resolveWhitelistWriteTarget(path)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(target); err == nil {
		mode = info.Mode().Perm()
	}
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".whitelist-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

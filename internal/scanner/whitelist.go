package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The clean whitelist lives in the same file mole reads, so an entry the user
// adds in either place protects the path everywhere. The rules below mirror
// mole's lib/core/base.sh (load_mole_whitelist) and
// lib/core/app_protection.sh (is_path_whitelisted) exactly: the app moved
// deletion from `mo` into its own trash implementation, so it has to enforce
// the same protections itself or a whitelisted path would be deleted anyway.

// finderMetadataSentinel stands for "never touch .DS_Store files". mole stores
// it as a bare word rather than a path, see FINDER_METADATA_SENTINEL.
const finderMetadataSentinel = "FINDER_METADATA"

// protectedWhitelistRoots are rejected with "Protected system path".
var protectedWhitelistRoots = []string{
	"/", "/System", "/bin", "/sbin", "/usr/bin", "/usr/sbin", "/etc", "/private/etc", "/var/db", "/private/var/db",
}

// whitelistDefaultPatterns mirrors DEFAULT_WHITELIST_PATTERNS: protections that
// apply while the user has no whitelist file of their own.
var whitelistDefaultPatterns = []string{
	"~/Library/Caches/ms-playwright*",
	"~/.gradle/caches/*",
	"~/.gradle/daemon/*",
	"~/.ollama/models/*",
	"~/Library/Caches/com.nssurge.surge-mac/*",
	"~/Library/Application Support/com.nssurge.surge-mac/*",
	"~/Library/Caches/org.R-project.R/R/renv/*",
	"~/Library/Caches/JetBrains*",
	"~/Library/Caches/com.jetbrains.toolbox*",
	"~/Library/Caches/tealdeer/tldr-pages",
	"~/Library/Application Support/JetBrains*",
	"~/Library/Caches/com.apple.finder",
	"~/Library/Mobile Documents*",
	finderMetadataSentinel,
}

// whitelistSafetyPatterns mirrors SAFETY_WHITELIST_PATTERNS: merged into every
// whitelist because removing these breaks macOS itself rather than costing a
// rebuild.
var whitelistSafetyPatterns = []string{
	finderMetadataSentinel,
	"~/Library/Caches/com.apple.FontRegistry*",
	"~/Library/Caches/com.apple.spotlight*",
	"~/Library/Caches/com.apple.Spotlight*",
	"~/Library/Caches/CloudKit*",
	"~/Library/Caches/pypoetry/virtualenvs*",
}

// WhitelistPath is the file mole and this app share.
func WhitelistPath(home string) string {
	return filepath.Join(home, ".config", "mole", "whitelist")
}

type whitelistEntry struct {
	raw        string
	normalized string
	hasGlob    bool
}

// Whitelist is the set of protection patterns in effect, plus whatever mole
// refused to load so the UI can show it.
type Whitelist struct {
	Patterns    []string
	Warnings    []string
	LoadError   string
	compiled    []whitelistEntry
	compiledPtr *string
	compiledLen int
}

func compileWhitelistEntries(patterns []string) []whitelistEntry {
	out := make([]whitelistEntry, 0, len(patterns))
	for _, pattern := range patterns {
		if pattern == finderMetadataSentinel {
			continue
		}
		norm := normalizeWhitelistTarget(pattern)
		out = append(out, whitelistEntry{
			raw:        pattern,
			normalized: norm,
			hasGlob:    strings.ContainsAny(norm, "*?["),
		})
	}
	return out
}

// ProtectsFinderMetadata reports whether .DS_Store cleanup must be skipped.
func (w Whitelist) ProtectsFinderMetadata() bool {
	for _, pattern := range w.Patterns {
		if pattern == finderMetadataSentinel {
			return true
		}
	}
	return false
}

// UserspacePatterns is the list to show in the UI: the sentinel is an
// instruction, not a path, so it is reported separately.
func (w Whitelist) UserspacePatterns() []string {
	out := make([]string, 0, len(w.Patterns))
	for _, pattern := range w.Patterns {
		if pattern == finderMetadataSentinel {
			continue
		}
		out = append(out, pattern)
	}
	return out
}

// LoadWhitelist reads home's whitelist with mole's validation rules. A missing
// file falls back to the defaults; the safety patterns are always merged.
func LoadWhitelist(home string) Whitelist {
	whitelist := Whitelist{}
	file, err := os.ReadFile(WhitelistPath(home))
	if err != nil {
		if !os.IsNotExist(err) {
			whitelist.LoadError = "无法读取白名单，已停止清理：" + err.Error()
			whitelist.Warnings = append(whitelist.Warnings, whitelist.LoadError)
		}
		for _, pattern := range whitelistDefaultPatterns {
			whitelist.Patterns = append(whitelist.Patterns, expandWhitelistPattern(pattern, home))
		}
	} else {
		for _, line := range strings.Split(string(file), "\n") {
			pattern, warning, ok := normalizeWhitelistEntry(line, home)
			if !ok {
				if warning != "" {
					whitelist.Warnings = append(whitelist.Warnings, warning)
				}
				continue
			}
			if containsString(whitelist.Patterns, pattern) {
				continue
			}
			whitelist.Patterns = append(whitelist.Patterns, pattern)
		}
	}
	for _, pattern := range whitelistSafetyPatterns {
		expanded := expandWhitelistPattern(pattern, home)
		if !containsString(whitelist.Patterns, expanded) {
			whitelist.Patterns = append(whitelist.Patterns, expanded)
		}
	}
	whitelist.compiled = compileWhitelistEntries(whitelist.Patterns)
	if len(whitelist.Patterns) > 0 {
		whitelist.compiledPtr = &whitelist.Patterns[0]
		whitelist.compiledLen = len(whitelist.Patterns)
	}
	return whitelist
}

// ValidateWhitelistEntry checks one entry the way LoadWhitelist would, so the
// app never writes a line mole would reject.
func ValidateWhitelistEntry(raw, home string) (string, error) {
	pattern, warning, ok := normalizeWhitelistEntry(raw, home)
	if !ok {
		if warning == "" {
			warning = "条目为空"
		}
		return "", fmt.Errorf("%s", warning)
	}
	return pattern, nil
}

// normalizeWhitelistEntry applies mole's per-line rules. ok is false for
// comments and blank lines (warning is empty then) and for rejected entries.
func normalizeWhitelistEntry(line, home string) (pattern, warning string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	line = expandWhitelistPattern(line, home)
	if strings.Contains(line, "..") {
		return "", "路径不能包含 ..：" + line, false
	}
	if line != finderMetadataSentinel {
		if strings.ContainsFunc(line, isControlRune) {
			return "", "路径格式无效：" + line, false
		}
		if !strings.HasPrefix(line, "/") {
			return "", "必须是绝对路径：" + line, false
		}
	}
	if strings.Contains(line, "//") {
		return "", "路径包含连续斜杠：" + line, false
	}
	if len(line) > 1 {
		line = strings.TrimRight(line, "/")
	}
	if isProtectedWhitelistRoot(line) {
		return "", "受保护的系统路径：" + line, false
	}
	return line, "", true
}

// expandWhitelistPattern replaces a leading ~ and $HOME with home.
func expandWhitelistPattern(pattern, home string) string {
	if strings.HasPrefix(pattern, "~") {
		pattern = home + strings.TrimPrefix(pattern, "~")
	}
	pattern = strings.ReplaceAll(pattern, "${HOME}", home)
	pattern = strings.ReplaceAll(pattern, "$HOME", home)
	return pattern
}

// isProtectedWhitelistRoot reports whether path is one of the roots mole refuses
// to whitelist, or a child of one. Case-insensitive so APFS aliases cannot bypass it.
func isProtectedWhitelistRoot(path string) bool {
	for _, root := range protectedWhitelistRoots {
		if strings.EqualFold(path, root) {
			return true
		}
		if root != "/" && withinPath(path, root) {
			return true
		}
	}
	return false
}

// isControlRune reports whether r is a control character.
func isControlRune(r rune) bool {
	return r < 0x20 || r == 0x7f
}

// containsString reports whether values holds value.
func containsString(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

// Protection explains why a path is protected.
type Protection struct {
	// Pattern is the whitelist entry that covers the path.
	Pattern string
	// Descendant is true when the path is only protected because one of its
	// children is: the path itself may still be cleaned, one child at a time,
	// but it may never be moved as a whole.
	Descendant bool
	Reason     string
}

// Protection reports whether path is covered by a pattern and how. Callers that
// delete need this distinction: "protected because a child is" means the folder
// must be cleaned by contents rather than moved as a whole.
func (w Whitelist) Protection(path string) (Protection, bool) {
	if w.LoadError != "" {
		return Protection{Reason: w.LoadError}, true
	}
	if path == "" {
		return Protection{}, false
	}
	target := normalizeWhitelistTarget(path)
	descendant := Protection{}
	if len(w.compiled) > 0 && len(w.Patterns) == w.compiledLen && len(w.Patterns) > 0 && &w.Patterns[0] == w.compiledPtr {
		for _, entry := range w.compiled {
			candidate := entry.normalized
			if target == candidate || (entry.hasGlob && matchMoleGlob(candidate, target)) {
				return Protection{Pattern: entry.raw}, true
			}
			if len(candidate) > len(target) && candidate[len(target)] == '/' && strings.HasPrefix(candidate, target) {
				if !descendant.Descendant {
					descendant = Protection{Pattern: entry.raw, Descendant: true}
				}
			}
			if !entry.hasGlob && len(target) > len(candidate) && target[len(candidate)] == '/' && strings.HasPrefix(target, candidate) {
				return Protection{Pattern: entry.raw}, true
			}
		}
		return descendant, descendant.Descendant
	}
	for _, pattern := range w.Patterns {
		if pattern == finderMetadataSentinel {
			continue
		}
		candidate := normalizeWhitelistTarget(pattern)
		hasGlob := strings.ContainsAny(candidate, "*?[")
		if target == candidate || (hasGlob && matchMoleGlob(candidate, target)) {
			return Protection{Pattern: pattern}, true
		}
		// The target is a parent of a protected path: it may not be moved
		// whole, because that would take the protected child with it.
		if len(candidate) > len(target) && candidate[len(target)] == '/' && strings.HasPrefix(candidate, target) {
			if !descendant.Descendant {
				descendant = Protection{Pattern: pattern, Descendant: true}
			}
		}
		if !hasGlob && len(target) > len(candidate) && target[len(candidate)] == '/' && strings.HasPrefix(target, candidate) {
			return Protection{Pattern: pattern}, true
		}
	}
	return descendant, descendant.Descendant
}

// Protects reports whether path is covered by one of the patterns. It follows
// mole: exact match, glob match, a path that is the parent of a pattern, and a
// path under a pattern that has no glob.
func (w Whitelist) Protects(path string) bool {
	_, protected := w.Protection(path)
	return protected
}

// normalizeWhitelistTarget also folds case on macOS so APFS aliases cannot bypass protection.
func normalizeWhitelistTarget(path string) string {
	for strings.Contains(path, "//") {
		path = strings.ReplaceAll(path, "//", "/")
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
		if path == "" {
			path = "/"
		}
	}
	if runtime.GOOS == "darwin" {
		// Fast path: avoid allocating if already lowercase ASCII.
		for i := 0; i < len(path); i++ {
			c := path[i]
			if (c >= 'A' && c <= 'Z') || c >= 0x80 {
				return strings.ToLower(path)
			}
		}
	}
	return path
}

// matchMoleGlob matches name against a shell-style pattern where * also matches
// slashes, which is what bash's [[ $name == $pattern ]] does in mole.
// Iterative two-pointer matching guarantees O(len(pattern)*len(name)) worst-case
// time and zero heap allocations.
func matchMoleGlob(pattern, name string) bool {
	pi, ni := 0, 0
	starIdx, matchIdx := -1, 0
	for ni < len(name) {
		if pi < len(pattern) {
			switch pattern[pi] {
			case '*':
				starIdx = pi
				pi++
				matchIdx = ni
				continue
			case '?':
				pi++
				ni++
				continue
			case '[':
				if closing := strings.IndexByte(pattern[pi+1:], ']'); closing >= 0 {
					if matchGlobClass(pattern[pi+1:pi+1+closing], name[ni]) {
						pi += closing + 2
						ni++
						continue
					}
				} else if name[ni] == '[' {
					pi++
					ni++
					continue
				}
			default:
				if pattern[pi] == name[ni] {
					pi++
					ni++
					continue
				}
			}
		}
		if starIdx != -1 {
			pi = starIdx + 1
			matchIdx++
			ni = matchIdx
			continue
		}
		return false
	}
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}
	return pi == len(pattern)
}

// matchGlobClass matches one byte against a [..] character class.
func matchGlobClass(class string, value byte) bool {
	negated := false
	if strings.HasPrefix(class, "!") || strings.HasPrefix(class, "^") {
		negated = true
		class = class[1:]
	}
	matched := false
	for i := 0; i < len(class); i++ {
		if i+2 < len(class) && class[i+1] == '-' {
			if value >= class[i] && value <= class[i+2] {
				matched = true
			}
			i += 2
			continue
		}
		if class[i] == value {
			matched = true
		}
	}
	return matched != negated
}

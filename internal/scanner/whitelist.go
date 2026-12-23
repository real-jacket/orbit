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

// finderMetadataSentinel and dsStoreSentinel are bare-word instructions mole
// stores in the shared whitelist file rather than filesystem paths.
const (
	finderMetadataSentinel = "FINDER_METADATA"
	dsStoreSentinel        = "DS_STORE"
)

func isWhitelistSentinel(entry string) bool {
	return entry == finderMetadataSentinel || entry == dsStoreSentinel
}

// protectedWhitelistRoots are rejected with "Protected system path".
var protectedWhitelistRoots = []string{
	"/", "/System", "/bin", "/sbin", "/usr/bin", "/usr/sbin", "/etc", "/private/etc", "/var/db", "/private/var/db",
}

// whitelistDefaultPatterns mirrors DEFAULT_WHITELIST_PATTERNS: protections that
// apply while the user has no whitelist file of their own.
// Ported from tw93/Mole V1.77.0 lib/core/base.sh DEFAULT_WHITELIST_PATTERNS
var whitelistDefaultPatterns = []string{
	"~/Library/Caches/ms-playwright",
	"~/.gradle/caches/*",
	"~/.gradle/daemon/*",
	"~/.ollama/models/*",
	"~/Library/Caches/com.nssurge.surge-mac/*",
	"~/Library/Application Support/com.nssurge.surge-mac/*",
	"~/Library/Caches/org.R-project.R/R/renv/*",
	"~/Library/Caches/JetBrains*",
	"~/Library/Caches/com.jetbrains.toolbox*",
	"~/Library/Caches/tealdeer/tldr-pages",
	"~/Library/Caches/tlrc",
	"~/Library/Application Support/JetBrains*",
	"~/Library/Caches/com.apple.finder",
	"~/Library/Mobile Documents*",
	finderMetadataSentinel,
}

// whitelistSafetyPatterns mirrors SAFETY_WHITELIST_PATTERNS: merged into every
// whitelist because removing these breaks macOS itself rather than costing a
// rebuild.
// Ported from tw93/Mole V1.76.0 lib/core/base.sh SAFETY_WHITELIST_PATTERNS
var whitelistSafetyPatterns = []string{
	finderMetadataSentinel,
	"~/Library/Caches/com.apple.FontRegistry*",
	"~/Library/Caches/com.apple.spotlight*",
	"~/Library/Caches/com.apple.Spotlight*",
	"~/Library/Caches/CloudKit*",
	"~/Library/Caches/pypoetry/virtualenvs*",
	"~/Library/Caches/pdm/packages*",
	"~/Library/Caches/pdm/plugins*",
}

// WhitelistPath is the file mole and this app share.
func WhitelistPath(home string) string {
	return filepath.Join(home, ".config", "mole", "whitelist")
}

type whitelistEntry struct {
	raw        string
	normalized string
	hasGlob    bool
	hasClass   bool
	segments   []string
	foldedSegs []string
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

func compileWhitelistEntry(pattern string) whitelistEntry {
	cleaned := cleanWhitelistPath(pattern)
	hasGlob := strings.ContainsAny(cleaned, "*?[\\")
	hasClass := strings.ContainsRune(cleaned, '[')
	entry := whitelistEntry{
		raw:        pattern,
		normalized: foldWhitelistPath(cleaned),
		hasGlob:    hasGlob,
		hasClass:   hasClass,
	}
	if hasGlob {
		entry.segments = splitWhitelistSegments(cleaned)
		entry.foldedSegs = make([]string, len(entry.segments))
		for i, seg := range entry.segments {
			if strings.ContainsRune(seg, '[') {
				entry.foldedSegs[i] = seg
			} else {
				entry.foldedSegs[i] = foldWhitelistPath(seg)
			}
		}
	}
	return entry
}

func compileWhitelistEntries(patterns []string) []whitelistEntry {
	out := make([]whitelistEntry, 0, len(patterns))
	for _, pattern := range patterns {
		if isWhitelistSentinel(pattern) {
			continue
		}
		out = append(out, compileWhitelistEntry(pattern))
	}
	return out
}

// ProtectsFinderMetadata reports whether Finder metadata / .DS_Store cleanup must be skipped.
func (w Whitelist) ProtectsFinderMetadata() bool {
	for _, pattern := range w.Patterns {
		if isWhitelistSentinel(pattern) {
			return true
		}
	}
	return false
}

// UserspacePatterns is the list to show in the UI: sentinels are instructions,
// not paths, so they are reported separately.
func (w Whitelist) UserspacePatterns() []string {
	out := make([]string, 0, len(w.Patterns))
	for _, pattern := range w.Patterns {
		if isWhitelistSentinel(pattern) {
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
	if !isWhitelistSentinel(line) {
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
	// Ported from tw93/Mole V1.76.0 lib/core/base.sh: narrow legacy default
	// ms-playwright* consistently across load, add, and remove so idle
	// ms-playwright-mcp cache leaves remain reachable while ms-playwright-go
	// and ms-playwright-mcp stay protected by safety.go.
	if home != "" && strings.EqualFold(line, filepath.Join(home, "Library/Caches/ms-playwright*")) {
		line = filepath.Join(home, "Library/Caches/ms-playwright")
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
// Ported from tw93/Mole V1.77.0 lib/core/app_protection.sh is_path_whitelisted
func (w Whitelist) Protection(path string) (Protection, bool) {
	if w.LoadError != "" {
		return Protection{Reason: w.LoadError}, true
	}
	if path == "" {
		return Protection{}, false
	}
	exactTarget := cleanWhitelistPath(path)
	foldedTarget := foldWhitelistPath(exactTarget)
	var exactSegs, foldedSegs []string
	descendant := Protection{}
	checkEntry := func(entry whitelistEntry) (Protection, bool) {
		if !entry.hasGlob {
			candidate := entry.normalized
			if foldedTarget == candidate {
				return Protection{Pattern: entry.raw}, true
			}
			if len(candidate) > len(foldedTarget) && candidate[len(foldedTarget)] == '/' && strings.HasPrefix(candidate, foldedTarget) {
				if !descendant.Descendant {
					descendant = Protection{Pattern: entry.raw, Descendant: true}
				}
				return Protection{}, false
			}
			if len(foldedTarget) > len(candidate) && foldedTarget[len(candidate)] == '/' && strings.HasPrefix(foldedTarget, candidate) {
				return Protection{Pattern: entry.raw}, true
			}
			return Protection{}, false
		}
		if exactSegs == nil {
			exactSegs = splitWhitelistSegments(exactTarget)
			foldedSegs = splitWhitelistSegments(foldedTarget)
		}
		match, isAncestor := matchWhitelistSegments(entry.foldedSegs, exactSegs, foldedSegs)
		if match {
			return Protection{Pattern: entry.raw}, true
		}
		if isAncestor && !descendant.Descendant {
			descendant = Protection{Pattern: entry.raw, Descendant: true}
		}
		return Protection{}, false
	}
	if len(w.compiled) > 0 && len(w.Patterns) == w.compiledLen && len(w.Patterns) > 0 && &w.Patterns[0] == w.compiledPtr {
		for _, entry := range w.compiled {
			if p, ok := checkEntry(entry); ok {
				return p, true
			}
		}
		return descendant, descendant.Descendant
	}
	for _, pattern := range w.Patterns {
		if isWhitelistSentinel(pattern) {
			continue
		}
		if p, ok := checkEntry(compileWhitelistEntry(pattern)); ok {
			return p, true
		}
	}
	return descendant, descendant.Descendant
}

// Protects reports whether path is covered by one of the patterns. It follows
// mole: exact match, glob match, a path that is the parent of a pattern, and a
// path under a pattern (including glob patterns).
func (w Whitelist) Protects(path string) bool {
	_, protected := w.Protection(path)
	return protected
}

func cleanWhitelistPath(path string) string {
	for strings.Contains(path, "//") {
		path = strings.ReplaceAll(path, "//", "/")
	}
	if len(path) > 1 {
		path = strings.TrimRight(path, "/")
		if path == "" {
			path = "/"
		}
	}
	return path
}

// foldWhitelistPath folds case on macOS so APFS aliases cannot bypass
// protection; character-class segments are kept exact separately.
func foldWhitelistPath(path string) string {
	if runtime.GOOS == "darwin" {
		return fastLowerASCII(path)
	}
	return path
}

// normalizeWhitelistTarget also folds case on macOS so APFS aliases cannot bypass protection.
func normalizeWhitelistTarget(path string) string {
	return foldWhitelistPath(cleanWhitelistPath(path))
}

func splitWhitelistSegments(path string) []string {
	trimmed := strings.TrimPrefix(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

// matchWhitelistSegments matches a segmented glob pattern against a target path.
// direct=true means target matches pattern itself or lies beneath a matched path.
// ancestor=true means target is an ancestor of a path that pattern could match.
func matchWhitelistSegments(patSegs, exactTarget, foldedTarget []string) (direct, ancestor bool) {
	if len(patSegs) == 0 {
		return len(exactTarget) == 0, false
	}
	if len(exactTarget) == 0 {
		return false, true
	}
	// Iterative DP over pattern segment index pi (0..P) and target segment index ti (0..T).
	P, T := len(patSegs), len(exactTarget)
	dp := make([]bool, P+1)
	dp[0] = true
	// Leading ** can consume zero target segments.
	for pi := 0; pi < P && patSegs[pi] == "**"; pi++ {
		dp[pi+1] = true
	}
	for ti := 0; ti < T; ti++ {
		next := make([]bool, P+1)
		for pi := 0; pi < P; pi++ {
			if !dp[pi] {
				continue
			}
			seg := patSegs[pi]
			if seg == "**" {
				// ** consumes current target segment (stay on pi) or completes at pi+1.
				next[pi] = true
				next[pi+1] = true
				continue
			}
			targetSeg := foldedTarget[ti]
			if strings.ContainsRune(seg, '[') {
				targetSeg = exactTarget[ti]
			}
			if matchMoleGlobSegment(seg, targetSeg) {
				next[pi+1] = true
			}
		}
		// Propagate zero-segment ** transitions in next.
		for pi := 0; pi < P; pi++ {
			if next[pi] && patSegs[pi] == "**" {
				next[pi+1] = true
			}
		}
		if next[P] {
			// Matched full pattern at target prefix exactTarget[:ti+1]; either exact or descendant.
			return true, false
		}
		dp = next
	}
	if dp[P] {
		return true, false
	}
	// If any prefix state pi < P is reachable after consuming all target segments,
	// target is an ancestor of paths matched by the remaining pattern segments.
	for pi := 0; pi < P; pi++ {
		if dp[pi] {
			return false, true
		}
	}
	return false, false
}

// matchMoleGlobSegment matches one path segment against a shell-style pattern
// with *, ?, [...] and backslash escapes. Does not cross '/'.
func matchMoleGlobSegment(pattern, name string) bool {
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
			case '\\':
				if pi+1 < len(pattern) {
					if pattern[pi+1] == name[ni] {
						pi += 2
						ni++
						continue
					}
				} else if name[ni] == '\\' {
					pi++
					ni++
					continue
				}
			case '[':
				if closing := findGlobClassEnd(pattern, pi+1); closing >= 0 {
					if matchGlobClass(pattern[pi+1:closing], name[ni]) {
						pi = closing + 1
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

func findGlobClassEnd(pattern string, start int) int {
	i := start
	if i < len(pattern) && (pattern[i] == '!' || pattern[i] == '^') {
		i++
	}
	if i < len(pattern) && pattern[i] == ']' {
		i++
	}
	for ; i < len(pattern); i++ {
		if pattern[i] == '\\' && i+1 < len(pattern) {
			i++
			continue
		}
		if pattern[i] == ']' {
			return i
		}
	}
	return -1
}

// matchMoleGlob keeps backwards compatibility for any internal caller matching
// flat strings against shell globs.
func matchMoleGlob(pattern, name string) bool {
	return matchMoleGlobSegment(pattern, name)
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
		ch := class[i]
		if ch == '\\' && i+1 < len(class) {
			i++
			ch = class[i]
		}
		if i+2 < len(class) && class[i+1] == '-' {
			end := class[i+2]
			next := i + 2
			if end == '\\' && i+3 < len(class) {
				end = class[i+3]
				next = i + 3
			}
			if value >= ch && value <= end {
				matched = true
			}
			i = next
			continue
		}
		if ch == value {
			matched = true
		}
	}
	return matched != negated
}

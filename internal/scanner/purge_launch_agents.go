package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Ported from tw93/Mole V1.76.0 lib/clean/project.sh purge_artifact_launch_agent_protected
var launchAgentRuntimeArtifactNames = map[string]bool{
	"node_modules": true, "venv": true, ".venv": true, "dist": true, "build": true,
	"target": true, ".next": true, ".nuxt": true, ".output": true,
	"bin": true, ".build": true, "Pods": true, "vendor": true,
}

type launchAgentPurgeSnapshot struct {
	fingerprint string
	err         string
	refs        []string
}

var (
	launchAgentPurgeMu    sync.Mutex
	launchAgentPurgeCache = map[string]launchAgentPurgeSnapshot{}
)

type launchAgentPlist struct {
	Program              string
	ProgramArguments     []string
	WorkingDirectory     string
	EnvironmentVariables map[string]string
}

func (s *Scanner) launchAgentPurgeState() launchAgentPurgeSnapshot {
	dir := filepath.Join(s.home, "Library", "LaunchAgents")
	fp, errStr := launchAgentsFingerprint(dir)
	if errStr != "" {
		return launchAgentPurgeSnapshot{err: errStr}
	}
	if fp == "absent" {
		return launchAgentPurgeSnapshot{fingerprint: fp}
	}
	launchAgentPurgeMu.Lock()
	cached, ok := launchAgentPurgeCache[dir]
	launchAgentPurgeMu.Unlock()
	if ok && cached.fingerprint == fp && cached.err == "" {
		return cached
	}
	snap := s.buildLaunchAgentPurgeSnapshot(dir, fp)
	if snap.err == "" {
		launchAgentPurgeMu.Lock()
		launchAgentPurgeCache[dir] = snap
		launchAgentPurgeMu.Unlock()
	}
	return snap
}

func launchAgentsFingerprint(dir string) (string, string) {
	info, err := os.Lstat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return "absent", ""
		}
		return "", "无法读取 ~/Library/LaunchAgents，为保护定时或自启服务暂缓清理"
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", "无法核验 ~/Library/LaunchAgents 目录，为保护定时或自启服务暂缓清理"
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "无法读取 ~/Library/LaunchAgents，为保护定时或自启服务暂缓清理"
	}
	var parts []string
	parts = append(parts, statFingerprint("dir", info))
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".plist") {
			continue
		}
		p := filepath.Join(dir, entry.Name())
		linfo, err := os.Lstat(p)
		if err != nil {
			return "", "无法读取 LaunchAgent 属性，为保护自启服务暂缓清理"
		}
		part := statFingerprint(entry.Name(), linfo)
		if linfo.Mode()&os.ModeSymlink != 0 {
			if target, err := os.Stat(p); err == nil {
				part += "->" + statFingerprint("t", target)
			} else {
				part += "->dangling"
			}
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "|"), ""
}

func statFingerprint(label string, info os.FileInfo) string {
	var ctime int64
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		ctime = st.Ctimespec.Sec*1e9 + st.Ctimespec.Nsec
	}
	return fmt.Sprintf("%s:%d:%d:%d:%d", label, info.Mode(), info.Size(), info.ModTime().UnixNano(), ctime)
}

func (s *Scanner) buildLaunchAgentPurgeSnapshot(dir, fp string) launchAgentPurgeSnapshot {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return launchAgentPurgeSnapshot{err: "无法读取 ~/Library/LaunchAgents，为保护定时或自启服务暂缓清理"}
	}
	seen := map[string]bool{}
	var refs []string
	addRef := func(raw string) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return
		}
		if strings.HasPrefix(raw, "~/") {
			raw = filepath.Join(s.home, raw[2:])
		}
		if !filepath.IsAbs(raw) {
			return
		}
		cleaned := filepath.Clean(raw)
		for _, candidate := range []string{cleaned, resolveExistingCanonical(cleaned)} {
			if candidate == "" || candidate == "/" {
				continue
			}
			key := strings.ToLower(candidate)
			if !seen[key] {
				seen[key] = true
				refs = append(refs, candidate)
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".plist") {
			continue
		}
		if ctx.Err() != nil {
			return launchAgentPurgeSnapshot{err: "核验 LaunchAgents 超时，为保护自启服务暂缓清理"}
		}
		p := filepath.Join(dir, entry.Name())
		info, err := os.Stat(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue // dangling symlink has no target plist
			}
			return launchAgentPurgeSnapshot{err: "无法读取 LaunchAgent 配置，为保护自启服务暂缓清理"}
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return launchAgentPurgeSnapshot{err: "无法读取 LaunchAgent 配置，为保护自启服务暂缓清理"}
		}
		pl, err := s.parseLaunchAgentPlist(ctx, p, data)
		if err != nil {
			if err == errCorruptLaunchAgentPlist {
				continue
			}
			return launchAgentPurgeSnapshot{err: "无法解析 LaunchAgent 配置，为保护自启服务暂缓清理"}
		}
		addRef(pl.Program)
		for _, arg := range pl.ProgramArguments {
			addRef(arg)
		}
		addRef(pl.WorkingDirectory)
		for _, envKey := range []string{"PATH", "PYTHONPATH", "VIRTUAL_ENV", "NODE_PATH"} {
			if val := pl.EnvironmentVariables[envKey]; val != "" {
				for _, seg := range strings.Split(val, ":") {
					addRef(seg)
				}
			}
		}
	}
	return launchAgentPurgeSnapshot{fingerprint: fp, refs: refs}
}

var errCorruptLaunchAgentPlist = fmt.Errorf("corrupt launch agent plist")

// parseLaunchAgentPlist parses XML directly and converts binary/OpenStep plists
// through `plutil -convert xml1` instead of JSON so plists containing <date>,
// <data>, or non-string environment values are never silently dropped.
func (s *Scanner) parseLaunchAgentPlist(ctx context.Context, path string, data []byte) (launchAgentPlist, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return launchAgentPlist{}, errCorruptLaunchAgentPlist
	}
	if bytes.HasPrefix(trimmed, []byte("{")) {
		return parseLaunchAgentJSON(trimmed)
	}
	xmlBytes := data
	if !bytes.Contains(trimmed[:min(len(trimmed), 256)], []byte("<plist")) {
		out, err := s.runCmd(ctx, "", "/usr/bin/plutil", "-convert", "xml1", "-o", "-", "--", path)
		if err != nil {
			if isPlutilLintFailure(err) {
				return launchAgentPlist{}, errCorruptLaunchAgentPlist
			}
			return launchAgentPlist{}, err
		}
		xmlBytes = []byte(out)
		if bytes.HasPrefix(bytes.TrimSpace(xmlBytes), []byte("{")) {
			return parseLaunchAgentJSON(xmlBytes)
		}
	}
	return parseLaunchAgentXML(xmlBytes)
}

func parseLaunchAgentJSON(data []byte) (launchAgentPlist, error) {
	var raw struct {
		Program              string         `json:"Program"`
		ProgramArguments     []any          `json:"ProgramArguments"`
		WorkingDirectory     string         `json:"WorkingDirectory"`
		EnvironmentVariables map[string]any `json:"EnvironmentVariables"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return launchAgentPlist{}, errCorruptLaunchAgentPlist
	}
	pl := launchAgentPlist{
		Program:              raw.Program,
		WorkingDirectory:     raw.WorkingDirectory,
		EnvironmentVariables: map[string]string{},
	}
	for _, a := range raw.ProgramArguments {
		if str, ok := a.(string); ok {
			pl.ProgramArguments = append(pl.ProgramArguments, str)
		}
	}
	for k, v := range raw.EnvironmentVariables {
		if str, ok := v.(string); ok {
			pl.EnvironmentVariables[k] = str
		}
	}
	return pl, nil
}

// parseLaunchAgentXML extracts top-level Program, ProgramArguments,
// WorkingDirectory, and string entries of EnvironmentVariables while safely
// skipping <data>, <date>, <integer>, <real>, <true/>, <false/> and nested dicts.
func parseLaunchAgentXML(data []byte) (launchAgentPlist, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	pl := launchAgentPlist{EnvironmentVariables: map[string]string{}}
	// Advance to top-level <dict>.
	foundDict := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return launchAgentPlist{}, errCorruptLaunchAgentPlist
		}
		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "dict" {
			foundDict = true
			break
		}
	}
	if !foundDict {
		return launchAgentPlist{}, errCorruptLaunchAgentPlist
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return launchAgentPlist{}, errCorruptLaunchAgentPlist
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "dict" {
				return pl, nil
			}
		case xml.StartElement:
			if t.Name.Local != "key" {
				if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
				continue
			}
			var key string
			if err := dec.DecodeElement(&key, &t); err != nil {
				return launchAgentPlist{}, errCorruptLaunchAgentPlist
			}
			valStart, ok, err := nextStartElement(dec)
			if err != nil {
				return launchAgentPlist{}, errCorruptLaunchAgentPlist
			}
			if !ok {
				return pl, nil
			}
			switch key {
			case "Program":
				if valStart.Name.Local == "string" {
					_ = dec.DecodeElement(&pl.Program, &valStart)
				} else if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
			case "WorkingDirectory":
				if valStart.Name.Local == "string" {
					_ = dec.DecodeElement(&pl.WorkingDirectory, &valStart)
				} else if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
			case "ProgramArguments":
				if valStart.Name.Local == "array" {
					args, err := decodeXMLStringArray(dec)
					if err != nil {
						return launchAgentPlist{}, errCorruptLaunchAgentPlist
					}
					pl.ProgramArguments = args
				} else if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
			case "EnvironmentVariables":
				if valStart.Name.Local == "dict" {
					env, err := decodeXMLStringDict(dec)
					if err != nil {
						return launchAgentPlist{}, errCorruptLaunchAgentPlist
					}
					pl.EnvironmentVariables = env
				} else if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
			default:
				if err := dec.Skip(); err != nil {
					return launchAgentPlist{}, errCorruptLaunchAgentPlist
				}
			}
		}
	}
}

func nextStartElement(dec *xml.Decoder) (xml.StartElement, bool, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return xml.StartElement{}, false, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			return t, true, nil
		case xml.EndElement:
			return xml.StartElement{}, false, nil
		}
	}
}

func decodeXMLStringArray(dec *xml.Decoder) ([]string, error) {
	var out []string
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "array" {
				return out, nil
			}
		case xml.StartElement:
			if t.Name.Local == "string" {
				var s string
				if err := dec.DecodeElement(&s, &t); err != nil {
					return nil, err
				}
				out = append(out, s)
			} else if err := dec.Skip(); err != nil {
				return nil, err
			}
		}
	}
}

func decodeXMLStringDict(dec *xml.Decoder) (map[string]string, error) {
	out := map[string]string{}
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.EndElement:
			if t.Name.Local == "dict" {
				return out, nil
			}
		case xml.StartElement:
			if t.Name.Local != "key" {
				if err := dec.Skip(); err != nil {
					return nil, err
				}
				continue
			}
			var k string
			if err := dec.DecodeElement(&k, &t); err != nil {
				return nil, err
			}
			valStart, ok, err := nextStartElement(dec)
			if err != nil {
				return nil, err
			}
			if !ok {
				return out, nil
			}
			if valStart.Name.Local == "string" {
				var v string
				if err := dec.DecodeElement(&v, &valStart); err != nil {
					return nil, err
				}
				out[k] = v
			} else if err := dec.Skip(); err != nil {
				return nil, err
			}
		}
	}
}

func resolveExistingCanonical(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil && resolved != "" {
		return resolved
	}
	return ""
}

// launchAgentArtifactReason returns a protection reason when artifact is
// referenced directly by a user LaunchAgent or belongs to a project whose
// runtime directory is referenced by a user LaunchAgent.
func (s *Scanner) launchAgentArtifactReason(artifact string) string {
	if s.home == "" || s.home == "/" {
		return ""
	}
	snap := s.launchAgentPurgeState()
	if snap.err != "" {
		return snap.err
	}
	if len(snap.refs) == 0 {
		return ""
	}
	cleaned := filepath.Clean(artifact)
	physical := resolveExistingCanonical(cleaned)
	if physical == "" {
		physical = cleaned
	}
	for _, ref := range snap.refs {
		if withinPath(ref, cleaned) || withinPath(ref, physical) {
			return "该构建产物被用户 LaunchAgent 引用，为避免影响自启或定时任务保持原状"
		}
	}
	base := filepath.Base(physical)
	projectRoot := ""
	if scratch := swiftPMOutputRoot(physical); scratch != "" {
		projectRoot = filepath.Dir(scratch)
	} else if launchAgentRuntimeArtifactNames[base] {
		projectRoot = filepath.Dir(physical)
	}
	physicalHome := resolveExistingCanonical(s.home)
	if physicalHome == "" {
		physicalHome = s.home
	}
	if projectRoot != "" && projectRoot != "/" &&
		!strings.EqualFold(projectRoot, s.home) && !strings.EqualFold(projectRoot, physicalHome) &&
		isPurgeProjectRoot(projectRoot) {
		for _, ref := range snap.refs {
			if withinPath(ref, projectRoot) {
				return "所属项目被用户 LaunchAgent 引用，其运行时构建产物保持原状"
			}
		}
	}
	return ""
}

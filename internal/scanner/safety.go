package scanner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func withinPath(path, root string) bool {
	// Case-insensitive APFS aliases must not bypass a protection boundary.
	if root == "/" {
		return len(path) > 0 && path[0] == '/'
	}
	if len(path) < len(root) {
		return false
	}
	if len(path) == len(root) {
		return strings.EqualFold(path, root)
	}
	return path[len(root)] == filepath.Separator && strings.EqualFold(path[:len(root)], root)
}

func runtimeCleanupProtection(path string) (Protection, bool) {
	roots := []string{StateDir()}
	if executable, err := os.Executable(); err == nil {
		for current := executable; current != "/" && current != "."; current = filepath.Dir(current) {
			if strings.EqualFold(filepath.Ext(current), ".app") {
				executable = current
				break
			}
		}
		roots = append(roots, executable)
	}
	for _, root := range roots {
		if withinPath(path, root) || withinPath(root, path) {
			return Protection{Pattern: root, Descendant: path != root && withinPath(root, path), Reason: "当前应用、恢复清单与运行状态保持原状"}, true
		}
	}
	return Protection{}, false
}

type builtinHomeRule struct {
	path      string
	lowerPath string
	reason    string
}

var (
	builtinSystemRoots = []string{"/System", "/usr", "/bin", "/sbin", "/etc", "/dev", "/private/var/db"}
	builtinCoreDirs    = []string{"/", "/Library", "/Applications", "/Users", "/private", "/var", "/tmp", "/private/tmp", "/private/var", "/private/var/folders", "/opt", "/Volumes"}
	builtinLaunchRoots = []string{"/Library/LaunchAgents", "/Library/LaunchDaemons", "/Library/Application Support", "/Library/Caches", "/Library/Preferences", "/Library/PrivilegedHelperTools"}
	builtinUserDirs    = []string{"library", "documents", "desktop", "downloads", "pictures", "movies", "music", "public"}
	builtinClaudePaths = []string{".claude/projects", ".claude/file-history", ".claude/history.jsonl"}
	builtinMV3Segs     = []string{
		"/local extension settings", "/sync extension settings", "/managed extension settings",
		"/extension state", "/extension rules", "/extension scripts",
		"/service worker/scriptcache", "/service worker/database",
	}
	builtinHomeRules = func() []builtinHomeRule {
		raw := []struct{ path, reason string }{
			{".ssh", "密钥与凭据保持原状"}, {".gnupg", "密钥与凭据保持原状"},
			{".config", "个人配置与凭据保持原状"}, {".aws", "云服务凭据保持原状"},
			{".prometheus/data", "Prometheus 时序数据保持原状"},
			{".jupyter/runtime", "Jupyter 运行时会话保持原状"},
			{".yarn/berry/cache", "Yarn Berry 离线包缓存保持原状"},
			{"Library/Keychains", "系统钥匙串保持原状"}, {"Library/Mobile Documents", "iCloud 同步资料保持原状"},
			{".codex", "Codex 工作成果、会话、配置与凭据只检查，不清理"},
			{".claude", "Claude 会话、项目记录、配置与凭据保持原状"},
			{".cursor", "Cursor 扩展、工作树和个人配置保持原状"},
			{".copilot", "Copilot 会话、插件、配置与凭据保持原状"},
			{".gemini", "Gemini 会话、项目资料与凭据保持原状"},
			{".grok/sessions", "Grok 会话与个人资料保持原状"},
			{".qoder", "Qoder 会话、项目资料与凭据保持原状"},
			{".oh-my-zsh/cache/completions", "Oh My Zsh 补全缓存，清理后会影响终端自动补全，保持原状"},
			{".continue", "Continue 会话、索引与个人配置保持原状"},
			{".codeium", "Windsurf 会话、工作成果与配置保持原状"},
			{".local/share/opencode", "OpenCode 会话数据库、快照与工作成果保持原状"},
			{".lmstudio", "LM Studio 模型与个人资料保持原状"},
			{".lmstudio/models", "本地模型与共享资源保持原状"},
			{".cache/lm-studio/models", "本地模型与共享资源保持原状"},
			{".cache/huggingface", "共享模型缓存只检查，请使用模型管理工具按修订处理"},
			{".cache/torch", "本地模型与共享资源保持原状"},
			{".cache/whisper", "本地模型与共享资源保持原状"},
			{".cache/modelscope", "本地模型与共享资源保持原状"},
			{".ollama", "本地模型与运行资料保持原状"},
			{".t3", "T3 Code 任务历史与凭据保持原状"},
			{"Library/Application Support/t3code-v2", "T3 Code 登录、站点数据与个人资料保持原状"},
			{"Library/Application Support/T3 Code (Alpha)", "T3 Code 登录、站点数据与个人资料保持原状"},
			{"Library/Caches/Codex", "Codex 浏览器登录与运行资料保持原状，仅清理已识别的缓存目录"},
			{"Library/Application Support/Codex", "Codex 会话与运行资料保持原状"},
			{"Library/Application Support/com.openai.codex", "Codex 会话与运行资料保持原状"},
			{"Library/Caches/com.openai.codex", "Codex 运行缓存可能包含活跃状态，保持原状"},
			{"Library/Application Support/Claude", "Claude 会话与个人资料保持原状"},
			{"Library/Application Support/Claude-3p", "Claude 会话与个人资料保持原状"},
			{"Library/Application Support/Claude-Magpie-3p", "Claude 会话与个人资料保持原状"},
			{"Library/Application Support/@deepseek-ai", "DeepSeek Harness 会话、配置与凭据保持原状"},
			{"Library/Application Support/Antigravity", "Antigravity 项目与个人资料保持原状"},
			{"Library/Application Support/com.qoder.app.stable", "Qoder 会话、项目资料与凭据保持原状"},
			{"Library/Application Support/Cursor", "Cursor 项目与个人资料保持原状"},
			{"Library/Application Support/Windsurf", "Windsurf 项目与个人资料保持原状"},
			{"Library/Application Support/LM Studio", "LM Studio 模型与个人资料保持原状"},
			{"Library/Application Support/Trae", "Trae 项目与个人资料保持原状"},
			{"Library/Application Support/Kiro", "Kiro 项目与个人资料保持原状"},
			{"Library/Application Support/CherryStudio", "Cherry Studio 对话、密钥与个人配置保持原状"},
			{"Library/Application Support/Jan", "Jan 本地模型、对话与配置保持原状"},
			{"jan", "Jan 本地模型与个人资料保持原状"},
			{"Library/Application Support/Code/User/globalStorage/rooveterinaryinc.roo-cline", "Roo Code 任务与检查点保持原状"},
			{"Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev", "Cline 任务与检查点保持原状"},
			{"Library/Application Support/Code/User/globalStorage/continue.continue", "Continue 会话与索引保持原状"},
			{"Library/Application Support/Code/User/globalStorage/github.copilot-chat", "Copilot Chat 会话与索引保持原状"},
			{"Library/Application Support/ChatGPT", "对话与个人资料保持原状"},
			{"Library/Application Support/orbit", "本应用的恢复清单与运行状态保持原状"},
			// Ported from tw93/Mole V1.78.0 lib/core/app_protection.sh should_protect_path
			{"Library/Application Support/com.apple.wallpaper", "当前选用的动态壁纸与屏幕保护资源，清理后系统会重新下载，保持原状"},
			{"Library/Application Support/com.apple.idleassetsd", "当前选用的动态壁纸与屏幕保护资源，清理后系统会重新下载，保持原状"},
			{"Library/Application Support/Steam/steamapps/common", "Steam 已安装游戏目录保持原状，避免误删游戏文件"},
			{"Library/Application Support/Steam/steamapps/workshop", "Steam 创意工坊内容保持原状"},
			{"Library/Accounts", "系统账户资料保持原状"}, {"Library/Mail", "邮件资料保持原状"},
			{"Library/Calendars", "日历资料保持原状"}, {"Library/Contacts", "通讯录资料保持原状"},
			{"Library/Suggestions", "系统智能建议与视觉识别数据，清理后会影响系统识别功能，保持原状"},
			{"Library/Containers/com.apple.mediaanalysisd", "系统视觉分析与识别数据，清理后会影响 Visual Intelligence 与 Siri 识别，保持原状"},
			{"Library/Caches/SiriEntityCache", "Siri 实体识别缓存，清理后会影响系统识别功能，保持原状"},
			{"Library/Caches/Homebrew/api", "Homebrew API 与补全索引，清理后会影响终端命令补全，保持原状"},
			{"Library/Caches/cua-driver", "Cua Driver 运行时状态与通信套接字，保持原状"},
			{"Library/Caches/docker-secrets-engine", "Docker Secrets Engine 运行时状态与通信套接字，保持原状"},
			{"Library/Caches/org.zellij-contributors.zellij", "Zellij 会话恢复与插件权限数据，保持原状"},
			{"Library/Caches/Coursier", "Coursier 安装的 JDK 与 sbt 依赖缓存，清理后会影响 Java 与 Scala 环境，保持原状"},
			{"Library/Caches/pdm/packages", "PDM 虚拟环境引用的已安装包，清理后会破坏项目环境，保持原状"},
			{"Library/Caches/pdm/plugins", "PDM 项目插件目录，清理后会破坏项目环境，保持原状"},
			{"Library/Caches/mbx", "mbx 构建缓存与工具链垫片，清理后会破坏构建环境，保持原状"},
			{"Library/Caches/Dew/Accounts", "Dew 浏览器账户与登录资料保持原状"},
			{"Library/Caches/ms-playwright", "浏览器自动化工具下载的浏览器，清理后测试无法运行，保持原状"},
			{"Library/Caches/ms-playwright-go", "浏览器自动化工具下载的浏览器，清理后测试无法运行，保持原状"},
			{"Library/Caches/ms-playwright-mcp", "Playwright MCP 浏览器会话与缓存保持原状"},
			{"Library/Caches/camoufox", "浏览器自动化工具下载的浏览器，清理后测试无法运行，保持原状"},
			{"Library/Caches/Cypress", "浏览器自动化工具下载的浏览器，清理后测试无法运行，保持原状"},
			{".cache/puppeteer", "浏览器自动化工具下载的浏览器，清理后测试无法运行，保持原状"},
			{"Library/Caches/GIPPseudonymousID", "Google 服务的标识与上报队列，清理后可能引发持续写入，保持原状"},
			{"Library/Caches/CCTClearcutLogger", "Google 服务的标识与上报队列，清理后可能引发持续写入，保持原状"},
			{"Library/Caches/com.apple.ap.adprivacyd", "系统服务状态，不属于普通缓存，保持原状"},
			{"Library/Caches/com.apple.WorkflowKit.BackgroundShortcutRunner.ShortcutsSandboxCache", "系统服务状态，不属于普通缓存，保持原状"},
			{"Library/Caches/com.apple.siriactionsd.ShortcutsSandboxCache", "系统服务状态，不属于普通缓存，保持原状"},
			// Not a Mole rule: Spotlight rebuilds the index at once, so removing it frees nothing.
			{"Library/Metadata/CoreSpotlight", "Spotlight 索引，清理后系统会立即重建，无法腾出空间，保持原状"},
		}
		out := make([]builtinHomeRule, len(raw))
		for i, r := range raw {
			out[i] = builtinHomeRule{path: r.path, lowerPath: strings.ToLower(r.path), reason: r.reason}
		}
		return out
	}()
)

// builtinCleanupProtection is the fixed protection list. relax, when set, is asked
// about an owner-aware personal-data rule (see personalOwners) that matches path
// and returns true when that rule should not protect it.
func builtinCleanupProtection(path, home string, relax func(rule string) bool) (Protection, bool) {
	path = filepath.Clean(path)
	for _, root := range builtinSystemRoots {
		if withinPath(path, root) {
			return Protection{Pattern: root, Reason: "系统文件不能清理"}, true
		}
	}
	for _, root := range builtinCoreDirs {
		if strings.EqualFold(path, root) {
			return Protection{Pattern: root, Reason: "核心目录不能整体移除，请进入后检查子项"}, true
		}
	}
	if home != "" && strings.EqualFold(path, home) {
		return Protection{Pattern: home, Reason: "核心目录不能整体移除，请进入后检查子项"}, true
	}
	for _, root := range builtinLaunchRoots {
		if withinPath(path, root) {
			return Protection{Pattern: root, Reason: "需要管理员权限，仅列出"}, true
		}
	}
	if strings.EqualFold(filepath.Dir(path), "/Volumes") {
		return Protection{Pattern: path, Reason: "卷根目录不能整体移除，请进入后检查子项"}, true
	}
	inHome := home != "" && withinPath(path, home) && len(path) > len(home)+1
	var relLower string
	if inHome {
		relLower = strings.ToLower(path[len(home)+1:])
		for _, name := range builtinUserDirs {
			if relLower == name {
				return Protection{Pattern: path, Reason: "用户核心目录不能整体移除"}, true
			}
		}
	}
	// Version entries under an AI tool's version root are individually
	// evaluated by CleanupReason. Let them through here so the active-version
	// guard, not a blanket app-data rule, decides.
	if isAIVersionEntry(path, home) {
		return Protection{}, false
	}
	if _, _, known := aiCleanupData(path, home); known || aiSessionShape(path, home) {
		return Protection{}, false
	}
	// Model roots stay protected; only exact file shapes get the independent check below.
	if _, _, known := aiModelFile(path, home); known {
		return Protection{}, false
	}
	// Playwright MCP profile roots stay protected; only exact regenerable cache
	// leaves under mcp-*/Default are evaluated individually by CleanupReason.
	if _, ok := playwrightMCPCacheProfile(path, home); ok {
		return Protection{}, false
	}
	// Ported from tw93/Mole V1.78.0 lib/core/app_protection.sh should_protect_path:
	// Visual Intelligence bundles/caches and System Settings shared file lists.
	if inHome && relWithin(relLower, "library") {
		if strings.Contains(relLower, "com.apple.visualintelligence") {
			return Protection{Pattern: path, Reason: "系统视觉识别数据，清理后会影响 Visual Intelligence 功能，保持原状"}, true
		}
		const sflRoot = "library/application support/com.apple.sharedfilelist"
		if relLower == sflRoot || relWithin(sflRoot, relLower) {
			return Protection{Pattern: filepath.Join(home, "Library/Application Support/com.apple.sharedfilelist"), Descendant: true, Reason: "系统设置的共享文件列表受保护，不能整体移除该目录"}, true
		}
		if relWithin(relLower, sflRoot) &&
			(strings.Contains(relLower, "com.apple.settings") ||
				strings.Contains(relLower, "com.apple.systemsettings") ||
				strings.Contains(relLower, "systempreferences")) {
			return Protection{Pattern: path, Reason: "系统设置的共享文件列表受保护，保持原状"}, true
		}
	}
	// Ported from tw93/Mole V1.72.0 lib/core/app_protection.sh should_protect_path
	for _, name := range builtinClaudePaths {
		if inHome {
			if relWithin(relLower, name) || relWithin(name, relLower) {
				root := filepath.Join(home, name)
				return Protection{Pattern: root, Descendant: relLower != name && relWithin(name, relLower), Reason: "Claude 会话、文件历史与提示词历史保持原状，仅核验后的过期单元可单独处理"}, true
			}
		} else if home != "" && withinPath(home, path) {
			root := filepath.Join(home, name)
			return Protection{Pattern: root, Descendant: true, Reason: "Claude 会话、文件历史与提示词历史保持原状，仅核验后的过期单元可单独处理"}, true
		}
	}
	// Build artifacts inside an agent worktree are regenerable; CleanupReason
	// checks git-ignore and builders. The worktree's own source stays protected.
	if isAgentWorktreeArtifact(path, home) || isAgentWorktreeRoot(path, home) {
		return Protection{}, false
	}
	// A Claude workspace VM bundle is judged by claudeVMReason (app gone, idle),
	// not by the blanket Claude data rule below.
	if isClaudeVMBundle(path, home) {
		return Protection{}, false
	}
	if inHome {
		for _, logRoot := range staticAILogRoots {
			if relWithin(relLower, logRoot.relLower) {
				return Protection{Pattern: filepath.Join(home, logRoot.rel), Reason: "日志目录与未识别文件保持原状，只能选择核验后的旧诊断文件"}, true
			}
		}
	}
	// Ported from tw93/Mole V1.76.0 lib/core/app_protection.sh should_protect_path:
	// Protect Chromium MV3 extension storage and service worker script caches under ~/Library.
	if inHome && relWithin(relLower, "library") && (relax == nil || !relax("mv3_extension_storage")) {
		lowerPath := strings.ToLower(filepath.ToSlash(path))
		if strings.HasSuffix(lowerPath, "/service worker") {
			return Protection{Pattern: filepath.Join(path, "ScriptCache"), Descendant: true, Reason: "浏览器扩展配置与脚本缓存保持原状，避免破坏已安装扩展"}, true
		}
		for _, seg := range builtinMV3Segs {
			if strings.HasSuffix(lowerPath, seg) || strings.Contains(lowerPath, seg+"/") {
				return Protection{Pattern: path, Reason: "浏览器扩展配置与脚本缓存保持原状，避免破坏已安装扩展"}, true
			}
		}
	}
	homeUnderPath := !inHome && home != "" && withinPath(home, path)
	if inHome || homeUnderPath {
		for _, rule := range builtinHomeRules {
			if inHome {
				if relWithin(relLower, rule.lowerPath) || relWithin(rule.lowerPath, relLower) {
					if relax != nil && relax(rule.path) {
						continue
					}
					root := filepath.Join(home, rule.path)
					return Protection{Pattern: root, Descendant: relLower != rule.lowerPath && relWithin(rule.lowerPath, relLower), Reason: rule.reason}, true
				}
			} else {
				if relax != nil && relax(rule.path) {
					continue
				}
				root := filepath.Join(home, rule.path)
				return Protection{Pattern: root, Descendant: true, Reason: rule.reason}, true
			}
		}
	}
	if inHome || homeUnderPath {
		for _, spec := range aiVersionSpecs {
			specLower := fastLowerASCII(spec.root)
			if inHome && relLower != specLower && !relWithin(specLower, relLower) {
				continue
			}
			if relax != nil {
				relaxed := false
				for _, rule := range builtinHomeRules {
					if relWithin(specLower, rule.lowerPath) && relax(rule.path) {
						relaxed = true
						break
					}
				}
				if relaxed {
					continue
				}
			}
			root := filepath.Join(home, spec.root)
			if inHome {
				return Protection{Pattern: root, Descendant: relLower != specLower, Reason: "版本库不能整体清理，必须保留当前和回滚版本"}, true
			}
			return Protection{Pattern: root, Descendant: true, Reason: "版本库不能整体清理，必须保留当前和回滚版本"}, true
		}
	}
	return Protection{}, false
}

func isAIVersionEntry(path, home string) bool {
	if home == "" || !withinPath(path, home) || len(path) <= len(home)+1 {
		return false
	}
	rel := path[len(home)+1:]
	for _, spec := range aiVersionSpecs {
		if len(rel) > len(spec.root)+1 && rel[len(spec.root)] == filepath.Separator && strings.EqualFold(rel[:len(spec.root)], spec.root) {
			name := rel[len(spec.root)+1:]
			if !strings.ContainsRune(name, filepath.Separator) && validAIVersionName(name) {
				return true
			}
		}
	}
	return false
}

func (s *Scanner) cleanupProcesses() (string, error) {
	if s.processProbe != nil {
		return s.processProbe()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "comm=").Output()
	return string(output), err
}

// processSnapshot is the process table for a safety check. Display callers may
// get one up to processTTL old; the live move boundary always runs `ps` itself.
func (s *Scanner) processSnapshot(live bool) (string, error) {
	if live || s.processTTL <= 0 {
		return s.cleanupProcesses()
	}
	s.psMu.Lock()
	defer s.psMu.Unlock()
	if s.psAt.IsZero() || time.Since(s.psAt) > s.processTTL {
		output, err := s.cleanupProcesses()
		if err != nil {
			return output, err // a failure is never reused
		}
		s.psOutput, s.psAt = output, time.Now()
	}
	return s.psOutput, nil
}

// aiHandleOpen is aiVersionHasOpenHandle for a path: display callers on a scan
// view share one system-wide lsof, the move boundary asks lsof about the path.
func (s *Scanner) aiHandleOpen(path string, live bool) (bool, error) {
	if !live && s.handleProbe == nil && s.openSnapshot != nil {
		return s.openSnapshot(path)
	}
	return s.aiVersionHasOpenHandle(path)
}

// CleanupReason is shared by candidate inspection and the final move boundary.
// A cached scan never grants permission to remove newly active or protected data.
func (s *Scanner) CleanupReason(raw string) string { return s.cleanupReason(raw, false) }

func (s *Scanner) cleanupReason(raw string, live bool) string {
	return s.cleanupReasonAs(raw, live, nil)
}

// cleanupReason with live=true is the move boundary: it adds the per-path
// process and open-file checks that display-only callers skip for session units.
//
// relax is the owner-aware relaxation (nil means "owner no longer installed");
// an uninstall passes one that also frees the personal data of the app it removes.
func (s *Scanner) cleanupReasonAs(raw string, live bool, relax func(rule string) bool) string {
	if s.home == "" || s.home == "/" {
		return "无法确定用户家目录，停止清理"
	}
	path := filepath.Clean(s.expand(raw))
	if !filepath.IsAbs(path) {
		return "不是绝对路径"
	}
	if live || !s.whitelistFrozen {
		s.refreshWhitelist()
	}
	if relax == nil {
		relax = s.ownerGoneRule
	}
	if protection, protected := s.scanProtectionAs(path, relax); protected {
		if protection.Reason != "" {
			return protection.Reason
		}
		return "白名单保护"
	}
	if reason := s.ownerRunningReason(path, live); reason != "" {
		return reason
	}
	if point := mountWithin(path); point != "" {
		if point == path {
			return "这是另一个卷的挂载点，不是本卷上的文件，不能移入废纸篓"
		}
		return "其中挂载着另一个卷（" + s.relativize(point) + "），不能整体移入废纸篓；请进入后处理其余子项"
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil && !os.IsNotExist(err) {
		return "路径状态无法核验，保持原状：" + err.Error()
	}
	if err == nil && resolved != path {
		home, homeErr := filepath.EvalSymlinks(s.home)
		if homeErr != nil || home == "" {
			home = s.home
		}
		if protection, protected := builtinCleanupProtection(resolved, home, relax); protected {
			return protection.Reason
		}
		if protection, protected := runtimeCleanupProtection(resolved); protected {
			return protection.Reason
		}
		if s.whitelist().Protects(resolved) {
			return "白名单保护"
		}
		// macOS's /var and /tmp aliases are normal; arbitrary symlink parents are not cleanup roots.
		if resolved != "/private"+path || !(withinPath(path, "/var") || withinPath(path, "/tmp")) {
			return "路径经过符号链接，不能证明清理边界；请在访达中检查原始路径"
		}
	}
	if live {
		if reason := s.probeContainerSystemProtection(path); reason != "" {
			return reason
		}
	}
	if reason := s.userCacheSocketReason(path, live); reason != "" {
		return reason
	}
	if reason := relocatedToolHomeReason(path, s.home); reason != "" {
		return reason
	}
	if reason := s.playwrightMCPCacheReason(path, live); reason != "" {
		return reason
	}
	if reason := s.appDataCleanupReason(path, live); reason != "" {
		return reason
	}
	if reason, known := s.aiSessionCleanupReason(path, live); known {
		return reason
	}
	if entry, root, known := aiModelFile(path, s.home); known {
		return s.aiModelCleanupReason(path, root, entry, live)
	}
	if entry, root, known := aiCleanupData(path, s.home); known {
		return s.aiDataCleanupReason(path, root, entry, live)
	}
	if isClaudeVMBundle(path, s.home) {
		return s.claudeVMReason(path, live)
	}
	if isAppBundle(path) {
		info := readBundleInfo(path)
		name := firstNonEmpty(info.displayName, info.bundleName, strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
		if vendor := officialUninstallerVendor(info.identifier, name, path); vendor != "" {
			return vendor + " 的应用需要使用厂商官方的卸载程序，不处理"
		}
		processes, err := s.processSnapshot(live)
		if err != nil || strings.TrimSpace(processes) == "" {
			return "无法确认应用是否运行，保持原状"
		}
		if running, _ := appRunning(parseProcessLines(processes), path); running {
			return "应用仍在运行，请先正常退出后重新扫描"
		}
	}
	if reason := s.gapsCleanupReason(path, live); reason != "" {
		return reason
	}
	for _, spec := range aiVersionSpecs {
		root := filepath.Join(s.home, spec.root)
		if !withinPath(path, root) {
			continue
		}
		if filepath.Dir(path) != root {
			return "仅按完整旧版本处理，不单独移除版本内部文件"
		}
		for _, version := range s.versionInventory(spec, live) {
			if version.path == path {
				if version.reason != "" {
					return version.reason
				}
				open, err := s.aiHandleOpen(path, live)
				if err != nil {
					return "无法确认旧版本是否仍被打开，保持原状"
				}
				if open {
					return "仍有进程打开这个版本，保持原状"
				}
				return ""
			}
		}
		return "版本状态无法核验，保持原状"
	}
	for _, rule := range cacheOwnerRules {
		for _, root := range rule.roots {
			if !withinPath(path, filepath.Join(s.home, root)) && !withinPath(filepath.Join(s.home, root), path) {
				continue
			}
			processes, err := s.processSnapshot(live)
			if err != nil || strings.TrimSpace(processes) == "" {
				return "进程状态读取失败，不能证明缓存闲置，保持原状"
			}
			for _, command := range strings.Split(processes, "\n") {
				command = strings.TrimSpace(command)
				if strings.Contains(strings.ToLower(command), ".appex/") {
					continue // Extension-owned data was checked separately above.
				}
				for _, owner := range rule.owners {
					if filepath.Base(command) == owner || strings.HasPrefix(filepath.Base(command), owner+" ") || strings.HasPrefix(filepath.Base(command), owner+".") || strings.Contains(command, "/"+owner+".app/") {
						return ownerLabel(owner) + " 正在运行，暂缓清理"
					}
				}
			}
			if rule.cli != "" {
				builders, err := s.builderSnapshot(live)
				if err != nil {
					return "无法确认 " + rule.cli + " 是否在运行，保持原状"
				}
				if cliRunning(builders, rule.cli) {
					return rule.cli + " 正在运行，暂缓清理"
				}
			}
		}
	}
	if reason := s.cacheOwnerRunningReason(path, live); reason != "" {
		return reason
	}
	worktree := isDir(path) && exists(filepath.Join(path, ".git")) || isAgentWorktreeRoot(path, s.home) && !isAgentWorktreeArtifact(path, s.home)
	if worktree {
		tree, err := gitWorktreeAt(path)
		if err != nil {
			return err.Error()
		}
		if tree.reason != "" {
			return tree.reason
		}
		if state := worktreeState(path); !strings.HasPrefix(state, "工作区干净") {
			return worktreeKept(state)
		}
		builders, err := s.builderSnapshot(live)
		if err != nil {
			return "无法确认构建工具闲置，保持原状"
		}
		if builder, busy := builderUsing(builders, path); busy {
			return "构建或依赖工具（" + builder + "）正在运行并使用这个项目，暂缓清理"
		}
		var open bool
		switch {
		case s.handleProbe != nil:
			open, err = s.handleProbe(path)
		case !live && s.openSnapshot != nil:
			open, err = s.openSnapshot(path)
		default:
			open, err = openFileSnapshot()(path)
		}
		if open || err != nil {
			return "工作树仍被进程打开或占用状态无法核验，保持原状"
		}
	}
	if isAgentWorktreeArtifact(path, s.home) && ambiguousArtifactName(filepath.Base(path)) && !gitIgnored(path) {
		return "该目录没有被 .gitignore 忽略，可能是源码的一部分，保持原状"
	}
	if swiftPMPackagedScratch(path) {
		return "SwiftPM 依赖与工作区状态保持原状；请重新扫描，仅清理编译与索引产物"
	}
	scratch := swiftPMOutputRoot(path)
	swiftPM := scratch != "" || isSwiftPMScratchRoot(path)
	isArtifact := swiftPM || isArtifactName(filepath.Base(path)) || cacheDirTagProvesBuildOutput(path)
	if live && !worktree && isArtifact {
		candidate := artifactCandidate{path: path, name: filepath.Base(path)}
		guardArtifact(&candidate, time.Now().Add(2*time.Second))
		if candidate.protect != "" {
			return candidate.protect
		}
		if swiftPM && candidate.unverified != "" {
			return candidate.unverified
		}
		if reason := s.launchAgentArtifactReason(path); reason != "" {
			return reason
		}
	}
	if derived := inDerivedData(path); derived || isArtifact {
		builders, err := s.builderSnapshot(live)
		if err != nil {
			return "无法确认构建工具闲置，保持原状"
		}
		if derived {
			if name, busy := xcodeUsing(builders); busy {
				return "Xcode 或其构建服务（" + name + "）正在运行，暂缓清理构建缓存"
			}
		} else {
			project := filepath.Dir(path)
			if scratch != "" {
				project = filepath.Dir(scratch)
				if protection, protected := s.scanProtection(scratch); protected && !protection.Descendant {
					return "白名单保护"
				}
			}
			if builder, busy := builderUsing(builders, project); busy {
				return "构建或依赖工具（" + builder + "）正在运行并使用这个项目，暂缓清理"
			}
			if swiftPM {
				open, err := s.aiHandleOpen(path, live)
				if err != nil || open {
					return "SwiftPM 编译或索引产物仍被打开或状态未知，保持原状"
				}
			}
		}
	}
	return ""
}

// Ported from tw93/Mole V1.77.0 lib/clean/user.sh _user_cache_holds_socket
// A ~/Library/Caches entry holding a shallow UNIX domain socket belongs to a
// live daemon (e.g. Docker Secrets Engine, cua-driver) and must not be moved.
func (s *Scanner) userCacheSocketReason(path string, live bool) string {
	cachesRoot := filepath.Join(s.home, "Library/Caches")
	if !withinPath(path, cachesRoot) || strings.EqualFold(path, cachesRoot) {
		return ""
	}
	held, err := dirHoldsShallowSocket(path, 2)
	if held {
		return "目录包含活跃的本地通信套接字，保持原状"
	}
	if err != nil && live {
		return "无法确认缓存目录是否包含活跃套接字，保持原状"
	}
	return ""
}

func dirHoldsShallowSocket(root string, maxDepth int) (bool, error) {
	info, err := os.Lstat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if info.Mode()&os.ModeSocket != 0 {
		return true, nil
	}
	if !info.IsDir() || maxDepth <= 0 {
		return false, nil
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	for _, entry := range entries {
		mode := entry.Type()
		if mode&os.ModeSocket != 0 {
			return true, nil
		}
		if mode&os.ModeSymlink != 0 {
			continue
		}
		if mode.IsDir() && maxDepth > 1 {
			held, err := dirHoldsShallowSocket(filepath.Join(root, entry.Name()), maxDepth-1)
			if err != nil || held {
				return held, err
			}
		}
	}
	return false, nil
}

// Ported from tw93/Mole V1.76.0 lib/clean/user.sh _user_cache_overlaps_relocated_tool_home
// Keep user cache sweeps from removing CARGO_HOME or RUSTUP_HOME when a user
// relocated them under ~/Library/Caches.
func relocatedToolHomeReason(path, home string) string {
	cachesRoot := filepath.Join(home, "Library/Caches")
	if !withinPath(path, cachesRoot) || strings.EqualFold(path, cachesRoot) {
		return ""
	}
	pathResolved, _ := filepath.EvalSymlinks(path)
	for _, envName := range []string{"CARGO_HOME", "RUSTUP_HOME"} {
		val := strings.TrimSpace(os.Getenv(envName))
		if val == "" {
			continue
		}
		if strings.HasPrefix(val, "~/") {
			val = filepath.Join(home, val[2:])
		}
		if !filepath.IsAbs(val) {
			continue
		}
		cleaned := filepath.Clean(val)
		if withinPath(path, cleaned) || withinPath(cleaned, path) {
			return envName + " 指向当前目录，为保护工具链与已安装依赖保持原状"
		}
		if resolved, err := filepath.EvalSymlinks(cleaned); err == nil && resolved != "" {
			target := pathResolved
			if target == "" {
				target = path
			}
			if withinPath(target, resolved) || withinPath(resolved, target) {
				return envName + " 指向当前目录，为保护工具链与已安装依赖保持原状"
			}
		}
	}
	return ""
}

var playwrightMCPCacheLeaves = map[string]bool{
	"cache": true, "code cache": true, "gpucache": true,
	"dawngraphitecache": true, "dawnwebgpucache": true,
}

// playwrightMCPCacheProfile reports whether path is one of the 5 regenerable
// cache leaves under ~/Library/Caches/ms-playwright-mcp/mcp-*/Default/<leaf>.
// Ported from tw93/Mole V1.76.0 lib/clean/dev.sh clean_playwright_mcp_caches
func playwrightMCPCacheProfile(path, home string) (string, bool) {
	if home == "" {
		return "", false
	}
	mcpRoot := filepath.Join(home, "Library/Caches/ms-playwright-mcp")
	if !withinPath(path, mcpRoot) || len(path) <= len(mcpRoot)+1 {
		return "", false
	}
	rel := filepath.ToSlash(path[len(mcpRoot)+1:])
	parts := strings.Split(rel, "/")
	if len(parts) != 3 {
		return "", false
	}
	if !strings.HasPrefix(strings.ToLower(parts[0]), "mcp-") || !strings.EqualFold(parts[1], "Default") {
		return "", false
	}
	if !playwrightMCPCacheLeaves[strings.ToLower(parts[2])] {
		return "", false
	}
	return filepath.Join(mcpRoot, parts[0]), true
}

func (s *Scanner) playwrightMCPCacheReason(path string, live bool) string {
	profile, ok := playwrightMCPCacheProfile(path, s.home)
	if !ok {
		return ""
	}
	mcpRoot := filepath.Join(s.home, "Library/Caches/ms-playwright-mcp")
	for _, node := range []string{mcpRoot, profile, filepath.Join(profile, "Default"), path} {
		info, err := os.Lstat(node)
		if err != nil {
			if os.IsNotExist(err) {
				return ""
			}
			return "无法核验 Playwright MCP 缓存边界，保持原状"
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "Playwright MCP 缓存路径经过符号链接，保持原状"
		}
	}
	if appSupportInUse(profile) {
		return "Playwright MCP 浏览器会话正在运行，暂缓清理"
	}
	if running, known := s.userDataDirRunning(profile, live); !known {
		return "无法确认 Playwright MCP 浏览器会话是否闲置，保持原状"
	} else if running {
		return "Playwright MCP 浏览器会话正在运行，暂缓清理"
	}
	if live {
		open, err := s.aiHandleOpen(path, true)
		if err != nil || open {
			return "Playwright MCP 缓存仍被进程打开或状态未知，保持原状"
		}
	}
	return ""
}

// Ported from tw93/Mole V1.72.0 lib/uninstall/batch.sh _uninstall_container_holds_system_protected_entry
// A SIP-protected container in the Trash can prevent every later Empty Trash.
func (s *Scanner) probeContainerSystemProtection(path string) string {
	parent := filepath.Dir(path)
	if !strings.EqualFold(parent, filepath.Join(s.home, "Library/Containers")) && !strings.EqualFold(parent, filepath.Join(s.home, "Library/Group Containers")) || s.probeFullDisk() != "granted" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := s.runCmd(ctx, "", "/usr/bin/find", path, "-maxdepth", "4", "(", "-flags", "+restricted", "-o", "-flags", "+sunlnk", "-o", "-xattrname", "com.apple.rootless", ")", "-print", "-quit")
	if strings.TrimSpace(out) != "" {
		return "沙盒内含有 macOS 系统保护的文件，移入废纸篓后可能无法清空，保持原状"
	}
	if err != nil {
		return "无法核验沙盒内的系统保护，保持原状"
	}
	return ""
}

func (s *Scanner) processArgsSnapshot(live bool) (string, error) {
	if s.processProbe != nil {
		return s.processProbe()
	}
	if live || s.processTTL <= 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "args=").Output()
		return string(out), err
	}
	s.psArgsMu.Lock()
	defer s.psArgsMu.Unlock()
	if s.psArgsAt.IsZero() || time.Since(s.psArgsAt) > s.processTTL {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "args=").Output()
		if err != nil {
			return string(out), err
		}
		s.psArgsOutput, s.psArgsAt = string(out), time.Now()
	}
	return s.psArgsOutput, nil
}

// userDataDirRunning checks full process command lines for --user-data-dir=<dir>
// at a token boundary, matching Mole's fallback for Electron/Playwright apps
// that do not maintain a SingletonLock file.
// Ported from tw93/Mole V1.77.0 lib/clean/user.sh app_support_dir_in_use
func (s *Scanner) userDataDirRunning(dir string, live bool) (running, known bool) {
	argsOut, err := s.processArgsSnapshot(live)
	if err != nil || strings.TrimSpace(argsOut) == "" {
		return false, false
	}
	needle := "--user-data-dir=" + filepath.Clean(dir)
	needleLower := strings.ToLower(needle)
	for _, line := range strings.Split(argsOut, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		for offset := 0; offset < len(lower); {
			idx := strings.Index(lower[offset:], needleLower)
			if idx < 0 {
				break
			}
			end := offset + idx + len(needleLower)
			for end < len(lower) && lower[end] == '/' {
				end++
			}
			if end == len(lower) || lower[end] == ' ' || lower[end] == '\t' || lower[end] == '"' || lower[end] == '\'' {
				return true, true
			}
			offset += idx + len(needleLower)
		}
	}
	return false, true
}

func lsofStderrBenign(stderr []byte) bool {
	trimmed := strings.TrimSpace(string(stderr))
	if trimmed == "" {
		return true
	}
	for _, line := range strings.Split(trimmed, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Only ignore macOS unreachable unrelated mount warnings; any permission
		// denied, opendir failure, or status error on the target fails closed.
		if strings.HasPrefix(line, "lsof: WARNING: can't stat()") || strings.HasPrefix(line, "Output information may be incomplete.") {
			continue
		}
		return false
	}
	return true
}

func (s *Scanner) aiVersionHasOpenHandle(path string) (bool, error) {
	if s.handleProbe != nil {
		return s.handleProbe(path)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	args := []string{"-Fn"}
	if isDir(path) {
		args = append(args, "+D", path)
	} else {
		args = append(args, "--", path)
	}
	cmd := exec.CommandContext(ctx, "/usr/sbin/lsof", args...)
	output, err := cmd.Output()
	if err == nil {
		return len(output) > 0, nil
	}
	if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 1 && len(output) == 0 && lsofStderrBenign(exit.Stderr) {
		return false, nil
	}
	return true, err
}

// applyCleanupProtection lets the live safety check demote a subpath to
// protected. A partial measurement is only a lower bound and never changes a
// tier: removal moves the whole directory to the Trash either way.
func (s *Scanner) applyCleanupProtection(row map[string]any) {
	paths, _ := row["subpaths"].([]map[string]any)
	selectable, checked, allSafe := 0, false, true
	for _, path := range paths {
		reason := s.CleanupReason(path["path"].(string))
		verdictProtected := path["tier"] == "protected" && reason == ""
		if reason != "" || row["tier"] == "protected" || path["tier"] == "protected" {
			if reason == "" {
				reason, _ = path["reason"].(string)
			}
			if reason == "" {
				reason, _ = row["impact"].(string)
			}
			path["tier"], path["checked"], path["reason"] = "protected", false, reason
			unlock := unlockHint(reason)
			if kept, _ := path["unlock"].(string); kept != "" && unlock == "" && verdictProtected {
				unlock = kept
			}
			if unlock != "" {
				path["unlock"] = unlock
				if row["unlock"] == nil {
					row["unlock"] = unlock
				}
			}
			if reason != "" && row["safetyReason"] == nil {
				row["safetyReason"] = reason
			}
			continue
		}
		if path["tier"] == nil && row["tier"] != nil {
			path["tier"] = row["tier"]
		}
		if path["tier"] == "review" {
			allSafe = false
			if r, _ := path["reason"].(string); r == "" {
				path["reason"] = row["impact"]
			}
		}
		selectable++
		checked = checked || path["checked"] == true
	}
	row["checked"] = checked
	switch {
	case selectable == 0:
		row["tier"] = "protected"
	case row["tier"] == nil: // orphan rows carry no tier of their own
	case allSafe && row["tier"] != "protected":
		row["tier"] = "safe"
	case row["tier"] == "safe":
		row["tier"] = "review"
	}
	if row["tier"] == "review" || row["tier"] == "protected" {
		row["reason"] = rowReason(row, paths)
	}
}

// rowReason summarises why a row is not recommended: the first reason a path
// of that tier gives, else what the row says it is.
func rowReason(row map[string]any, paths []map[string]any) string {
	for _, path := range paths {
		if path["tier"] == row["tier"] {
			if reason, _ := path["reason"].(string); reason != "" {
				return reason
			}
		}
	}
	reason, _ := row["impact"].(string)
	return reason
}

// unlockHint turns a "busy" reason into what the user can do about it.
func unlockHint(reason string) string {
	switch {
	case strings.HasSuffix(reason, " 正在运行，暂缓清理"):
		name := strings.TrimSuffix(reason, " 正在运行，暂缓清理")
		if name == strings.ToLower(name) && !strings.ContainsAny(name, " ") {
			return "等 " + name + " 运行结束后重新扫描即可清理"
		}
		return "退出 " + name + " 后重新扫描即可清理"
	case reason == "应用仍在运行，请先正常退出后重新扫描":
		return "正常退出该应用后重新扫描即可处理"
	case strings.HasPrefix(reason, "构建或依赖工具（"):
		name, _, _ := strings.Cut(strings.TrimPrefix(reason, "构建或依赖工具（"), "）")
		return "等 " + name + " 运行结束或手动结束后重新扫描即可清理"
	case strings.HasPrefix(reason, "Xcode 或其构建服务"):
		return "退出 Xcode 并等构建结束后重新扫描即可清理"
	case strings.HasPrefix(reason, "仍有进程打开"):
		return "关闭正在使用它的程序后重新扫描即可处理"
	}
	return ""
}

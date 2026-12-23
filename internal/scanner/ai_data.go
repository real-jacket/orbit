package scanner

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/mymoles/mole-studio/internal/fsread"
)

type aiDataSpec struct {
	spec     CatalogSpec
	tool     string
	band     string
	owners   []string
	logFiles bool
	previews bool
}

var staticAICacheSpecs = buildAICacheSpecs()

type aiCleanupRule struct {
	entry    aiDataSpec
	rel      string
	relLower string
}

var (
	staticAICleanupRules = func() []aiCleanupRule {
		var out []aiCleanupRule
		for _, entry := range staticAICacheSpecs {
			if entry.spec.Tier == "protected" {
				continue
			}
			for _, raw := range entry.spec.Roots {
				rel := strings.TrimPrefix(raw, "~/")
				out = append(out, aiCleanupRule{entry: entry, rel: rel, relLower: strings.ToLower(rel)})
			}
		}
		return out
	}()
	staticAICodexEntry = func() aiDataSpec {
		for _, entry := range staticAICacheSpecs {
			if entry.spec.ID == "ai_codex_cache" {
				return entry
			}
		}
		return aiDataSpec{}
	}()
	staticAICursorEntry = func() aiDataSpec {
		for _, entry := range staticAICacheSpecs {
			if entry.spec.ID == "ai_cursor_cache" {
				return entry
			}
		}
		return aiDataSpec{}
	}()
	staticAILogRoots = func() []struct{ rel, relLower string } {
		var out []struct{ rel, relLower string }
		for _, entry := range staticAICacheSpecs {
			if !entry.logFiles {
				continue
			}
			for _, raw := range entry.spec.Roots {
				rel := strings.TrimPrefix(raw, "~/")
				out = append(out, struct{ rel, relLower string }{rel: rel, relLower: strings.ToLower(rel)})
			}
		}
		return out
	}()
)

func aiCacheSpecs() []aiDataSpec {
	out := make([]aiDataSpec, len(staticAICacheSpecs))
	for i, s := range staticAICacheSpecs {
		if len(s.spec.Roots) > 0 {
			s.spec.Roots = append([]string(nil), s.spec.Roots...)
		}
		out[i] = s
	}
	return out
}

func buildAICacheSpecs() []aiDataSpec {
	var specs []aiDataSpec
	for _, tool := range []struct {
		id, name, support, cache string
		owners                   []string
	}{
		{"codex", "Codex", "Codex", "", []string{"Codex", "codex", "ChatGPT"}},
		{"claude", "Claude Desktop", "Claude", "com.anthropic.claudefordesktop", []string{"Claude", "Claude-3p", "Claude-Magpie-3p", "Claude Magpie", "claude-magpie"}},
		{"cursor", "Cursor / Cursor Agent", "Cursor", "Cursor", []string{"Cursor", "cursor", "cursor-agent"}},
		{"windsurf", "Windsurf", "Windsurf", "Windsurf", []string{"Windsurf", "windsurf"}},
		{"chatgpt", "ChatGPT", "ChatGPT", "com.openai.chat", []string{"ChatGPT"}},
		{"lmstudio", "LM Studio", "LM Studio", "com.lmstudio.lmstudio", []string{"LM Studio", "LMStudio", "lm-studio"}},
		{"trae", "Trae", "Trae", "Trae", []string{"Trae", "trae"}},
		{"kiro", "Kiro", "Kiro", "Kiro", []string{"Kiro", "kiro"}},
		{"cherrystudio", "Cherry Studio", "CherryStudio", "CherryStudio", []string{"Cherry Studio", "CherryStudio"}},
		{"jan", "Jan", "Jan", "Jan", []string{"Jan", "jan"}},
		{"antigravity", "Antigravity", "Antigravity", "com.google.antigravity", []string{"Antigravity"}},
		{"qoder", "Qoder", "com.qoder.app.stable", "", []string{"Qoder"}},
		{"deepseek", "DeepSeek Harness", "@deepseek-ai/dsh-desktop", "", []string{"DeepSeek Harness"}},
		{"ollama", "Ollama", "", "com.ollama.ollama", []string{"Ollama", "ollama"}},
	} {
		var roots []string
		if tool.cache != "" {
			roots = append(roots, "~/Library/Caches/"+tool.cache)
		}
		switch tool.id {
		case "cursor":
			// Ported from tw93/Mole V1.75.0 lib/clean/dev.sh clean_dev_ai_agents
			for _, name := range []string{"CachedData", "CachedExtensionVSIXs", "DawnGraphiteCache", "DawnWebGPUCache", "logs"} {
				roots = append(roots, "~/Library/Application Support/Cursor/"+name)
			}
		case "trae":
			roots = append(roots, "~/Library/Caches/com.trae.app")
		case "kiro":
			roots = append(roots, "~/Library/Caches/dev.kiro.desktop")
		case "cherrystudio":
			roots = append(roots, "~/Library/Caches/com.kangfenmao.CherryStudio")
		case "jan":
			roots = append(roots, "~/Library/Caches/jan.ai.app")
		case "antigravity":
			roots = append(roots, "~/Library/Caches/antigravity")
		case "qoder":
			for _, name := range []string{"Cache", "Code Cache", "GPUCache", "DawnWebGPUCache", "DawnGraphiteCache"} {
				roots = append(roots, "~/Library/Application Support/com.qoder.app.stable/Partitions/qoder-browser/"+name)
			}
		case "deepseek":
			for _, name := range []string{"DawnGraphiteCache", "DawnWebGPUCache"} {
				roots = append(roots, "~/Library/Application Support/"+tool.support+"/"+name)
			}
		}
		supports := []string{tool.support}
		if tool.id == "claude" {
			supports = append(supports, "Claude-3p", "Claude-Magpie-3p")
		}
		for _, support := range supports {
			if support != "" {
				for _, name := range []string{"Cache", "Code Cache", "GPUCache", "GraphiteDawnCache", "GPUPersistentCache"} {
					roots = append(roots, "~/Library/Application Support/"+support+"/"+name)
				}
			}
		}
		if tool.id == "codex" {
			for _, name := range []string{"Cache", "Code Cache", "GPUCache"} {
				roots = append(roots, "~/Library/Application Support/Codex/Default/"+name)
			}
			// Ported from tw93/Mole V1.76.0 lib/clean/dev.sh clean_codex_desktop_caches
			for _, profile := range []string{"Default", "Default/Partitions/codex-browser-app", "codex-browser-app"} {
				for _, name := range []string{"Cache", "Code Cache"} {
					roots = append(roots, "~/Library/Caches/Codex/"+profile+"/"+name)
				}
			}
		}
		specs = append(specs, aiDataSpec{
			spec: CatalogSpec{ID: "ai_" + tool.id + "_cache", Category: tool.name, Name: tool.name + " · 可重建缓存", Roots: roots, Tier: "safe",
				Reason:  "程序缓存、代码缓存与 GPU 缓存，工具下次运行时会自动重建；不含 Cookies、会话、登录或模型",
				Impact:  "只检查已识别的程序缓存、代码缓存与 GPU 缓存，不包含 Cookies、IndexedDB、Local Storage、会话或模型。工具运行、文件仍被打开或状态不明时保留；处理后可能暂时变慢。",
				Rebuild: "下次运行按需重建"},
			tool: tool.name, band: "可重建缓存", owners: tool.owners,
		})
	}
	// Claim updater leaves before the broader inspection-only runtime roots.
	for _, tool := range []struct {
		id, name string
		roots    []string
		owners   []string
	}{
		{"codex", "Codex", []string{"~/Library/Caches/com.openai.codex/org.sparkle-project.Sparkle/Installation", "~/Library/Caches/com.openai.codex/org.sparkle-project.Sparkle/PersistentDownloads"}, []string{"Codex", "codex", "ChatGPT"}},
		{"claude", "Claude Desktop", []string{"~/Library/Caches/com.anthropic.claudefordesktop.ShipIt"}, []string{"Claude", "Claude-3p", "Claude-Magpie-3p", "Claude Magpie", "claude-magpie"}},
		{"antigravity", "Antigravity", []string{"~/Library/Caches/com.google.antigravity.ShipIt"}, []string{"Antigravity", "antigravity-cli", "gemini"}},
		{"qoder", "Qoder", []string{"~/Library/Caches/qoder-updater"}, []string{"Qoder", "qoder"}},
		{"t3code", "T3 Code", []string{"~/Library/Caches/t3code-updater"}, []string{"T3 Code", "T3 Code (Alpha)", "t3code"}},
	} {
		specs = append(specs, aiDataSpec{
			spec: CatalogSpec{ID: "ai_" + tool.id + "_updater", Category: tool.name, Name: tool.name + " · 更新暂存缓存", Roots: tool.roots, Tier: "review",
				Reason:  "更新下载与安装暂存；确认工具已退出且不再需要这些更新后再选择",
				Impact:  "只处理已识别的更新暂存目录，不包含启动器、会话或凭据。工具运行、文件打开或状态未知时保留；需要时可重新下载更新。",
				Rebuild: "需要时重新下载更新"},
			tool: tool.name, band: "更新暂存缓存", owners: tool.owners,
		})
	}
	// Ported from tw93/Mole V1.72.0 lib/clean/dev.sh clean_t3code_desktop_caches
	specs = append(specs, aiDataSpec{
		spec: CatalogSpec{ID: "ai_t3code_cache", Category: "T3 Code", Name: "T3 Code · 预览缓存", Tier: "safe",
			Roots:   []string{"~/Library/Application Support/t3code-v2", "~/Library/Application Support/T3 Code (Alpha)"},
			Reason:  "只清理浏览器预览分区的程序缓存与代码缓存，不含登录、站点数据或任务历史",
			Impact:  "只处理 t3code-preview 分区内的 Cache 与 Code Cache；保留 Cookies、IndexedDB、Local Storage、Service Worker 和 .t3。工具运行、文件打开或状态未知时保留。",
			Rebuild: "下次运行按需重建"},
		tool: "T3 Code", band: "可重建缓存", owners: []string{"T3 Code", "T3 Code (Alpha)", "t3code"}, previews: true,
	})
	for _, tool := range []struct {
		id, name, tier string
		roots          []string
		owners         []string
	}{
		{"codex", "Codex", "safe", []string{"~/.codex/log"}, []string{"Codex", "codex", "ChatGPT"}},
		{"claude_code", "Claude Code", "safe", []string{"~/.claude/debug"}, []string{"Claude", "claude"}},
		{"copilot", "GitHub Copilot CLI", "safe", []string{"~/.copilot/logs"}, []string{"copilot", "github-copilot"}},
		{"opencode", "OpenCode", "safe", []string{"~/.local/share/opencode/log"}, []string{"opencode", "OpenCode"}},
		{"claude_desktop", "Claude Desktop", "safe", []string{"~/Library/Logs/Claude"}, []string{"Claude"}},
		// Ported from tw93/Mole V1.75.0 lib/clean/dev.sh clean_dev_misc
		{"cursor_agent", "Cursor / Cursor Agent", "safe", []string{"~/.local/share/cursor-agent", "~/Library/Application Support/Cursor/User/globalStorage/anysphere.cursor-agent-worker"}, []string{"Cursor", "cursor", "cursor-agent"}},
		{"antigravity", "Antigravity", "review", []string{"~/.gemini/antigravity-cli/log"}, []string{"Antigravity", "antigravity-cli", "gemini"}},
		{"qoder", "Qoder", "review", []string{"~/.qoder/logs", "~/Library/Application Support/com.qoder.app.stable/logs"}, []string{"Qoder", "qoder"}},
	} {
		specs = append(specs, aiDataSpec{
			spec: CatalogSpec{ID: "ai_" + tool.id + "_logs", Category: tool.name, Name: tool.name + " · 诊断日志", Roots: tool.roots, Tier: tool.tier,
				Reason:  "超过 30 天的旧诊断日志，只影响回看旧排障记录，新日志会自动生成",
				Impact:  "只列出日志目录内最多 200 个已识别普通文件；保留最近 30 天、最新一份、latest 指向的文件及仍被打开的日志。不会读取日志内容。",
				Rebuild: "新日志会重新生成；旧诊断内容不可重建"},
			tool: tool.name, band: "诊断日志", owners: tool.owners, logFiles: true,
		})
	}
	for _, tool := range []struct {
		id, name, band string
		roots          []string
	}{
		{"codex_runtime", "Codex", "运行资料（仅检查）", []string{"~/Library/Caches/com.openai.codex"}},
		{"codex_sessions", "Codex", "会话与附件（仅检查）", []string{"~/.codex/sessions", "~/.codex/archived_sessions", "~/.codex/attachments"}},
		{"codex_workspace_data", "Codex", "工作成果与运行资料（仅检查）", []string{"~/.codex/thread_history_1.sqlite", "~/.codex/visualizations", "~/.codex/plugins", "~/.codex/generated_images", "~/.codex/logs_2.sqlite", "~/.codex/logs_2.sqlite-wal", "~/.codex/computer-use", "~/.codex/cache", "~/.codex/.tmp"}},
		{"claude_sessions", "Claude Code", "会话与文件历史（仅检查）", []string{"~/.claude/projects", "~/.claude/file-history", "~/.claude/paste-cache"}},
		{"claude_desktop_sessions", "Claude Desktop", "会话与配置（仅检查）", []string{"~/Library/Application Support/Claude/claude-code-sessions", "~/Library/Application Support/Claude/IndexedDB", "~/Library/Application Support/Claude/Local Storage"}},
		{"cursor_extensions", "Cursor / Cursor Agent", "已安装扩展（仅检查）", []string{"~/.cursor/extensions"}},
		{"copilot_sessions", "GitHub Copilot CLI", "会话与配置（仅检查）", []string{"~/.copilot/session-state", "~/.copilot/command-history-state", "~/.copilot/session-store.db"}},
		{"opencode_sessions", "OpenCode", "会话与快照（仅检查）", []string{"~/.local/share/opencode/opencode.db", "~/.local/share/opencode/opencode.db-wal", "~/.local/share/opencode/snapshot"}},
		{"gemini_sessions", "Gemini CLI", "会话与配置（仅检查）", []string{"~/.gemini/tmp", "~/.gemini/history", "~/.gemini/antigravity", "~/.gemini/antigravity-cli", "~/.gemini/antigravity-ide", "~/.gemini/antigravity-backup"}},
		{"windsurf_sessions", "Windsurf", "会话与配置（仅检查）", []string{"~/.codeium/windsurf"}},
		{"continue_sessions", "Continue", "会话与索引（仅检查）", []string{"~/.continue/sessions", "~/Library/Application Support/Code/User/globalStorage/continue.continue"}},
		{"cline_sessions", "Cline", "任务与检查点（仅检查）", []string{"~/Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev"}},
		{"roo_sessions", "Roo Code", "任务与检查点（仅检查）", []string{"~/Library/Application Support/Code/User/globalStorage/rooveterinaryinc.roo-cline"}},
		{"copilot_chat_sessions", "GitHub Copilot Chat", "会话与索引（仅检查）", []string{"~/Library/Application Support/Code/User/globalStorage/github.copilot-chat"}},
		{"huggingface_models", "Hugging Face", "模型资源（仅检查）", []string{"~/.cache/huggingface"}},
		{"ollama_models", "Ollama", "模型资源（仅检查）", []string{"~/.ollama/models"}},
		{"lmstudio_models", "LM Studio", "模型资源（仅检查）", []string{"~/.lmstudio/models", "~/.cache/lm-studio/models"}},
		{"pytorch_models", "PyTorch", "模型资源（仅检查）", []string{"~/.cache/torch"}},
		{"whisper_models", "Whisper", "模型资源（仅检查）", []string{"~/.cache/whisper"}},
		{"modelscope_models", "ModelScope", "模型资源（仅检查）", []string{"~/.cache/modelscope"}},
	} {
		spec := CatalogSpec{ID: "ai_" + tool.id, Category: tool.name, Name: tool.name + " · " + strings.TrimSuffix(tool.band, "（仅检查）"), Roots: tool.roots, Tier: "protected",
			Reason:  "会话、历史、扩展或模型：可能仍被恢复或共享使用，不能凭年龄或目录名判断可删，只做检查",
			Impact:  "这里只测量已识别路径，不读取会话或凭据内容。会话、任务历史、文件历史、快照、索引、扩展和模型可能被恢复或共享使用，不以年龄或目录名推断可删除。",
			Rebuild: "由对应工具管理；历史和工作成果不能按缓存重建"}
		switch tool.id {
		case "codex_workspace_data", "copilot_sessions", "opencode_sessions":
			spec.Reason = "数据库本体与 -wal 日志不能按缓存直接删除；如需瘦身，请在工具退出后使用工具自带整理功能。这里只检查，不自动操作数据库。"
			spec.Impact = "这里只测量已识别路径，不读取会话或凭据内容，也不自动操作数据库。数据库本体与 -wal 日志不能按缓存直接删除；如需瘦身，请在工具退出后使用工具自带整理功能。"
		}
		specs = append(specs, aiDataSpec{
			spec: spec,
			tool: tool.name, band: tool.band,
		})
	}
	return specs
}

// Resolve preview partitions and model subdirectories for every catalog consumer;
// safety recognizes the same exact leaves without walking.
func (s *Scanner) aiDataSpecs() []aiDataSpec {
	if s.aiDataSpecsOnce != nil {
		cached := s.aiDataSpecsOnce()
		copied := make([]aiDataSpec, len(cached))
		copy(copied, cached)
		return copied
	}
	return s.resolveAIDataSpecs()
}

func isRealDirChain(base string, segments ...string) bool {
	cur := base
	for _, seg := range segments {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	return true
}

func (s *Scanner) resolveAIDataSpecs() []aiDataSpec {
	specs := aiCacheSpecs()
	for i, entry := range specs {
		if entry.previews {
			var roots []string
			for _, raw := range entry.spec.Roots {
				parent := filepath.Join(s.expand(raw), "Partitions")
				entries, err := readDirEntries(parent)
				if err != nil {
					continue
				}
				for _, partition := range entries {
					if partition.IsDir() && partition.Type()&os.ModeSymlink == 0 && strings.HasPrefix(partition.Name(), "t3code-preview-") {
						for _, leaf := range []string{"Cache", "Code Cache"} {
							if len(roots) >= 200 {
								recordReadWarning(parent, "动态缓存分区较多，只列出上限内的条目；其余未计入本次清理候选")
								break
							}
							roots = append(roots, raw+"/Partitions/"+partition.Name()+"/"+leaf)
						}
					}
				}
			}
			specs[i].spec.Roots = roots
			continue
		}
		if entry.spec.ID == "ai_cursor_cache" {
			// Ported from tw93/Mole V1.75.0 lib/clean/dev.sh clean_dev_ai_agents
			supportBase := filepath.Join(s.home, "Library", "Application Support")
			wsDir := filepath.Join(supportBase, "Cursor", "WebStorage")
			if isRealDirChain(supportBase, "Cursor", "WebStorage") {
				if buckets, err := readDirEntries(wsDir); err == nil {
					added := 0
					for _, bucket := range buckets {
						if !bucket.IsDir() || bucket.Type()&os.ModeSymlink != 0 || isHidden(bucket.Name()) || !appDataComponent(bucket.Name()) {
							continue
						}
						if !isRealDirChain(wsDir, bucket.Name(), "CacheStorage") {
							continue
						}
						if added >= 200 {
							recordReadWarning(wsDir, "动态缓存分区较多，只列出上限内的条目；其余未计入本次清理候选")
							break
						}
						specs[i].spec.Roots = append(specs[i].spec.Roots, "~/Library/Application Support/Cursor/WebStorage/"+bucket.Name()+"/CacheStorage")
						added++
					}
				}
			}
			continue
		}
		if entry.spec.ID == "ai_codex_cache" {
			// Ported from tw93/Mole V1.76.0 lib/clean/dev.sh clean_codex_desktop_caches
			cachesBase := filepath.Join(s.home, "Library", "Caches")
			partDir := filepath.Join(cachesBase, "Codex", "Default", "Partitions")
			if isRealDirChain(cachesBase, "Codex", "Default", "Partitions") {
				if partitions, err := readDirEntries(partDir); err == nil {
					seen := map[string]bool{}
					for _, r := range specs[i].spec.Roots {
						seen[r] = true
					}
					added := 0
					for _, part := range partitions {
						if !part.IsDir() || part.Type()&os.ModeSymlink != 0 || isHidden(part.Name()) || !appDataComponent(part.Name()) {
							continue
						}
						for _, leaf := range []string{"Cache", "Code Cache"} {
							if !isRealDirChain(partDir, part.Name(), leaf) {
								continue
							}
							r := "~/Library/Caches/Codex/Default/Partitions/" + part.Name() + "/" + leaf
							if !seen[r] {
								if added >= 200 {
									recordReadWarning(partDir, "动态缓存分区较多，只列出上限内的条目；其余未计入本次清理候选")
									break
								}
								specs[i].spec.Roots = append(specs[i].spec.Roots, r)
								seen[r] = true
								added++
							}
						}
						if added >= 200 {
							break
						}
					}
				}
			}
			continue
		}
		if entry.spec.ID == "ai_huggingface_models" {
			hfRoot := filepath.Join(s.home, ".cache", "huggingface")
			if topEntries, err := readDirEntries(hfRoot); err == nil {
				var models []string
				tooMany := false
				for _, item := range topEntries {
					if isHidden(item.Name()) {
						continue
					}
					if item.Name() == "hub" && item.IsDir() {
						if hubEntries, err := readDirEntries(filepath.Join(hfRoot, "hub")); err == nil {
							for _, hubItem := range hubEntries {
								if isHidden(hubItem.Name()) {
									continue
								}
								models = append(models, "~/.cache/huggingface/hub/"+hubItem.Name())
								if len(models) > 200 {
									tooMany = true
									break
								}
							}
						} else {
							models = append(models, "~/.cache/huggingface/hub")
						}
					} else {
						models = append(models, "~/.cache/huggingface/"+item.Name())
					}
					if tooMany || len(models) > 200 {
						tooMany = true
						break
					}
				}
				if !tooMany && len(models) > 0 {
					specs[i].spec.Roots = models
				}
			}
		} else if entry.spec.ID == "ai_lmstudio_models" {
			var resolved []string
			for _, raw := range entry.spec.Roots {
				base := s.expand(raw)
				if _, _, gone := s.goneOwner(base); gone {
					resolved = append(resolved, raw)
					continue
				}
				publishers, err := readDirEntries(base)
				if err != nil {
					resolved = append(resolved, raw)
					continue
				}
				// Hidden resources also occupy model storage; this overview never authorizes removal.
				var rootModels []string
				for _, pub := range publishers {
					if !pub.IsDir() {
						rootModels = append(rootModels, raw+"/"+pub.Name())
						continue
					}
					repos, err := readDirEntries(filepath.Join(base, pub.Name()))
					if err != nil || len(repos) == 0 {
						rootModels = append(rootModels, raw+"/"+pub.Name())
						continue
					}
					for _, repo := range repos {
						rootModels = append(rootModels, raw+"/"+pub.Name()+"/"+repo.Name())
					}
				}
				if len(rootModels) > 0 && len(rootModels) <= 200 {
					resolved = append(resolved, rootModels...)
				} else {
					resolved = append(resolved, raw)
				}
			}
			if len(resolved) > 0 {
				specs[i].spec.Roots = resolved
			}
		}
	}
	return specs
}

func aiCleanupData(path, home string) (aiDataSpec, string, bool) {
	path = filepath.Clean(path)
	if home == "" || !withinPath(path, home) || len(path) <= len(home)+1 {
		return aiDataSpec{}, "", false
	}
	relPath := path[len(home)+1:]
	relLower := strings.ToLower(relPath)
	for _, r := range staticAICleanupRules {
		if r.entry.previews {
			if !relWithin(relLower, r.relLower) || len(relPath) <= len(r.rel) {
				continue
			}
			parts := strings.Split(relPath[len(r.rel)+1:], string(filepath.Separator))
			if len(parts) < 3 || !strings.EqualFold(parts[0], "Partitions") || !strings.HasPrefix(strings.ToLower(parts[1]), "t3code-preview-") || !strings.EqualFold(parts[2], "Cache") && !strings.EqualFold(parts[2], "Code Cache") {
				continue
			}
			root := filepath.Join(home, r.rel, parts[0], parts[1], parts[2])
			return r.entry, root, true
		}
		if r.entry.logFiles {
			if len(relPath) > len(r.rel)+1 && relPath[len(r.rel)] == filepath.Separator && strings.EqualFold(relPath[:len(r.rel)], r.rel) {
				rest := relPath[len(r.rel)+1:]
				root := filepath.Join(home, r.rel)
				if !strings.ContainsRune(rest, filepath.Separator) && aiDiagnosticNameInRoot(root, rest, r.entry.tool) {
					if filepath.Dir(path) == root {
						return r.entry, root, true
					}
				}
			}
		} else if relWithin(relLower, r.relLower) {
			return r.entry, filepath.Join(home, r.rel), true
		}
	}
	const codexPartRel = "library/caches/codex/default/partitions"
	if relWithin(relLower, codexPartRel) && len(relPath) > len(codexPartRel)+1 {
		cachesBase := filepath.Join(home, "Library", "Caches")
		partRoot := filepath.Join(cachesBase, "Codex", "Default", "Partitions")
		parts := strings.Split(relPath[len(codexPartRel)+1:], string(filepath.Separator))
		if len(parts) >= 2 && appDataComponent(parts[0]) && !isHidden(parts[0]) && (strings.EqualFold(parts[1], "Cache") || strings.EqualFold(parts[1], "Code Cache")) {
			if isRealDirChain(cachesBase, "Codex", "Default", "Partitions", parts[0], parts[1]) {
				return staticAICodexEntry, filepath.Join(partRoot, parts[0], parts[1]), true
			}
		}
	}
	const cursorWSRel = "library/application support/cursor/webstorage"
	if relWithin(relLower, cursorWSRel) && len(relPath) > len(cursorWSRel)+1 {
		supportBase := filepath.Join(home, "Library", "Application Support")
		wsRoot := filepath.Join(supportBase, "Cursor", "WebStorage")
		parts := strings.Split(relPath[len(cursorWSRel)+1:], string(filepath.Separator))
		if len(parts) >= 2 && appDataComponent(parts[0]) && !isHidden(parts[0]) && strings.EqualFold(parts[1], "CacheStorage") {
			if isRealDirChain(supportBase, "Cursor", "WebStorage", parts[0], parts[1]) {
				return staticAICursorEntry, filepath.Join(wsRoot, parts[0], parts[1]), true
			}
		}
	}
	return aiDataSpec{}, "", false
}

func relWithin(relLower, rootLower string) bool {
	return relLower == rootLower || (len(relLower) > len(rootLower) && relLower[len(rootLower)] == filepath.Separator && strings.HasPrefix(relLower, rootLower))
}

func aiDiagnosticName(name, tool string) bool {
	if strings.HasPrefix(name, ".") {
		return false
	}
	extension := strings.ToLower(filepath.Ext(name))
	return extension == ".log" || tool == "Claude Code" && extension == ".txt"
}

func aiDiagnosticNameInRoot(root, name, tool string) bool {
	if !aiDiagnosticName(name, tool) {
		return false
	}
	if strings.EqualFold(filepath.Base(root), "anysphere.cursor-agent-worker") {
		return strings.HasPrefix(strings.ToLower(name), "cursor-agent-worker-")
	}
	return true
}

func (s *Scanner) aiDataCleanupReason(path, root string, entry aiDataSpec, live bool) string {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return "AI 数据路径无法核验，保持原状"
	}
	rootInfo, err := os.Lstat(root)
	if err != nil || !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return "AI 缓存或日志边界不是普通目录，保持原状"
	}
	// Keep rules protect a tool that still writes these logs; once its owner is gone nothing does.
	_, _, ownerGone := s.goneOwner(path)
	keep := entry.logFiles && !ownerGone
	if entry.logFiles {
		if !info.Mode().IsRegular() {
			return "只按普通诊断文件处理，不移除日志目录"
		}
		if keep && !info.ModTime().Before(time.Now().Add(-30*24*time.Hour)) {
			return "保留最近 30 天的诊断日志"
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
			return "诊断文件与其它路径共享硬链接，保持原状"
		}
		newer := false
		err := walkAIDiagnosticFiles(root, entry.tool, time.Now().Add(aiDiagnosticReadBudget), func(_ string, other os.FileInfo) bool {
			newer = other.ModTime().After(info.ModTime())
			return !newer
		})
		if err != nil {
			recordReadError(root, err)
			return "无法完整核对日志目录，保持原状"
		}
		if keep && !newer {
			return "最新诊断日志保持原状"
		}
	}
	if keep {
		latest := filepath.Join(root, "latest")
		if _, err := os.Lstat(latest); err == nil {
			target, err := os.Stat(latest)
			if err != nil || os.SameFile(info, target) {
				return "latest 日志引用仍需保留，保持原状"
			}
		} else if !os.IsNotExist(err) {
			return "latest 日志引用无法核验，保持原状"
		}
	}
	if !entry.logFiles || !keep {
		processes, err := s.processSnapshot(live)
		if err != nil || strings.TrimSpace(processes) == "" {
			return "进程状态未知，不能证明 AI 数据闲置，保持原状"
		}
		for _, command := range strings.Split(processes, "\n") {
			// Case matters: the Claude Desktop app is "Claude", the Claude Code CLI is "claude".
			name := filepath.Base(strings.TrimSpace(command))
			if entry.previews && strings.Contains(command, "/T3 Code") && strings.Contains(command, ".app/") {
				return entry.tool + " 正在运行，暂缓清理"
			}
			for _, owner := range entry.owners {
				if name == owner || strings.HasPrefix(name, owner+" ") || strings.HasPrefix(name, owner+".") || strings.Contains(command, "/"+owner+".app/") {
					return entry.tool + " 正在运行，暂缓清理"
				}
			}
		}
	}
	open, err := s.aiHandleOpen(path, live)
	if err != nil {
		return "无法确认 AI 数据是否仍被打开，保持原状"
	}
	if open {
		return "仍有进程打开这份 AI 数据，保持原状"
	}
	return ""
}

const aiDiagnosticReadBudget = 2 * time.Second

// Only metadata is read; a later ordinary log is enough to prove this one is not the newest.
func walkAIDiagnosticFiles(root, tool string, deadline time.Time, visit func(string, os.FileInfo) bool) error {
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return os.ErrInvalid
	}
	dir, err := os.Open(root)
	if err != nil {
		return err
	}
	defer dir.Close()
	var pacer fsread.ScanPacer
	count := 0
	for {
		if time.Now().After(deadline) {
			return context.DeadlineExceeded
		}
		items, err := dir.ReadDir(256)
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		pacer.Pace()
		for _, item := range items {
			count++
			if count > 100_000 {
				return errors.New("AI 日志目录核验超过 100000 项上限，保持原状")
			}
			if time.Now().After(deadline) {
				return context.DeadlineExceeded
			}
			if item.IsDir() || item.Type()&os.ModeSymlink != 0 || !aiDiagnosticNameInRoot(root, item.Name(), tool) {
				continue
			}
			info, err := item.Info()
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() && !visit(filepath.Join(root, item.Name()), info) {
				return nil
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
}

func (s *Scanner) scanAIDiagnosticFiles(entry aiDataSpec, claims *catalogClaims) map[string]any {
	spec := entry.spec
	spec.Roots = nil
	partial := false
	for _, raw := range entry.spec.Roots {
		root := s.expand(raw)
		type file struct {
			path  string
			bytes int64
		}
		files := make([]file, 0, 400)
		sortFiles := func() {
			sort.Slice(files, func(left, right int) bool {
				if files[left].bytes != files[right].bytes {
					return files[left].bytes > files[right].bytes
				}
				return files[left].path < files[right].path
			})
		}
		count := 0
		err := walkAIDiagnosticFiles(root, entry.tool, time.Now().Add(aiDiagnosticReadBudget), func(path string, info os.FileInfo) bool {
			count++
			files = append(files, file{path, allocatedSize(info)})
			if len(files) == 400 {
				sortFiles()
				files = files[:200]
			}
			return true
		})
		if err != nil {
			partial = partial || !os.IsNotExist(err)
			recordReadError(root, err)
		}
		sortFiles()
		if count > 200 {
			if err != nil {
				defer recordReadWarning(root, "AI 日志只列出最多 200 个文件；目录读取失败或核验达到时间／条目上限，其余未计入本次清理候选")
			} else {
				defer recordReadWarning(root, "AI 日志只列出最多 200 个文件；其余未计入本次清理候选")
			}
		}
		if len(files) > 200 {
			files = files[:200]
		}
		for _, file := range files {
			spec.Roots = append(spec.Roots, file.path)
		}
	}
	row := s.catalog(spec, claims, nil)
	if row != nil {
		row["path"] = entry.spec.Roots[0]
		row["partial"] = row["partial"] == true || partial
	}
	return row
}

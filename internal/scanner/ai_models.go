package scanner

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/mymoles/mole-studio/internal/fsread"
)

const (
	aiModelReadBudget = 2 * time.Second
	aiModelFileLimit  = 200
	aiManifestLimit   = 2000
	aiManifestBytes   = 4 << 20
)

var (
	ollamaDigestName = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	ollamaBlobName   = regexp.MustCompile(`^sha256-[0-9a-f]{64}(-partial(-.+)?)?$`)
	errAIModelLimit  = errors.New("AI model enumeration limit exceeded")
	aiModelSpecs     = []aiDataSpec{
		{
			spec: CatalogSpec{ID: "ai_ollama_orphans", Category: "Ollama", Name: "Ollama · 孤立模型碎片", Tier: "review",
				Roots:   []string{"~/.ollama/models/blobs"},
				Reason:  "完整核验 manifest 后未被引用的 blob 或中断下载文件；确认不再需要后再选择",
				Impact:  "只处理未被 manifest 引用的精确 blob 文件和下载半成品，不移除完整模型或模型目录。工具运行、文件打开或引用无法完整核验时保留。",
				Rebuild: "需要时重新下载；可从历史还原"},
			tool: "Ollama", band: "孤立模型碎片", owners: []string{"Ollama", "ollama"},
		},
		{
			spec: CatalogSpec{ID: "ai_huggingface_incomplete", Category: "Hugging Face", Name: "Hugging Face · 中断下载残留", Tier: "review",
				Roots:   []string{"~/.cache/huggingface/hub"},
				Reason:  "仅限标准仓库 blobs 目录内的 .incomplete 下载半成品；确认不再需要续传后再选择",
				Impact:  "只处理标准 models、datasets、spaces 仓库 blobs 目录内的 .incomplete 普通文件；完整 blob、快照和其余模型资源保持原状。文件打开或状态未知时保留。",
				Rebuild: "需要时重新下载；可从历史还原"},
			tool: "Hugging Face", band: "中断下载残留",
		},
		{
			spec: CatalogSpec{ID: "ai_lmstudio_incomplete", Category: "LM Studio", Name: "LM Studio · 中断下载残留", Tier: "review",
				Roots:   []string{"~/.lmstudio/models", "~/.cache/lm-studio/models"},
				Reason:  "仅限模型目录内的 .incomplete、.part、.partial、.downloading 下载半成品；确认不再需要续传后再选择",
				Impact:  "只处理模型目录四层以内的精确下载半成品，不移除完整模型或模型目录。工具运行、文件打开或状态未知时保留。",
				Rebuild: "需要时重新下载；可从历史还原"},
			tool: "LM Studio", band: "中断下载残留", owners: []string{"LM Studio", "LMStudio", "lm-studio"},
		},
	}
)

func huggingFaceRepo(name string) bool {
	for _, prefix := range []string{"models--", "datasets--", "spaces--"} {
		if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
			return true
		}
	}
	return false
}

func lmStudioIncomplete(name string) bool {
	for _, suffix := range []string{".incomplete", ".part", ".partial", ".downloading"} {
		if strings.HasSuffix(name, suffix) && len(name) > len(suffix) {
			return true
		}
	}
	return false
}

// Only these individual file shapes reach the model-specific safety check.
func aiModelFile(path, home string) (aiDataSpec, string, bool) {
	path = filepath.Clean(path)
	for _, entry := range aiModelSpecs {
		for _, raw := range entry.spec.Roots {
			root := filepath.Join(home, strings.TrimPrefix(raw, "~/"))
			if home == "" || !withinPath(path, root) || len(path) <= len(root)+1 {
				continue
			}
			parts := strings.Split(path[len(root)+1:], string(filepath.Separator))
			switch entry.spec.ID {
			case "ai_ollama_orphans":
				if len(parts) != 1 || !ollamaBlobName.MatchString(parts[0]) {
					continue
				}
			case "ai_huggingface_incomplete":
				if len(parts) != 3 || !huggingFaceRepo(parts[0]) || parts[1] != "blobs" || !strings.HasSuffix(parts[2], ".incomplete") || len(parts[2]) <= len(".incomplete") {
					continue
				}
			case "ai_lmstudio_incomplete":
				if len(parts) > 4 || !lmStudioIncomplete(parts[len(parts)-1]) {
					continue
				}
			}
			return entry, root, true
		}
	}
	return aiDataSpec{}, "", false
}

// Batches bound memory; SkipDir lets HF avoid traversing snapshots. No links are followed.
func walkAIModelFiles(root string, maxDepth int, deadline time.Time, visit func(string, os.FileInfo) error) error {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case walkSlots <- struct{}{}:
		defer func() { <-walkSlots }()
	case <-timer.C:
		return context.DeadlineExceeded
	}
	var pacer fsread.ScanPacer
	count := 0
	var walk func(string, int) error
	walk = func(dir string, depth int) error {
		if time.Now().After(deadline) {
			return context.DeadlineExceeded
		}
		info, err := os.Lstat(dir)
		if err != nil {
			return err
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return os.ErrInvalid
		}
		if info.Mode().Perm()&0o444 == 0 || info.Mode().Perm()&0o111 == 0 {
			return os.ErrPermission
		}
		f, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil || !opened.IsDir() || !os.SameFile(info, opened) {
			return os.ErrInvalid
		}
		for {
			if time.Now().After(deadline) {
				return context.DeadlineExceeded
			}
			entries, err := f.ReadDir(128)
			if err != nil && !errors.Is(err, io.EOF) {
				return err
			}
			pacer.Pace()
			for _, entry := range entries {
				count++
				if count > 100_000 {
					return errAIModelLimit
				}
				if time.Now().After(deadline) {
					return context.DeadlineExceeded
				}
				info, err := entry.Info()
				if err != nil {
					return err
				}
				path := filepath.Join(dir, entry.Name())
				if err := visit(path, info); err != nil {
					if errors.Is(err, filepath.SkipDir) {
						continue
					}
					return err
				}
				if info.IsDir() && (maxDepth == 0 || depth+1 < maxDepth) {
					if err := walk(path, depth+1); err != nil {
						return err
					}
				}
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
		}
	}
	return walk(root, 0)
}

func readOllamaReferences(home string, deadline time.Time) (map[string]bool, error) {
	if !isRealDirChain(home, ".ollama", "models", "manifests") {
		return nil, os.ErrInvalid
	}
	refs := map[string]bool{}
	count := 0
	err := walkAIModelFiles(filepath.Join(home, ".ollama/models/manifests"), 0, deadline, func(path string, info os.FileInfo) error {
		if info.Mode()&os.ModeSymlink != 0 {
			return os.ErrInvalid
		}
		if info.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() {
			return os.ErrInvalid
		}
		count++
		if count > aiManifestLimit || info.Size() > aiManifestBytes {
			return errAIModelLimit
		}
		if info.Mode().Perm()&0o444 == 0 {
			return os.ErrPermission
		}
		f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return err
		}
		defer f.Close()
		opened, err := f.Stat()
		if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
			return os.ErrInvalid
		}
		data, err := io.ReadAll(io.LimitReader(f, aiManifestBytes+1))
		if err != nil {
			return err
		}
		if len(data) > aiManifestBytes {
			return errAIModelLimit
		}
		finished, err := f.Stat()
		if err != nil || finished.Size() != opened.Size() || !finished.ModTime().Equal(opened.ModTime()) {
			return os.ErrInvalid
		}
		if time.Now().After(deadline) {
			return context.DeadlineExceeded
		}
		var manifest struct {
			Config struct{ Digest string }
			Layers []struct{ Digest string }
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			return err
		}
		digests := []string{manifest.Config.Digest}
		for _, layer := range manifest.Layers {
			digests = append(digests, layer.Digest)
		}
		for _, digest := range digests {
			if !ollamaDigestName.MatchString(digest) {
				return os.ErrInvalid
			}
			refs["sha256-"+digest[len("sha256:"):]] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, os.ErrInvalid
	}
	return refs, nil
}

func (s *Scanner) ollamaReferences(live bool) (map[string]bool, error) {
	if !live && s.ollamaRefsOnce != nil {
		return s.ollamaRefsOnce()
	}
	return readOllamaReferences(s.home, time.Now().Add(aiModelReadBudget))
}

func (s *Scanner) aiModelCleanupReason(path, root string, entry aiDataSpec, live bool) string {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "模型残留不是可核验的普通文件，保持原状"
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
		return "模型文件与其它路径共享硬链接，保持原状"
	}
	parent := filepath.Dir(path)
	if !isRealDirChain(s.home, strings.Split(parent[len(s.home)+1:], string(filepath.Separator))...) {
		return "模型残留路径经过符号链接或目录无法核验，保持原状"
	}
	if entry.spec.ID == "ai_ollama_orphans" {
		refs, err := s.ollamaReferences(live)
		if err != nil {
			return "Ollama manifest 引用无法完整核验，模型碎片保持原状"
		}
		if refs[filepath.Base(path)] {
			return "Ollama manifest 仍引用这份模型文件，保持原状"
		}
	}
	return s.aiDataCleanupReason(path, root, entry, live)
}

func (s *Scanner) scanAIModels(claims *catalogClaims) []map[string]any {
	var rows []map[string]any
	for _, entry := range aiModelSpecs {
		spec := entry.spec
		spec.Roots = nil
		partial := false
		count := 0
		deadline := time.Now().Add(aiModelReadBudget)
		for _, raw := range entry.spec.Roots {
			root := s.expand(raw)
			if !exists(root) {
				continue
			}
			if !isRealDirChain(s.home, strings.Split(strings.TrimPrefix(raw, "~/"), string(filepath.Separator))...) {
				recordReadWarning(root, "模型目录经过符号链接或无法核验，未列出下载残留")
				continue
			}
			var refs map[string]bool
			depth := 4
			switch spec.ID {
			case "ai_ollama_orphans":
				var err error
				refs, err = s.ollamaReferences(false)
				if err != nil {
					recordReadWarning(filepath.Join(s.home, ".ollama/models/manifests"), "Ollama manifest 引用无法完整核验（读取失败、格式异常或达到 2 秒／2000 文件／单文件 4 MiB 上限），未列出模型碎片")
					continue
				}
				depth = 1
				deadline = time.Now().Add(aiModelReadBudget)
			case "ai_huggingface_incomplete":
				depth = 3
			}
			err := walkAIModelFiles(root, depth, deadline, func(path string, info os.FileInfo) error {
				if spec.ID == "ai_huggingface_incomplete" && info.IsDir() {
					parts := strings.Split(path[len(root)+1:], string(filepath.Separator))
					if len(parts) == 1 && huggingFaceRepo(parts[0]) || len(parts) == 2 && parts[1] == "blobs" {
						return nil
					}
					return filepath.SkipDir
				}
				if !info.Mode().IsRegular() {
					return nil
				}
				// Shared inodes do not free their reported bytes when just one name is removed.
				if stat, ok := info.Sys().(*syscall.Stat_t); ok && stat.Nlink > 1 {
					return nil
				}
				if _, _, known := aiModelFile(path, s.home); !known || refs[filepath.Base(path)] {
					return nil
				}
				count++
				if count > aiModelFileLimit {
					return errAIModelLimit
				}
				spec.Roots = append(spec.Roots, path)
				return nil
			})
			if err != nil {
				partial = true
				recordReadWarning(root, "模型残留每个工具最多列出 200 个文件；读取失败或达到时间／条目上限，其余未计入本次清理候选")
				if count > aiModelFileLimit {
					break
				}
			}
		}
		if row := s.catalog(spec, claims, nil); row != nil {
			row["tool"], row["band"] = entry.tool, entry.band
			row["partial"] = row["partial"] == true || partial
			rows = append(rows, row)
		}
	}
	return rows
}

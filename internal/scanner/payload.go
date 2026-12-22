package scanner

import (
	"maps"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/mymoles/mole-studio/internal/fsread"
	"github.com/mymoles/mole-studio/internal/power"
	"github.com/mymoles/mole-studio/internal/telemetry"
)

var fullScanMu sync.Mutex

// FullScanPayload is what the frontend's onNativeRealScanComplete receives: the
// state of the whole machine, as the Swift app's buildFullScanPayload sent it.
type FullScanPayload struct {
	FreeDiskGb             float64          `json:"freeDiskGb"`
	TotalDiskGb            float64          `json:"totalDiskGb"`
	MemTotalGb             float64          `json:"memTotalGb"`
	CPUModel               string           `json:"cpuModel"`
	AppsList               []map[string]any `json:"appsList"`
	OrphanLeftovers        []map[string]any `json:"orphanLeftoversList"`
	LargeFiles             []map[string]any `json:"largeFiles"`
	InstallerFiles         []map[string]any `json:"installerFiles"`
	PurgeItems             []map[string]any `json:"purgeItems"`
	CleanGroups            []map[string]any `json:"cleanGroups"`
	CleanExcludedRoots     []map[string]any `json:"cleanExcludedRoots"`
	AIMoonBands            []map[string]any `json:"aiMoonBands"`
	AIExcludedRoots        []map[string]any `json:"aiExcludedRoots"`
	AISessionRetentionDays int              `json:"aiSessionRetentionDays"`
	// HomePath is the absolute home directory. The page cannot expand ~ on its
	// own, so without it every "move to Trash" in the space analyzer failed.
	HomePath string `json:"homePath"`
	// Whitelist is the editable protection list, without the FINDER_METADATA
	// sentinel and with composite "a & b" lines split apart.
	Whitelist []string `json:"whitelist"`
	// WhitelistWarnings are the entries mole refused to load, so the page can
	// say why a line it shows is not protecting anything.
	WhitelistWarnings []string         `json:"whitelistWarnings"`
	ReadWarnings      []map[string]any `json:"readWarnings"`
	// PurgeRoots are the folders build cleanup scans, and why it could not.
	PurgeRoots PurgeRoots `json:"purgeRoots"`
}

// BuildFullScanPayload measures the whole machine for the frontend's scan
// complete event.
func (s *Scanner) BuildFullScanPayload() FullScanPayload {
	return s.BuildFullScanPayloadWithAppsReady(nil)
}

// BuildFullScanPayloadWithAppsReady publishes an independent application
// snapshot as soon as that section finishes, before waiting for other modules.
func (s *Scanner) BuildFullScanPayloadWithAppsReady(onApps func(apps []map[string]any, homePath string)) FullScanPayload {
	var payload FullScanPayload
	fsread.WithBackgroundPriority(func() { payload = s.buildFullScanPayload(onApps) })
	return payload
}

func (s *Scanner) buildFullScanPayload(onApps func([]map[string]any, string)) FullScanPayload {
	fullScanMu.Lock()
	defer fullScanMu.Unlock()
	policy := s.refreshWhitelist()
	// Resolve the saved Mole project scope once. The displayed roots and the
	// concurrent build scan must not read different revisions of purge_paths.
	purgeRoots := s.PurgeRoots()
	view := s.scanView()
	warningScopes := view.scanWarningScopes(purgeRoots)
	warningRoots := []string{s.home}
	for _, section := range warningScopes {
		warningRoots = append(warningRoots, section.roots...)
	}
	clearReadWarningsForRoots(warningRoots)
	freeGB, totalGB := s.queryDiskSpace()
	_, memTotalGB := s.queryMemoryUsage()
	payload := FullScanPayload{
		FreeDiskGb:             round2(freeGB),
		TotalDiskGb:            round2(totalGB),
		MemTotalGb:             round2(memTotalGB),
		CPUModel:               s.queryCPUModel(),
		HomePath:               s.home,
		PurgeRoots:             purgeRoots,
		AISessionRetentionDays: AISessionRetentionDays(),
	}
	// The sections read the disk independently: each keeps its own claims and
	// shares only locked state (whitelist, read warnings, icon cache), so they
	// run side by side, with apps first. The view shares one `ps` table and one
	// lsof snapshot between them.
	view.projects = sync.OnceValue(func() projectDiscovery { return view.discoverProjects(purgeRoots.AbsolutePaths()) })
	runScanSections([]func(){
		func() {
			payload.AppsList = view.scanInstalledApps()
			if onApps != nil {
				apps := slices.Clone(payload.AppsList)
				for i, app := range apps {
					apps[i] = maps.Clone(app)
					if paths, ok := app["subpaths"].([]map[string]any); ok {
						paths = slices.Clone(paths)
						for j, path := range paths {
							paths[j] = maps.Clone(path)
						}
						apps[i]["subpaths"] = paths
					}
				}
				onApps(apps, s.home)
			}
		},
		func() { payload.CleanGroups = view.scanCleanGroups() },
		func() { payload.AIMoonBands = view.scanAICaches() },
		func() { payload.PurgeItems = view.scanBuildArtifactsWithRoots(purgeRoots.AbsolutePaths()) },
		func() { payload.OrphanLeftovers = view.scanOrphanedLeftovers() },
		func() { payload.LargeFiles = view.scanLargeFiles() },
		func() { payload.InstallerFiles = view.scanInstallerPackages() },
		func() { payload.CleanExcludedRoots = view.cleanExcludedRoots() },
		func() { payload.AIExcludedRoots = view.aiExcludedRoots() },
	})
	payload.Whitelist = s.UserWhitelistPaths()
	payload.WhitelistWarnings = policy.Warnings
	payload.ReadWarnings = view.scopedReadWarningsWithScopes(purgeRoots, warningScopes)
	return payload
}

func runScanSections(sections []func()) {
	jobs := make(chan func())
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fsread.WithBackgroundPriority(func() {
				for section := range jobs {
					section()
				}
			})
		}()
	}
	for _, section := range sections {
		jobs <- section
	}
	close(jobs)
	wg.Wait()
}

// scanView is the scanner a full scan runs its sections on: the same probes and
// process cache setting, plus one lazily taken system-wide open-file snapshot
// for display-time checks. It is never used at the move boundary.
func (s *Scanner) scanView() *Scanner {
	view := &Scanner{
		home:            s.home,
		appDirs:         s.appDirs,
		systemLibrary:   s.systemLibrary,
		systemTCCPath:   s.systemTCCPath,
		processProbe:    s.processProbe,
		handleProbe:     s.handleProbe,
		installProbe:    s.installProbe,
		builderProbe:    s.builderProbe,
		aiUnits:         s.aiUnits,
		processTTL:      s.processTTL,
		whitelistFrozen: true,
	}
	snapshot := sync.OnceValue(openFileSnapshot)
	view.openSnapshot = func(path string) (bool, error) { return snapshot()(path) }
	view.runningAppSnapshot = sync.OnceValues(func() ([]appOwner, error) { return view.runningAppOwners(true) })
	view.aiDataSpecsOnce = sync.OnceValue(view.resolveAIDataSpecs)
	view.ollamaRefsOnce = sync.OnceValues(func() (map[string]bool, error) {
		return readOllamaReferences(view.home, time.Now().Add(aiModelReadBudget))
	})
	return view
}

// Telemetry is what the frontend's onNativeRealTelemetry receives.
type Telemetry struct {
	CPU         *float64          `json:"cpu"`
	FreeDiskGb  float64           `json:"freeDiskGb"`
	TotalDiskGb float64           `json:"totalDiskGb"`
	MemUsedGb   *float64          `json:"memUsedGb"`
	MemTotalGb  float64           `json:"memTotalGb"`
	Memory      *telemetry.Memory `json:"memory"`
	// Omitted while the cached table is unchanged: the page keeps its list on
	// undefined, and a pointer to a nil slice still sends null to clear it.
	Processes *[]map[string]any `json:"processes,omitempty"`
	Power     PowerPayload      `json:"power"`

	// Hardware counters beyond CPU/memory/disk. Each is omitted when this Mac
	// does not expose it, so the page can say "no sensor" instead of zero.
	Net      *telemetry.Net    `json:"net,omitempty"`
	DiskIO   *telemetry.DiskIO `json:"diskIo,omitempty"`
	GPUPct   *float64          `json:"gpuPct,omitempty"`
	CPUTempC *float64          `json:"cpuTempC,omitempty"`
	Fans     []int             `json:"fans,omitempty"`
}

// PowerPayload is the power part of the telemetry: thermal, memory pressure,
// and the battery when the machine has one.
type PowerPayload struct {
	Thermal     string         `json:"thermal"`
	MemPressure string         `json:"memPressure"`
	Battery     map[string]any `json:"battery,omitempty"`
}

// batteryPayload is the frontend's shape for the battery, which omits every
// field the battery does not report.
func batteryPayload(b *power.Battery) map[string]any {
	out := map[string]any{
		"charging": b.Charging,
		"plugged":  b.Plugged,
		"full":     b.Full,
	}
	if b.Percent != nil {
		out["percent"] = *b.Percent
	}
	if b.HealthPct != nil {
		out["healthPct"] = *b.HealthPct
	}
	if b.Cycles != nil {
		out["cycles"] = *b.Cycles
	}
	if b.TempC != nil {
		out["tempC"] = *b.TempC
	}
	if b.Minutes != nil {
		out["minutes"] = *b.Minutes
	}
	if b.AdapterWatts != nil {
		out["adapterWatts"] = *b.AdapterWatts
	}
	return out
}

// BuildTelemetry samples the machine for the telemetry event. The process list
// (~64 KB) is left out when it is the cached one, unless withProcesses asks for
// it, as a page that has just opened needs.
func (s *Scanner) BuildTelemetry(withProcesses bool) Telemetry {
	host := telemetry.HostSample()
	cpu := s.cpuShare(host)
	processes, freshProcesses := s.cachedProcesses()
	freeGB, totalDiskGB := s.queryDiskSpace()
	usedGB, totalGB := s.memoryUsage(host)
	snapshot := power.Take()
	payload := PowerPayload{
		Thermal:     snapshot.Thermal,
		MemPressure: snapshot.MemPressure,
	}
	if snapshot.Battery != nil {
		payload.Battery = batteryPayload(snapshot.Battery)
	}
	hardware := telemetry.Shared.Snapshot()
	reading := Telemetry{
		CPU:         roundPtr(cpu, 1),
		FreeDiskGb:  round2(freeGB),
		TotalDiskGb: round2(totalDiskGB),
		MemUsedGb:   roundPtr(usedGB, 2),
		MemTotalGb:  round2(totalGB),
		Memory:      host.Memory,
		Power:       payload,
		Net:         hardware.Net,
		DiskIO:      hardware.DiskIO,
		GPUPct:      roundPtr(hardware.GPUPct, 0),
		CPUTempC:    roundPtr(hardware.CPUTempC, 1),
		Fans:        hardware.Fans,
	}
	if withProcesses || freshProcesses {
		reading.Processes = &processes
	}
	return reading
}

// scanHomeTreemap measures the user's top-level folders for the disk analyzer's
// overview.
func (s *Scanner) scanHomeTreemap() []map[string]any {
	names := []string{
		"Library", "Downloads", "Documents", "Desktop", "Movies",
		"Pictures", "Music", "Projects", "Developer",
	}
	type row struct {
		name  string
		path  string
		bytes int64
	}
	var rows []row
	for _, name := range names {
		path := s.home + "/" + name
		if !exists(path) {
			continue
		}
		size := s.fastDirectorySize(path, catalogRootFileCap)
		if size.bytes > 0 {
			rows = append(rows, row{name: name, path: "~/" + name, bytes: size.bytes})
		}
	}
	var total int64
	for _, r := range rows {
		total += r.bytes
	}
	if total <= 0 {
		return nil
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].bytes > rows[j].bytes })
	tiles := []map[string]any{}
	x := 0.0
	for _, r := range rows {
		pct := float64(r.bytes) / float64(total) * 100
		width := pct
		if width < 8 {
			width = 8
		}
		tiles = append(tiles, map[string]any{
			"name":     r.name,
			"path":     r.path,
			"sizeGb":   gb(r.bytes),
			"pct":      round1(pct),
			"color":    "linear-gradient(145deg, #3b6fd4, #254b9e)",
			"files":    0,
			"x":        x,
			"y":        0,
			"w":        width,
			"h":        100,
			"children": []map[string]any{},
		})
		x += width
	}
	return tiles
}

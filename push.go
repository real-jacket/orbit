package main

// This file holds the three things the shell pushes INTO the page: the live
// telemetry snapshot, a disk analysis result, and the results of the full
// system scan.
//
// The Swift app built each payload, serialised it, and evaluated
//
//	if (window.onNativeRealTelemetry) window.onNativeRealTelemetry(<json>);
//
// in the main web view and, when it was open, in the popover. The Go side does
// the same thing through Page.Eval, which is safe to call from any goroutine
// because MyGo posts it to the main thread itself.
//
// Eval is given an EXPRESSION, not a statement: MyGo first tries to compile the
// snippet as an expression (so it can return a value), and only falls back to a
// function body when that fails with a syntax error. An `if (...) call(...);`
// statement always fails that first attempt, and on WebKit each failed attempt
// surfaces in the page as a cross-origin "Script error." — once per push, every
// 1.5 seconds. A conditional expression compiles on the first try, so it costs
// one eval instead of two and leaves the page's error log alone.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/mymoles/mole-studio/internal/analyze"
	"github.com/mymoles/mole-studio/internal/scanner"
)

// evaluate runs a statement in every page that shows the app: the main window
// and the menu-bar panel. Operation receipts also reach a retained hidden panel.
func evaluate(script string, includeHidden ...bool) {
	debugEval := os.Getenv("MOLE_DEBUG") != ""
	run := func(page *mygo.Page) {
		if page == nil {
			return
		}
		if _, err := page.Eval(script); err != nil && debugEval {
			fmt.Fprintf(os.Stderr, "mole: eval failed: %v\n", err)
		}
	}
	if w := activeMainWindow(); w != nil {
		run(w.Page())
	}
	if w := flyoutWindow.Load(); w != nil && !w.IsDestroyed() && (w.IsVisible() || len(includeHidden) > 0 && includeHidden[0]) {
		run(w.Page())
	}
}

// pushRealTelemetryNow sends the full live snapshot, process list included.
func pushRealTelemetryNow() { pushRealTelemetry(true) }

// pushRealTelemetry sends the live CPU, memory, disk, process and power
// snapshot to the page and updates the menu-bar tooltip. It does its measuring
// on its own goroutine, since sampling processes and the battery takes long
// enough to be felt on the main thread — the Swift app used a background queue
// for the same reason. The timer passes withProcesses=false: the process list
// is cached for several ticks and is 90% of the payload, so a tick that has no
// fresh list omits it and the page keeps the one it has.
func pushRealTelemetry(withProcesses bool) {
	go func() {
		snapshot := scanner.Shared.BuildTelemetry(withProcesses)
		if trayItem != nil {
			trayItem.SetToolTip(telemetryToolTip(snapshot.CPU, snapshot.Power.MemPressure, snapshot.FreeDiskGb))
		}
		evaluate("window.onNativeRealTelemetry ? window.onNativeRealTelemetry(" + jsonOf(snapshot) + ") : undefined")
	}()
}

// analyzeQueue keeps at most one disk scan running. Each run can take half a
// minute on a big directory, and the page asks again on every drill-down, so
// without this the requests pile up behind each other and the last answer
// arrives long after the one the user is waiting for.
var analyzeQueue struct {
	mu      sync.Mutex
	running bool
	current analyzeRequest
	next    *analyzeRequest
}

type analyzeRequest struct {
	path    string
	refresh bool
	id      string
}

// pushAnalyzeProgress forwards one scan progress tick to the page, which only
// redraws the "已扫描 N 个文件" line: the treemap waits for the finished tree.
func pushAnalyzeProgress(progress analyze.Progress) {
	analyzeQueue.mu.Lock()
	progress.RequestID = analyzeQueue.current.id
	analyzeQueue.mu.Unlock()
	evaluate("window.onNativeAnalyzeProgress ? window.onNativeAnalyzeProgress(" + jsonOf(progress) + ") : undefined")
}

// pushDiskAnalyze sends an analyze result to the page. An empty path asks
// for the overview of the root volume; anything else analyses that directory
// and the page hangs the result under the tile it already has for it. A request
// that arrives while one is running replaces the pending one, so the newest
// click wins instead of every click being queued. The running scan is only
// canceled when the new request cannot use its tree.
func pushDiskAnalyze(path string, refresh bool, requestID string) {
	request := analyzeRequest{path: path, refresh: refresh, id: requestID}
	analyzeQueue.mu.Lock()
	if analyzeQueue.running {
		analyzeQueue.next = &request
		analyze.Shared.CancelUnlessCovering(expandTilde(path), refresh)
		analyzeQueue.mu.Unlock()
		return
	}
	analyzeQueue.running = true
	analyzeQueue.current = request
	analyzeQueue.mu.Unlock()

	go func() {
		current := request
		for {
			payload := analyze.PayloadFor(expandTilde(current.path), current.refresh)
			payload.RequestID = current.id
			classifyRestricted(payload.Restricted)
			for i := range payload.Treemap2D {
				tile := &payload.Treemap2D[i]
				tile.ProtectionReason = scanner.Shared.CleanupReason(tile.Path)
				if tile.Partial {
					tile.ProtectionReason = "目录尚未完整读取，进入检查或重新扫描后再处理"
				}
			}
			for i := range payload.LargeFiles {
				file := &payload.LargeFiles[i]
				file.ProtectionReason = scanner.Shared.CleanupReason(file.Path)
			}
			if payload.Aggregated != nil {
				for i := range payload.Aggregated.Items {
					item := &payload.Aggregated.Items[i]
					item.ProtectionReason = scanner.Shared.CleanupReason(item.Path)
				}
			}
			evaluate("window.onNativeDiskAnalyze ? window.onNativeDiskAnalyze(" + jsonOf(payload) + ") : undefined")

			analyzeQueue.mu.Lock()
			if analyzeQueue.next == nil {
				analyzeQueue.running = false
				analyzeQueue.mu.Unlock()
				return
			}
			current = *analyzeQueue.next
			analyzeQueue.current = current
			analyzeQueue.next = nil
			analyzeQueue.mu.Unlock()
		}
	}()
}

func cancelDiskAnalyze(requestID string) {
	analyzeQueue.mu.Lock()
	dropped := analyzeQueue.next != nil && analyzeQueue.next.id == requestID
	if dropped {
		analyzeQueue.next = nil
	}
	if requestID == "" || requestID == analyzeQueue.current.id {
		analyze.Shared.Cancel()
	}
	analyzeQueue.mu.Unlock()
	if dropped {
		payload := analyze.Payload{RequestID: requestID, ScanStatus: "canceled", Error: "扫描请求已取消，尚未开始读取；旧结果保持原状"}
		evaluate("window.onNativeDiskAnalyze ? window.onNativeDiskAnalyze(" + jsonOf(payload) + ") : undefined")
	}
}

// pushTrashResult sends the receipt for one trash request. The page only
// claims "已成功清理" when this arrives, and it reports the refused and failed
// paths instead of hiding them.
func pushTrashResult(requestID string, outcome scanner.TrashOutcome, configRefs []scanner.ConfigRef, services *scanner.UninstallReceipt) {
	moved := make([]map[string]any, 0, len(outcome.Moved))
	for _, entry := range outcome.Moved {
		moved = append(moved, map[string]any{"original": entry.Original, "trashed": entry.Trashed})
	}
	skipped := make([]map[string]any, 0, len(outcome.Skipped))
	for _, entry := range outcome.Skipped {
		skipped = append(skipped, map[string]any{"path": entry.Path, "reason": entry.Reason})
	}
	failed := make([]map[string]any, 0, len(outcome.Failed))
	for _, entry := range outcome.Failed {
		failed = append(failed, map[string]any{"path": entry.Path, "error": entry.Error, "pane": entry.Pane})
	}
	payload := map[string]any{
		"requestId":    requestID,
		"requested":    outcome.Requested,
		"movedCount":   len(outcome.Moved),
		"moved":        moved,
		"skipped":      skipped,
		"failed":       failed,
		"restoreError": outcome.RestoreError,
	}
	if configRefs != nil { // only an uninstall asks for them; file and line, never the line's text
		payload["configRefs"] = configRefs
	}
	if services != nil { // only an uninstall: what was stopped, started again, failed, and the Homebrew note
		payload["services"] = services
	}
	evaluate("window.onNativeTrashResult ? window.onNativeTrashResult("+jsonOf(payload)+") : undefined", true)
}

// pushRestoreResult sends the receipt for a restore request.
func pushRestoreResult(requestID string, outcome scanner.RestoreOutcome) {
	restored := append([]string{}, outcome.Restored...)
	failed := make([]map[string]any, 0, len(outcome.Failed))
	for _, entry := range outcome.Failed {
		failed = append(failed, map[string]any{"path": entry.Path, "error": entry.Error})
	}
	payload := map[string]any{
		"requestId":     requestID,
		"requested":     outcome.Requested,
		"restored":      restored,
		"restoredCount": len(restored),
		"failed":        failed,
		"restarted":     append([]string{}, outcome.Restarted...),
		"restartFailed": append([]scanner.ServiceFailure{}, outcome.RestartFailed...),
	}
	evaluate("window.onNativeRestoreResult ? window.onNativeRestoreResult(" + jsonOf(payload) + ") : undefined")
}

// pushMeasureResult sends the receipt for one on-demand full measurement.
func pushMeasureResult(requestID string, outcome scanner.MeasureOutcome) {
	payload := map[string]any{
		"requestId": requestID, "path": outcome.Path, "ok": outcome.OK, "bytes": outcome.Bytes,
		"sizeGb": outcome.SizeGb, "files": outcome.Files, "partial": outcome.Partial, "reason": outcome.Reason,
	}
	evaluate("window.onNativeMeasureResult ? window.onNativeMeasureResult(" + jsonOf(payload) + ") : undefined")
}

// pushOptimizePlan sends the diagnosis the 系统加速 page lists before anything runs.
func pushOptimizePlan(requestID string, plan scanner.OptimizePlan) {
	evaluate("window.onNativeOptimizePlan ? window.onNativeOptimizePlan(" + jsonOf(map[string]any{"requestId": requestID, "items": plan.Items}) + ") : undefined")
}

// pushOptimizeReceipt sends one finished task as soon as it ends.
func pushOptimizeReceipt(requestID string, receipt scanner.OptimizeReceipt) {
	evaluate("window.onNativeOptimizeResult ? window.onNativeOptimizeResult(" + jsonOf(map[string]any{"requestId": requestID, "receipt": receipt}) + ") : undefined")
}

// pushOptimizeDone marks the end of a run; err is set when it never started.
func pushOptimizeDone(requestID string, err error) {
	payload := map[string]any{"requestId": requestID, "done": true, "ok": err == nil}
	if err != nil {
		payload["error"] = err.Error()
	}
	evaluate("window.onNativeOptimizeResult ? window.onNativeOptimizeResult(" + jsonOf(payload) + ") : undefined")
}

func pushOptimizeUndo(requestID, id string, receipt scanner.OptimizeReceipt, err error) {
	payload := map[string]any{"requestId": requestID, "id": id, "ok": err == nil && receipt.OK, "receipt": receipt}
	if err != nil {
		payload["error"] = err.Error()
	}
	evaluate("window.onNativeOptimizeUndo ? window.onNativeOptimizeUndo(" + jsonOf(payload) + ") : undefined")
}

// pushDoctorReport sends the 体检 rows the page renders.
func pushDoctorReport(requestID string, checks []map[string]any) {
	if checks == nil {
		checks = []map[string]any{}
	}
	evaluate("window.onNativeDoctorReport ? window.onNativeDoctorReport("+jsonOf(map[string]any{"requestId": requestID, "checks": checks})+") : undefined", true)
}

// pushTheme tells both pages the app's effective appearance, including a hidden panel.
func pushTheme(theme string) {
	evaluate("window.onNativeTheme ? window.onNativeTheme("+jsonOf(theme)+") : undefined", true)
}

// pushFlyoutLanguage tells the menu-bar panel which language the main window
// chose: the panel is usually hidden, so it cannot
// go through evaluate.
func pushFlyoutLanguage(lang string) {
	if w := flyoutWindow.Load(); w != nil && !w.IsDestroyed() {
		_, _ = w.Page().Eval("window.onNativeLanguage ? window.onNativeLanguage(" + jsonOf(lang) + ") : undefined")
	}
}

// pushCaffeinateState tells both pages whether the display is being kept awake.
// The state lives in Go, so the window and the menu-bar panel cannot disagree
// and a caffeinate that exits on its own timer still turns the switch off.
func pushCaffeinateState(active bool) {
	evaluate("window.onNativeCaffeinate ? window.onNativeCaffeinate("+jsonOf(map[string]any{"active": active})+") : undefined", true)
}

func pushCachePurgeResult(result map[string]any) {
	evaluate("window.onNativeCachePurgeResult ? window.onNativeCachePurgeResult("+jsonOf(result)+") : undefined", true)
}

func pushCachePurgeAuthStatus(status cachePurgeAuthStatus) {
	evaluate("window.onNativeCachePurgeAuthStatus ? window.onNativeCachePurgeAuthStatus("+jsonOf(status)+") : undefined", true)
}

// pushWhitelistChanged tells the page the protection list changed, so it can
// redraw the whitelist view and rescan without guessing.
func pushWhitelistChanged(action, path string, policy scanner.Whitelist, err error, alreadyExists bool, removedCount int) {
	payload := map[string]any{
		"action":    action,
		"path":      path,
		"whitelist": scanner.Shared.UserWhitelistPaths(),
		"warnings":  policy.Warnings,
		"ok":        err == nil,
	}
	if alreadyExists {
		payload["alreadyExists"] = true
	}
	if removedCount > 0 {
		payload["removedCount"] = removedCount
	}
	if err != nil {
		payload["error"] = err.Error()
	}
	evaluate("window.onNativeWhitelistChanged ? window.onNativeWhitelistChanged(" + jsonOf(payload) + ") : undefined")
}

// pushPurgeRootsChanged tells the page the build-cleanup scope changed, or why
// the edit was refused.
func pushPurgeRootsChanged(action, path string, roots scanner.PurgeRoots, err error) {
	payload := map[string]any{"action": action, "path": path, "purgeRoots": roots, "ok": err == nil}
	if err != nil {
		payload["error"] = err.Error()
	}
	evaluate("window.onNativePurgeRootsChanged ? window.onNativePurgeRootsChanged(" + jsonOf(payload) + ") : undefined")
}

// pushRealSystemScanNow scans installed apps, leftovers, installer
// packages and the clean groups, then sends the whole payload to the page.
const (
	autoScanCleanCooldown = 15 * time.Minute
	autoScanDirtyCooldown = 3 * time.Minute
)

var systemScanQueue struct {
	sync.Mutex
	running             bool
	again               bool
	background          bool
	nextBackground      bool
	lastScript          string
	lastStarted         time.Time
	lastFinished        time.Time
	externalScanPending bool
}

func pushCachedSystemScan(page *mygo.Page) {
	systemScanQueue.Lock()
	script := systemScanQueue.lastScript
	systemScanQueue.Unlock()
	if script != "" {
		go func() { _, _ = page.Eval(script) }()
	}
}

func queueSystemScan() bool {
	systemScanQueue.Lock()
	defer systemScanQueue.Unlock()
	if systemScanQueue.running {
		systemScanQueue.again = true
		systemScanQueue.nextBackground = false
		return false
	}
	systemScanQueue.running = true
	systemScanQueue.background = false
	systemScanQueue.lastStarted = time.Now()
	systemScanQueue.externalScanPending = false
	return true
}

// Hidden file events mark the result stale; automatic refresh waits for the main window.
func requestExternalChangeScan() {
	if queueAutomaticSystemScan(mainWindowVisible(), true, time.Now()) {
		runSystemScan()
	}
}

func requestActivationScan() {
	if queueAutomaticSystemScan(mainWindowVisible(), false, time.Now()) {
		runSystemScan()
	}
}

func queueAutomaticSystemScan(visible, changed bool, now time.Time) bool {
	systemScanQueue.Lock()
	defer systemScanQueue.Unlock()
	if changed {
		systemScanQueue.externalScanPending = true
	}
	if !visible || systemScanQueue.running || systemScanQueue.again {
		return false
	}
	cooldown := autoScanCleanCooldown
	if systemScanQueue.externalScanPending {
		cooldown = autoScanDirtyCooldown
	}
	last := systemScanQueue.lastStarted
	if systemScanQueue.lastFinished.After(last) {
		last = systemScanQueue.lastFinished
	}
	if !last.IsZero() && now.Sub(last) < cooldown {
		return false
	}
	systemScanQueue.running = true
	systemScanQueue.background = true
	systemScanQueue.lastStarted = now
	systemScanQueue.externalScanPending = false
	return true
}

func nextSystemScan() bool {
	systemScanQueue.Lock()
	defer systemScanQueue.Unlock()
	systemScanQueue.lastFinished = time.Now()
	if systemScanQueue.again {
		systemScanQueue.again = false
		systemScanQueue.background = systemScanQueue.nextBackground
		systemScanQueue.nextBackground = false
		systemScanQueue.lastStarted = systemScanQueue.lastFinished
		systemScanQueue.externalScanPending = false
		return true
	}
	systemScanQueue.running = false
	return false
}

func pushRealSystemScanNow() {
	if !queueSystemScan() {
		return
	}
	runSystemScan()
}

func runSystemScan() {
	go func() {
		for {
			systemScanQueue.Lock()
			bg := systemScanQueue.background
			systemScanQueue.Unlock()
			evaluate("window.onNativeRealScanStarted ? window.onNativeRealScanStarted(" + jsonOf(map[string]any{"background": bg}) + ") : undefined")
			payload := scanner.Shared.BuildFullScanPayloadWithAppsReady(func(apps []map[string]any, homePath string) {
				evaluate("window.onNativeAppsScanReady ? window.onNativeAppsScanReady(" + jsonOf(map[string]any{"appsList": apps, "homePath": homePath}) + ") : undefined")
			})
			script := "window.onNativeRealScanComplete ? window.onNativeRealScanComplete(" + jsonOf(payload) + ") : undefined"
			systemScanQueue.Lock()
			systemScanQueue.lastScript = script
			systemScanQueue.Unlock()
			evaluate(script)
			if !nextSystemScan() {
				return
			}
		}
	}()
}

// jsonOf serialises a payload for the script above. A payload that cannot be
// serialised becomes null, which the page's handlers already ignore.
func jsonOf(payload any) string {
	data, err := json.Marshal(payload)
	if err != nil {
		return "null"
	}
	return string(data)
}

// expandTilde replaces a leading ~ with the home directory.
func expandTilde(path string) string {
	if path == "~" {
		return homeDir()
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(homeDir(), path[2:])
	}
	return path
}

// exists reports whether path exists.
func exists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Stat(path)
	return err == nil
}

// homeDir returns the user's home directory.
func homeDir() string {
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return "/"
}

// classifyRestricted tells the page which unreadable paths Full Disk Access would
// fix. The probe runs in this process, so when it passes the grant is in effect
// and a remaining EPERM is SIP or a data vault, not a missing switch.
func classifyRestricted(list []analyze.RestrictionInfo) {
	if len(list) == 0 {
		return
	}
	granted := scanner.Shared.FullDiskReadCheck()["passed"] == true
	classifyRestrictedWithGrant(list, granted)
}

func classifyRestrictedWithGrant(list []analyze.RestrictionInfo, granted bool) {
	for i := range list {
		switch {
		case list[i].Reason == analyze.ReasonNotOwner:
			list[i].Kind = "access"
		case list[i].Reason == analyze.ReasonDenied && granted:
			list[i].Kind, list[i].Reason = "system", "macOS 系统保护的目录，授予完全磁盘访问权限后也无法读取；未计入本次扫描"
		case list[i].Reason == analyze.ReasonDenied:
			list[i].Kind = "permission"
		}
	}
}

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mymoles/mole-studio/internal/power"
	"github.com/mymoles/mole-studio/internal/telemetry"
)

type cachePurgeAuthStatus struct {
	Passwordless bool   `json:"passwordless"`
	RuleManaged  bool   `json:"ruleManaged"`
	Username     string `json:"username"`
	Error        string `json:"error,omitempty"`
	Action       string `json:"action,omitempty"`
	RequestID    string `json:"requestId,omitempty"`
	Pending      bool   `json:"pending,omitempty"`
	OK           bool   `json:"ok"`
	Cancelled    bool   `json:"cancelled,omitempty"`
}

var purgeUsernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9._-]*$`)

func orbitPurgeSudoersLine(username string) (string, error) {
	if !purgeUsernamePattern.MatchString(username) || strings.Contains(username, "..") || strings.EqualFold(username, "root") {
		return "", fmt.Errorf("当前用户名无法安全写入免密规则，未修改系统授权")
	}
	return fmt.Sprintf("%s ALL=(root) NOPASSWD: /usr/sbin/purge\n", username), nil
}

func runPurgeCommand(ctx context.Context, path string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, path, args...)
	command.Env = append(os.Environ(), "LC_ALL=C")
	command.WaitDelay = time.Second
	return command.CombinedOutput()
}

func purgeNeedsPassword(output []byte) bool {
	message := strings.ToLower(string(output))
	return strings.Contains(message, "password is required") || strings.Contains(message, "password required")
}

func probePasswordlessPurgeWith(username string, managed bool, run func(context.Context, string, ...string) ([]byte, error)) cachePurgeAuthStatus {
	status := cachePurgeAuthStatus{Username: username, RuleManaged: managed}
	if _, err := orbitPurgeSudoersLine(username); err != nil {
		status.Error = err.Error()
		return status
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := run(ctx, "/usr/bin/sudo", "-n", "-l", "/usr/sbin/purge")
	status.Passwordless = err == nil
	if err != nil && !purgeNeedsPassword(output) {
		status.Error = fmt.Sprintf("无法核验免密授权：%v", err)
	}
	return status
}

func probePasswordlessPurge() cachePurgeAuthStatus {
	current, err := user.Current()
	if err != nil {
		return cachePurgeAuthStatus{Error: "无法核验当前用户，未修改系统授权"}
	}
	_, err = os.Lstat("/etc/sudoers.d/orbit-purge")
	return probePasswordlessPurgeWith(current.Username, err == nil, runPurgeCommand)
}

func requestCachePurgeAuthStatus() {
	go func() { pushCachePurgeAuthStatus(probePasswordlessPurge()) }()
}

func passwordlessPurgeScript(username string, enable bool) (string, error) {
	line, err := orbitPurgeSudoersLine(username)
	if err != nil {
		return "", err
	}
	shell := "/bin/rm -f /etc/sudoers.d/orbit-purge"
	if enable {
		// The root-owned temporary file is validated before the fixed rule is atomically replaced.
		shell = `set -eu
	tmp=$(/usr/bin/mktemp /private/tmp/orbit-purge.XXXXXXXX)
	trap '/bin/rm -f "$tmp"' EXIT
	/usr/bin/printf '%s' '` + line + `' > "$tmp"
	/bin/chmod 0440 "$tmp"
	/usr/sbin/chown root:wheel "$tmp"
	/usr/sbin/visudo -cf "$tmp"
	if [ ! -d /etc/sudoers.d ]; then /usr/bin/install -d -m 0755 -o root -g wheel /etc/sudoers.d; fi
	/bin/mv -f "$tmp" /etc/sudoers.d/orbit-purge`
	}
	return "with timeout of 80 seconds\n do shell script " + strconv.Quote(shell) + " with administrator privileges\nend timeout", nil
}

var cachePurgeAuthPending atomic.Bool

func changePasswordlessPurge(action, requestID string, confirmed bool) {
	status := cachePurgeAuthStatus{Action: action, RequestID: requestID}
	if !confirmed || requestID == "" || len(requestID) > 128 || action != "enablePasswordlessPurge" && action != "disablePasswordlessPurge" {
		status.Error = "需要明确确认和有效的请求标识，未修改免密授权"
		pushCachePurgeAuthStatus(status)
		return
	}
	if !cachePurgeAuthPending.CompareAndSwap(false, true) {
		status.Error = "已有免密授权操作等待系统回执，未重复执行"
		pushCachePurgeAuthStatus(status)
		return
	}
	status.Pending = true
	pushCachePurgeAuthStatus(status)
	go func() {
		defer cachePurgeAuthPending.Store(false)
		current, err := user.Current()
		var script string
		if err == nil {
			script, err = passwordlessPurgeScript(current.Username, action == "enablePasswordlessPurge")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		var output []byte
		if err == nil {
			output, err = runPurgeCommand(ctx, "/usr/bin/osascript", "-e", script)
		}
		status = probePasswordlessPurge()
		status.Action, status.RequestID, status.OK = action, requestID, err == nil
		if err != nil {
			status.Cancelled = strings.Contains(string(output), "(-128)")
			if status.Cancelled {
				status.Error = ""
			} else {
				status.Error = fmt.Sprint(optimizeOutcome(requestID, output, err)["error"])
			}
		}
		pushCachePurgeAuthStatus(status)
	}()
}

type fileCachePurgeCooldownError struct{ seconds int }

func (err *fileCachePurgeCooldownError) Error() string {
	return fmt.Sprintf("刚刚已释放文件缓存，请等待 %d 秒后再试", err.seconds)
}

func checkFileCachePurgeStatus(requestID string, run func(context.Context, string, ...string) ([]byte, error)) map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	output, err := run(ctx, "/usr/bin/pgrep", "-x", "purge")
	var exit *exec.ExitError
	absent := errors.As(err, &exit) && exit.ExitCode() == 1
	fileCachePurgeState.Lock()
	defer fileCachePurgeState.Unlock()
	if absent && fileCachePurgeState.requestID == "" {
		fileCachePurgeState.unknown = false
	}
	result := map[string]any{
		"requestId": requestID, "ok": err == nil || absent, "running": err == nil,
		"pending": fileCachePurgeState.requestID != "", "unknown": fileCachePurgeState.unknown,
	}
	if err != nil && !absent {
		result["error"] = optimizeOutcome(requestID, output, err)["error"]
	}
	return result
}

func runFileCachePurge(ctx context.Context, auth cachePurgeAuthStatus, run func(context.Context, string, ...string) ([]byte, error), authorized func(context.Context) ([]byte, error, bool), downgrade func(cachePurgeAuthStatus)) ([]byte, error, bool, string) {
	if auth.Passwordless {
		commandCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		output, err := run(commandCtx, "/usr/bin/sudo", "-n", "/usr/sbin/purge")
		unknown := commandCtx.Err() != nil
		cancel()
		if err == nil || !purgeNeedsPassword(output) || unknown {
			return output, err, unknown, "sudoers"
		}
		auth.Passwordless = false
		auth.Error = "免密授权已失效，改用 macOS 管理员授权"
		downgrade(auth)
	}
	output, err, unknown := authorized(ctx)
	return output, err, unknown, "osascript"
}

func runAuthorizedFileCachePurge(ctx context.Context) ([]byte, error, bool) {
	if err := ctx.Err(); err != nil {
		return nil, err, false
	}
	fileCachePurgeState.Lock()
	session := fileCachePurgeState.session
	fileCachePurgeState.Unlock()
	if session == nil {
		var err error
		session, err = startFileCachePurgeSession(fileCachePurgeCommand())
		if err != nil {
			return nil, err, false
		}
		fileCachePurgeState.Lock()
		if ctx.Err() != nil || quitting.Load() {
			fileCachePurgeState.Unlock()
			session.close()
			return nil, context.Canceled, false
		}
		fileCachePurgeState.session = session
		fileCachePurgeState.Unlock()
	}
	output, err, unknown := session.run(ctx)
	if unknown || strings.Contains(string(output), "(-1712)") {
		session.close()
	}
	return output, err, unknown
}

func addFileCachePurgeMeasurements(result map[string]any, before, after telemetry.Host, beforePressure, afterPressure, method string) {
	if !before.MemReady || before.Memory == nil || !after.MemReady || after.Memory == nil {
		return
	}
	result["beforeCacheGb"], result["afterCacheGb"] = before.Memory.CacheGB, after.Memory.CacheGB
	result["freedCacheGb"] = max(0, before.Memory.CacheGB-after.Memory.CacheGB)
	result["beforeAvailableGb"], result["afterAvailableGb"] = before.MemAvailableGB, after.MemAvailableGB
	result["beforeUsedGb"], result["afterUsedGb"] = before.MemUsedGB, after.MemUsedGB
	result["beforePressure"], result["afterPressure"], result["method"] = beforePressure, afterPressure, method
}

func executeFileCachePurge(requestID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	fileCachePurgeState.Lock()
	fileCachePurgeState.cancel = cancel
	if quitting.Load() {
		cancel()
	}
	fileCachePurgeState.Unlock()
	before, beforePressure := telemetry.HostSample(), power.Take().MemPressure
	output, err, unknown, method := runFileCachePurge(ctx, probePasswordlessPurge(), runPurgeCommand, runAuthorizedFileCachePurge, pushCachePurgeAuthStatus)
	result := fileCachePurgeOutcome(requestID, output, err, unknown)
	if err == nil {
		time.Sleep(300 * time.Millisecond)
		addFileCachePurgeMeasurements(result, before, telemetry.HostSample(), beforePressure, power.Take().MemPressure, method)
	}
	fileCachePurgeState.Lock()
	fileCachePurgeState.requestID, fileCachePurgeState.cancel = "", nil
	fileCachePurgeState.unknown = result["unknown"] == true
	if err == nil {
		fileCachePurgeState.lastSuccessAt = time.Now()
	}
	if session := fileCachePurgeState.session; session != nil {
		session.closeMu.Lock()
		if session.closed {
			fileCachePurgeState.session = nil
		}
		session.closeMu.Unlock()
	}
	fileCachePurgeState.Unlock()
	if quitting.Load() {
		closeFileCachePurgeSession()
		return
	}
	pushCachePurgeResult(result)
	pushRealTelemetryNow()
}

func closeFileCachePurgeSession() {
	fileCachePurgeState.Lock()
	if cancel := fileCachePurgeState.cancel; cancel != nil {
		cancel()
	}
	session := fileCachePurgeState.session
	fileCachePurgeState.session = nil
	fileCachePurgeState.Unlock()
	if session != nil {
		session.close()
	}
}

package main

import (
	"context"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mymoles/mole-studio/internal/telemetry"
)

func resetFileCachePurgeForTest(t *testing.T) {
	t.Helper()
	fileCachePurgeState.Lock()
	id, unknown, session, success, cancel := fileCachePurgeState.requestID, fileCachePurgeState.unknown, fileCachePurgeState.session, fileCachePurgeState.lastSuccessAt, fileCachePurgeState.cancel
	fileCachePurgeState.requestID, fileCachePurgeState.unknown, fileCachePurgeState.session, fileCachePurgeState.lastSuccessAt, fileCachePurgeState.cancel = "", false, nil, time.Time{}, nil
	fileCachePurgeState.Unlock()
	t.Cleanup(func() {
		fileCachePurgeState.Lock()
		fileCachePurgeState.requestID, fileCachePurgeState.unknown, fileCachePurgeState.session, fileCachePurgeState.lastSuccessAt, fileCachePurgeState.cancel = id, unknown, session, success, cancel
		fileCachePurgeState.Unlock()
	})
}

func TestOrbitPurgeSudoersLine(t *testing.T) {
	for _, username := range []string{"orbit", "a-user", "user_123", "first.last", "_service", "123user"} {
		line, err := orbitPurgeSudoersLine(username)
		if err != nil || line != username+" ALL=(root) NOPASSWD: /usr/sbin/purge\n" {
			t.Fatalf("rule for %q = %q, %v", username, line, err)
		}
	}
	for _, username := range []string{"", "root", "ROOT", "..", "a..b", "a b", "a;b", "a\nb", "a\rb", "a'b", "a\"b", "$(id)", "a\\b", "a/b", "用户", "a:ALL", "a%wheel", "-option", ".hidden", "a\x00b"} {
		if line, err := orbitPurgeSudoersLine(username); err == nil || line != "" {
			t.Fatalf("unsafe username %q produced a rule %q", username, line)
		}
		if script, err := passwordlessPurgeScript(username, true); err == nil || script != "" {
			t.Fatalf("unsafe username %q reached the installation script", username)
		}
	}
}

func TestPasswordlessPurgeRulesValidateWithoutInstalling(t *testing.T) {
	if _, err := os.Stat("/usr/sbin/visudo"); err != nil {
		t.Skip("visudo is unavailable")
	}
	line, err := orbitPurgeSudoersLine("orbit_test")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "orbit-purge")
	if err := os.WriteFile(path, []byte(line), 0440); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "/usr/sbin/visudo", "-cf", path).CombinedOutput(); err != nil {
		t.Fatalf("temporary rule failed validation: %v: %s", err, output)
	}
}

func TestPasswordlessPurgeScriptUsesOnlyFixedRulesAndCompiles(t *testing.T) {
	for _, enable := range []bool{true, false} {
		script, err := passwordlessPurgeScript("orbit_test", enable)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(script, "with administrator privileges") || strings.Contains(script, "sudo -S") || strings.Contains(script, "ALL=(ALL)") {
			t.Fatal("authorization was broadened or a password pipe was introduced")
		}
		if enable {
			for _, command := range []string{"/usr/bin/mktemp /private/tmp/orbit-purge.XXXXXXXX", "orbit_test ALL=(root) NOPASSWD: /usr/sbin/purge", "/bin/chmod 0440", "/usr/sbin/chown root:wheel", "/usr/sbin/visudo -cf", "if [ ! -d /etc/sudoers.d ]; then /usr/bin/install -d -m 0755 -o root -g wheel /etc/sudoers.d; fi", "/bin/mv -f", "trap '/bin/rm -f"} {
				if !strings.Contains(script, command) {
					t.Fatalf("missing fixed installation step %q", command)
				}
			}
		} else if !strings.Contains(script, "/bin/rm -f /etc/sudoers.d/orbit-purge") || strings.Contains(script, "mktemp") {
			t.Fatal("revocation must remove only orbit's fixed rule")
		}
		if _, err := os.Stat("/usr/bin/osacompile"); err != nil {
			t.Skip("osacompile is unavailable")
		}
		path := filepath.Join(t.TempDir(), "authorization.applescript")
		if err := os.WriteFile(path, []byte(script), 0600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		output, err := exec.CommandContext(ctx, "/usr/bin/osacompile", "-o", path+".scpt", path).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("compile-only authorization check failed: %v: %s", err, output)
		}
	}
}

func TestPasswordlessProbeIsReadOnlyAndNonInteractive(t *testing.T) {
	for _, test := range []struct {
		name, output        string
		err                 error
		enabled, diagnostic bool
	}{
		{"allowed", "", nil, true, false},
		{"needs password", "sudo: a password is required", errors.New("exit status 1"), false, false},
		{"denied", "not allowed", errors.New("exit status 1"), false, true},
		{"timeout", "", context.DeadlineExceeded, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			status := probePasswordlessPurgeWith("orbit_test", true, func(ctx context.Context, path string, args ...string) ([]byte, error) {
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 2*time.Second || path != "/usr/bin/sudo" || !reflect.DeepEqual(args, []string{"-n", "-l", "/usr/sbin/purge"}) {
					t.Fatalf("unsafe authorization probe: %s %v", path, args)
				}
				return []byte(test.output), test.err
			})
			if status.Passwordless != test.enabled || (status.Error != "") != test.diagnostic || !status.RuleManaged || status.Username != "orbit_test" {
				t.Fatalf("probe = %+v", status)
			}
		})
	}
	status := probePasswordlessPurgeWith("root", false, func(context.Context, string, ...string) ([]byte, error) {
		t.Fatal("invalid username reached sudo")
		return nil, nil
	})
	if status.Passwordless || status.Error == "" {
		t.Fatal("invalid username was authorized")
	}
}

func TestPasswordlessPurgeChangesRequireConfirmationAndCannotOverlap(t *testing.T) {
	previous := cachePurgeAuthPending.Swap(false)
	t.Cleanup(func() { cachePurgeAuthPending.Store(previous) })
	for _, test := range []struct {
		action, id string
		confirmed  bool
	}{{"enablePasswordlessPurge", "auth", false}, {"disablePasswordlessPurge", "", true}, {"enablePasswordlessPurge", strings.Repeat("x", 129), true}, {"unexpected", "auth", true}} {
		changePasswordlessPurge(test.action, test.id, test.confirmed)
		if cachePurgeAuthPending.Load() {
			t.Fatal("an invalid request began a system authorization operation")
		}
	}
	cachePurgeAuthPending.Store(true)
	changePasswordlessPurge("enablePasswordlessPurge", "auth-overlap", true)
	if !cachePurgeAuthPending.Load() {
		t.Fatal("overlapping request changed the active operation")
	}
}

func TestFileCachePurgeCooldownAndForce(t *testing.T) {
	for _, test := range []struct {
		name                  string
		elapsed               time.Duration
		force, unknown, start bool
		seconds               int
	}{
		{"just completed", 0, false, false, false, 30},
		{"round remaining up", 29999 * time.Millisecond, false, false, false, 1},
		{"boundary", 30 * time.Second, false, false, true, 0},
		{"forced", time.Second, true, false, true, 0},
		{"force cannot bypass unknown", time.Second, true, true, false, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			resetFileCachePurgeForTest(t)
			now := time.Unix(1700000000, 0)
			fileCachePurgeState.lastSuccessAt, fileCachePurgeState.unknown = now.Add(-test.elapsed), test.unknown
			started, err := beginFileCachePurgeWithForce("cooldown", true, test.force, now)
			if started != test.start || (err != nil) == test.start {
				t.Fatalf("begin = %v, %v", started, err)
			}
			if test.seconds > 0 {
				var cooldown *fileCachePurgeCooldownError
				if !errors.As(err, &cooldown) || cooldown.seconds != test.seconds {
					t.Fatalf("cooldown = %v", err)
				}
			}
			if !started && fileCachePurgeState.requestID != "" {
				t.Fatal("a skipped request was queued")
			}
		})
	}
}

func TestFileCachePurgeUnknownStatusRecovery(t *testing.T) {
	absent := exec.Command("/bin/sh", "-c", "exit 1").Run()
	for _, test := range []struct {
		name                        string
		err                         error
		pending, clear, ok, running bool
	}{
		{"no process", absent, false, true, true, false},
		{"purge still running", nil, false, false, true, true},
		{"authorization request still pending", absent, true, false, true, false},
		{"read failure", errors.New("cannot query process"), false, false, false, false},
		{"timeout", context.DeadlineExceeded, false, false, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			resetFileCachePurgeForTest(t)
			fileCachePurgeState.unknown = true
			if test.pending {
				fileCachePurgeState.requestID = "active"
			}
			result := checkFileCachePurgeStatus("check", func(ctx context.Context, path string, args ...string) ([]byte, error) {
				if _, ok := ctx.Deadline(); !ok || path != "/usr/bin/pgrep" || !reflect.DeepEqual(args, []string{"-x", "purge"}) {
					t.Fatal("status check is not a bounded read-only process query")
				}
				return nil, test.err
			})
			if result["requestId"] != "check" || result["ok"] != test.ok || result["running"] != test.running || result["pending"] != test.pending || result["unknown"] != !test.clear {
				t.Fatalf("status = %v", result)
			}
		})
	}
}

func TestFileCachePurgeMeasurementsUseRealSamples(t *testing.T) {
	before := telemetry.Host{MemReady: true, Memory: &telemetry.Memory{CacheGB: 6.2}, MemUsedGB: 16, MemAvailableGB: 16}
	after := telemetry.Host{MemReady: true, Memory: &telemetry.Memory{CacheGB: 1.1}, MemUsedGB: 15.9, MemAvailableGB: 16.1}
	result := map[string]any{}
	addFileCachePurgeMeasurements(result, before, after, "warn", "normal", "sudoers")
	for field, want := range map[string]float64{"beforeCacheGb": 6.2, "afterCacheGb": 1.1, "freedCacheGb": 5.1, "beforeUsedGb": 16, "afterUsedGb": 15.9, "beforeAvailableGb": 16, "afterAvailableGb": 16.1} {
		if got, ok := result[field].(float64); !ok || math.Abs(got-want) > 1e-9 {
			t.Fatalf("%s = %v, want %v", field, result[field], want)
		}
	}
	if result["method"] != "sudoers" || result["beforePressure"] != "warn" || result["afterPressure"] != "normal" {
		t.Fatalf("measurement context = %v", result)
	}
	addFileCachePurgeMeasurements(result, after, before, "normal", "normal", "osascript")
	if result["freedCacheGb"] != float64(0) {
		t.Fatal("growing caches were reported as negative released memory")
	}
	for _, unavailable := range []telemetry.Host{{}, {MemReady: true}, {Memory: before.Memory}} {
		for _, samples := range [][2]telemetry.Host{{unavailable, after}, {before, unavailable}} {
			result = map[string]any{}
			addFileCachePurgeMeasurements(result, samples[0], samples[1], "normal", "normal", "sudoers")
			if len(result) != 0 {
				t.Fatalf("missing samples produced fabricated metrics: %v", result)
			}
		}
	}
}

func TestFileCachePurgeExecutionPriorityAndSafeFallback(t *testing.T) {
	for _, test := range []struct {
		name, output                            string
		passwordless                            bool
		err                                     error
		cancelled, fallback, downgrade, unknown bool
		method                                  string
	}{
		{"passwordless success", "", true, nil, false, false, false, false, "sudoers"},
		{"expired passwordless", "sudo: a password is required", true, errors.New("exit status 1"), false, true, true, false, "osascript"},
		{"other error does not repeat", "cannot flush cache", true, errors.New("exit status 1"), false, false, false, false, "sudoers"},
		{"timeout does not repeat", "a password is required", true, context.Canceled, true, false, false, true, "sudoers"},
		{"standard authorization", "", false, nil, false, true, false, false, "osascript"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if test.cancelled {
				cancel()
			}
			calls, fallbacks, downgrades := 0, 0, 0
			_, err, unknown, method := runFileCachePurge(ctx, cachePurgeAuthStatus{Passwordless: test.passwordless}, func(ctx context.Context, path string, args ...string) ([]byte, error) {
				calls++
				deadline, ok := ctx.Deadline()
				if !ok || time.Until(deadline) > 30*time.Second || path != "/usr/bin/sudo" || !reflect.DeepEqual(args, []string{"-n", "/usr/sbin/purge"}) {
					t.Fatalf("unsafe purge command: %s %v", path, args)
				}
				return []byte(test.output), test.err
			}, func(context.Context) ([]byte, error, bool) { fallbacks++; return nil, nil, false }, func(status cachePurgeAuthStatus) {
				downgrades++
				if status.Passwordless || status.Error == "" {
					t.Fatal("expired authorization was not downgraded")
				}
			})
			if calls != map[bool]int{true: 1, false: 0}[test.passwordless] || (fallbacks == 1) != test.fallback || (downgrades == 1) != test.downgrade || unknown != test.unknown || method != test.method || (err != nil) != (test.err != nil && !test.fallback) {
				t.Fatalf("run = %v, %v, %s; calls %d, fallback %d, downgrade %d", err, unknown, method, calls, fallbacks, downgrades)
			}
		})
	}
}

func TestCloseFileCachePurgeSessionClosesIdleAndCancelsActive(t *testing.T) {
	for _, active := range []bool{false, true} {
		t.Run(map[bool]string{false: "idle", true: "active"}[active], func(t *testing.T) {
			resetFileCachePurgeForTest(t)
			session, err := startFileCachePurgeSession(exec.Command("/bin/sh", "-c", "IFS= read -r request\nexec /bin/sleep 5"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { session.close() })
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			fileCachePurgeState.session = session
			if active {
				fileCachePurgeState.cancel = cancel
			}
			start := time.Now()
			closeFileCachePurgeSession()
			if fileCachePurgeState.session != nil || !session.closed || session.command.ProcessState == nil || time.Since(start) > 2*time.Second {
				t.Fatal("quit did not close the retained process")
			}
			if active && ctx.Err() == nil {
				t.Fatal("quit did not cancel the active request")
			}
		})
	}
}

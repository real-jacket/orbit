package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func resetSystemScanQueue(t *testing.T) {
	t.Helper()
	systemScanQueue.Lock()
	running, again := systemScanQueue.running, systemScanQueue.again
	background, nextBackground := systemScanQueue.background, systemScanQueue.nextBackground
	started, finished := systemScanQueue.lastStarted, systemScanQueue.lastFinished
	pending := systemScanQueue.externalScanPending
	systemScanQueue.running, systemScanQueue.again = false, false
	systemScanQueue.background, systemScanQueue.nextBackground = false, false
	systemScanQueue.lastStarted, systemScanQueue.lastFinished = time.Time{}, time.Time{}
	systemScanQueue.externalScanPending = false
	systemScanQueue.Unlock()
	t.Cleanup(func() {
		systemScanQueue.Lock()
		systemScanQueue.running, systemScanQueue.again = running, again
		systemScanQueue.background, systemScanQueue.nextBackground = background, nextBackground
		systemScanQueue.lastStarted, systemScanQueue.lastFinished = started, finished
		systemScanQueue.externalScanPending = pending
		systemScanQueue.Unlock()
	})
}

func TestExternalChangesMarkHiddenScanDirtyUntilActivation(t *testing.T) {
	resetSystemScanQueue(t)
	now := time.Now()
	for range 30 {
		if queueAutomaticSystemScan(false, true, now) {
			t.Fatal("hidden file events started a full scan")
		}
	}
	if !systemScanQueue.externalScanPending || systemScanQueue.running || !systemScanQueue.lastStarted.IsZero() {
		t.Fatal("hidden events must only mark the last result dirty")
	}
	if !queueAutomaticSystemScan(true, false, now) || systemScanQueue.externalScanPending {
		t.Fatal("activation did not consume the pending refresh")
	}
	if queueAutomaticSystemScan(true, true, now) || !systemScanQueue.externalScanPending || systemScanQueue.again {
		t.Fatal("an event during a scan must retain a dirty flag without adding another scan")
	}
	if nextSystemScan() || !systemScanQueue.externalScanPending {
		t.Fatal("the completed scan must preserve changes that arrived while it ran")
	}
	finished := systemScanQueue.lastFinished
	if queueAutomaticSystemScan(true, false, finished.Add(3*time.Minute-time.Nanosecond)) {
		t.Fatal("activation ignored the dirty-result cooldown")
	}
	if !queueAutomaticSystemScan(true, false, finished.Add(3*time.Minute)) || systemScanQueue.externalScanPending {
		t.Fatal("activation did not consume the dirty result after the cooldown")
	}
}

func TestAutomaticSystemScanCooldownAndVisibility(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		age                                    time.Duration
		pending, visible, running, again, want bool
	}{
		{"clean early", 15*time.Minute - time.Nanosecond, false, true, false, false, false},
		{"clean due", 15 * time.Minute, false, true, false, false, true},
		{"dirty early", 3*time.Minute - time.Nanosecond, true, true, false, false, false},
		{"dirty due", 3 * time.Minute, true, true, false, false, true},
		{"hidden", time.Hour, true, false, false, false, false},
		{"already running", time.Hour, true, true, true, false, false},
		{"explicit followup", time.Hour, true, true, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetSystemScanQueue(t)
			now := time.Now()
			systemScanQueue.lastStarted = now.Add(-2 * time.Hour)
			systemScanQueue.lastFinished = now.Add(-tc.age)
			systemScanQueue.externalScanPending = tc.pending
			systemScanQueue.running, systemScanQueue.again = tc.running, tc.again
			if got := queueAutomaticSystemScan(tc.visible, false, now); got != tc.want {
				t.Fatalf("automatic refresh = %v, want %v", got, tc.want)
			}
			if tc.want && (systemScanQueue.lastStarted != now || systemScanQueue.externalScanPending || !systemScanQueue.background) {
				t.Fatal("accepted refresh did not update the start time, consume dirtiness and mark itself background")
			}
			if !tc.want && systemScanQueue.externalScanPending != tc.pending {
				t.Fatal("a rejected refresh discarded dirtiness")
			}
		})
	}
}

func TestExplicitSystemScanBypassesCooldownAndCoalesces(t *testing.T) {
	resetSystemScanQueue(t)
	systemScanQueue.lastFinished = time.Now()
	systemScanQueue.externalScanPending = true
	if !queueSystemScan() || systemScanQueue.externalScanPending || systemScanQueue.background {
		t.Fatal("manual refresh must start immediately and consume the dirty flag")
	}
	for range 30 {
		if queueSystemScan() || systemScanQueue.nextBackground {
			t.Fatal("explicit requests overlapped")
		}
	}
	if !nextSystemScan() || systemScanQueue.lastStarted != systemScanQueue.lastFinished || nextSystemScan() {
		t.Fatal("explicit requests must coalesce into one fresh follow-up")
	}
}

func TestFirstAutomaticSystemScanRequiresMainWindowAndRunsInBackground(t *testing.T) {
	resetSystemScanQueue(t)
	now := time.Now()
	if queueAutomaticSystemScan(false, false, now) {
		t.Fatal("a menu-bar-only surface started the initial automatic scan")
	}
	if !queueAutomaticSystemScan(true, false, now) || !systemScanQueue.background {
		t.Fatal("the first visible automatic scan must start in background")
	}
}

func TestExplicitFollowupToBackgroundScanKeepsExplicitPriority(t *testing.T) {
	resetSystemScanQueue(t)
	if !queueAutomaticSystemScan(true, false, time.Now()) {
		t.Fatal("background scan did not start")
	}
	systemScanQueue.nextBackground = true
	for range 30 {
		if queueSystemScan() || !systemScanQueue.background || !systemScanQueue.again || systemScanQueue.nextBackground {
			t.Fatal("explicit requests must coalesce without changing the in-flight background scan")
		}
	}
	if !nextSystemScan() || systemScanQueue.background || systemScanQueue.nextBackground {
		t.Fatal("the follow-up to a background scan must be explicit")
	}
	if queueAutomaticSystemScan(true, true, time.Now().Add(time.Hour)) || systemScanQueue.background || systemScanQueue.again {
		t.Fatal("an automatic request must not downgrade or duplicate the explicit follow-up")
	}
	if nextSystemScan() || systemScanQueue.running {
		t.Fatal("the explicit follow-up must return the queue to idle")
	}
	if !queueSystemScan() || systemScanQueue.background {
		t.Fatal("a later explicit scan must not inherit the previous background mode")
	}
}

func TestExternalWatchIgnoresConversationAppends(t *testing.T) {
	if externalChangeNeedsRescan(nil) || externalChangeNeedsRescan([]mygo.FileEvent{{Op: mygo.FileWrite, Path: "active.jsonl"}}) {
		t.Fatal("appending an active conversation requested another scan")
	}
	for _, event := range []mygo.FileEvent{{Op: mygo.FileCreate}, {Op: mygo.FileRemove}, {Op: mygo.FileRename}} {
		if !externalChangeNeedsRescan([]mygo.FileEvent{{Op: mygo.FileWrite}, event}) {
			t.Fatalf("structural event was ignored: %+v", event)
		}
	}
}

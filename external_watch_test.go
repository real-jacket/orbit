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
	started, finished := systemScanQueue.lastStarted, systemScanQueue.lastFinished
	pending := systemScanQueue.externalScanPending
	systemScanQueue.running, systemScanQueue.again = false, false
	systemScanQueue.lastStarted, systemScanQueue.lastFinished = time.Time{}, time.Time{}
	systemScanQueue.externalScanPending = false
	systemScanQueue.Unlock()
	t.Cleanup(func() {
		systemScanQueue.Lock()
		systemScanQueue.running, systemScanQueue.again = running, again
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
	if queueAutomaticSystemScan(true, false, finished.Add(14*time.Second)) {
		t.Fatal("activation ignored the dirty-result cooldown")
	}
	if !queueAutomaticSystemScan(true, false, finished.Add(15*time.Second)) || systemScanQueue.externalScanPending {
		t.Fatal("activation did not consume the dirty result after the cooldown")
	}
}

func TestAutomaticSystemScanCooldownAndVisibility(t *testing.T) {
	for _, tc := range []struct {
		name                                   string
		age                                    time.Duration
		pending, visible, running, again, want bool
	}{
		{"clean early", 59 * time.Second, false, true, false, false, false},
		{"clean due", 60 * time.Second, false, true, false, false, true},
		{"dirty early", 15*time.Second - time.Nanosecond, true, true, false, false, false},
		{"dirty due", 15 * time.Second, true, true, false, false, true},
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
			if tc.want && (systemScanQueue.lastStarted != now || systemScanQueue.externalScanPending) {
				t.Fatal("accepted refresh did not update the start time and consume dirtiness")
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
	if !queueSystemScan() || systemScanQueue.externalScanPending {
		t.Fatal("manual refresh must start immediately and consume the dirty flag")
	}
	for range 30 {
		if queueSystemScan() {
			t.Fatal("explicit requests overlapped")
		}
	}
	if !nextSystemScan() || systemScanQueue.lastStarted != systemScanQueue.lastFinished || nextSystemScan() {
		t.Fatal("explicit requests must coalesce into one fresh follow-up")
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

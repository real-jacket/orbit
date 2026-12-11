package main

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/mymoles/mole-studio/internal/scanner"
)

// aiConversationRoots are the trees whose contents Orbit reports as AI
// conversations. Writes to a session being recorded are ignored; a delete,
// a new session, or an archive move makes the last scan stale.
func aiConversationRoots() []string {
	home := scanner.Shared.Home()
	return []string{
		filepath.Join(home, ".codex", "sessions"),
		filepath.Join(home, ".codex", "archived_sessions"),
		filepath.Join(home, ".codex", "attachments"),
		filepath.Join(home, ".claude", "projects"),
		filepath.Join(home, ".claude", "file-history"),
	}
}

// startExternalChangeWatch refreshes the scan when conversation files change
// outside Orbit, without rescanning on every appended message.
func startExternalChangeWatch() {
	go func() {
		for _, root := range aiConversationRoots() {
			if info, err := os.Stat(root); err != nil || !info.IsDir() {
				continue
			}
			go watchConversationRoot(root)
		}
	}()
}

func watchConversationRoot(root string) {
	ctx := context.Background()
	watcher, err := mygo.WatchFiles(ctx, root, mygo.FileWatchOptions{
		Recursive: true,
		Debounce:  2 * time.Second,
		MaxDelay:  5 * time.Second,
	})
	if err != nil {
		return
	}
	defer watcher.Close()
	for {
		events, err := watcher.Next(ctx)
		if err != nil {
			return
		}
		if externalChangeNeedsRescan(events) {
			requestExternalChangeScan()
		}
	}
}

func externalChangeNeedsRescan(events []mygo.FileEvent) bool {
	for _, event := range events {
		switch event.Op {
		case mygo.FileCreate, mygo.FileRemove, mygo.FileRename:
			return true
		}
	}
	return false
}

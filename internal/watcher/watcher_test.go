package watcher_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mithunveluru/hotreload/internal/watcher"
)

const eventTimeout = 1 * time.Second

func TestWatcherDetectsFileCreation(t *testing.T) {
	dir := t.TempDir()
	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	f, err := os.Create(filepath.Join(dir, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	select {
	case <-w.Events:
	case <-time.After(eventTimeout):
		t.Fatal("expected file event, got none")
	}
}

func TestWatcherDetectsFileModification(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte("v1"), 0o644); err != nil {
		t.Fatal(err)
	}

	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	if err := os.WriteFile(path, []byte("v2"), 0o644); err != nil {
		t.Fatal(err)
	}

	select {
	case <-w.Events:
	case <-time.After(eventTimeout):
		t.Fatal("expected modification event")
	}
}

func TestWatcherIgnoresTempFiles(t *testing.T) {
	dir := t.TempDir()
	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	f, _ := os.Create(filepath.Join(dir, "main.go.swp"))
	f.Close()

	select {
	case <-w.Events:
		t.Fatal("temp file should not trigger event")
	case <-time.After(400 * time.Millisecond):
		
	}
}

func TestWatcherIgnoresGitDir(t *testing.T) {
	dir := t.TempDir()
	gitDir := filepath.Join(dir, ".git")
	if err := os.Mkdir(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}

	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	f, _ := os.Create(filepath.Join(gitDir, "COMMIT_EDITMSG"))
	f.Close()

	select {
	case <-w.Events:
		t.Fatal(".git file should not trigger event")
	case <-time.After(400 * time.Millisecond):
	}
}

func TestWatcherDetectsNewSubdirectory(t *testing.T) {
	dir := t.TempDir()
	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	subDir := filepath.Join(dir, "pkg")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	select {
	case <-w.Events:
	case <-time.After(eventTimeout):
		t.Fatal("expected event for new directory")
	}

	time.Sleep(150 * time.Millisecond)

	f, _ := os.Create(filepath.Join(subDir, "util.go"))
	f.Close()

	select {
	case <-w.Events:
	case <-time.After(eventTimeout):
		t.Fatal("expected event for file inside new directory")
	}
}

func TestWatcherDebounceCoalescesRapidEvents(t *testing.T) {
	dir := t.TempDir()
	w := watcher.NewWatcher(dir)
	if err := w.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer w.Stop()

	time.Sleep(50 * time.Millisecond)

	path := filepath.Join(dir, "main.go")
	for i := 0; i < 10; i++ {
		_ = os.WriteFile(path, []byte("version"), 0o644)
		time.Sleep(10 * time.Millisecond)
	}

	count := 0
	timeout := time.After(600 * time.Millisecond)
drain:
	for {
		select {
		case <-w.Events:
			count++
		case <-timeout:
			break drain
		}
	}

	if count > 2 {
		t.Errorf("expected 1-2 debounced events, got %d", count)
	}
}

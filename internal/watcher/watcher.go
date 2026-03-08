package watcher

import (
    "os"
    "path/filepath"
    "strings"
    "sync"
    "time"

    "github.com/fsnotify/fsnotify"
    "github.com/mithunveluru/hotreload/internal/logger"
)

const debounceDelay = 200 * time.Millisecond

var ignoredDirs = map[string]bool{
    ".git": true, "node_modules": true, "vendor": true,
    ".idea": true, ".vscode": true, "bin": true,
    "dist": true, "build": true, ".cache": true, "__pycache__": true,
}

var ignoredExts = map[string]bool{
    ".swp": true, ".swo": true, ".tmp": true, ".temp": true,
}

type Watcher struct {
    Root   string
    Events chan struct{} 

    fsw    *fsnotify.Watcher
    stopCh chan struct{}
    once   sync.Once
}

func NewWatcher(root string) *Watcher {
    return &Watcher{
        Root:   root,
        Events: make(chan struct{}, 1),
        stopCh: make(chan struct{}),
    }
}

func (w *Watcher) Start() error {
    fsw, err := fsnotify.NewWatcher()
    if err != nil {
        return err
    }
    w.fsw = fsw

    if err := w.walkAndWatch(w.Root); err != nil {
        _ = fsw.Close()
        return err
    }

    go w.loop()
    logger.Info("watcher started", "root", w.Root)
    return nil
}

func (w *Watcher) Stop() {
    w.once.Do(func() {
        close(w.stopCh)
        _ = w.fsw.Close()
    })
}

func (w *Watcher) loop() {
    var (
        mu    sync.Mutex
        timer *time.Timer
    )

    
    fire := func() {
        mu.Lock()
        defer mu.Unlock()
        if timer != nil {
            timer.Stop()
        }
        timer = time.AfterFunc(debounceDelay, func() {
            select {
            case w.Events <- struct{}{}:
            default: 
            }
        })
    }

    for {
        select {
        case <-w.stopCh:
            mu.Lock()
            if timer != nil {
                timer.Stop()
            }
            mu.Unlock()
            return

        case event, ok := <-w.fsw.Events:
            if !ok {
                return
            }
            if w.shouldIgnore(event.Name) {
                continue
            }
            logger.Debug("fs event", "op", event.Op.String(), "path", event.Name)

            
            if event.Has(fsnotify.Create) {
                if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
                    if !ignoredDirs[filepath.Base(event.Name)] {
                        if err := w.walkAndWatch(event.Name); err == nil {
                            logger.Info("watching new directory", "path", event.Name)
                        }
                    }
                }
            }

            
            if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
                _ = w.fsw.Remove(event.Name)
            }

            fire()

        case err, ok := <-w.fsw.Errors:
            if !ok {
                return
            }
            
            logger.Error("watcher error (if frequent, increase fs.inotify.max_user_watches)", "err", err)
        }
    }
}

func (w *Watcher) walkAndWatch(root string) error {
    return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
        if err != nil {
            logger.Warn("walk error, skipping path", "path", path, "err", err)
            return nil
        }
        if d.IsDir() {
            if ignoredDirs[filepath.Base(path)] {
                return filepath.SkipDir
            }
            if addErr := w.fsw.Add(path); addErr != nil {
                logger.Warn("cannot watch dir", "path", path, "err", addErr)
            } else {
                logger.Debug("watching", "path", path)
            }
        }
        return nil
    })
}

func (w *Watcher) shouldIgnore(path string) bool {
    if ignoredExts[filepath.Ext(path)] || strings.HasSuffix(path, "~") {
        return true
    }
    rel, err := filepath.Rel(w.Root, path)
    if err != nil {
        return false
    }
    for _, part := range strings.Split(rel, string(filepath.Separator)) {
        if ignoredDirs[part] {
            return true
        }
    }
    return false
}

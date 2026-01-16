package collections

import (
	"context"
	"os"
	"path/filepath"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/afero"
)

// CollectionWatcher manages a file system watcher for a collection
type CollectionWatcher struct {
	CollectionID string
	Path         string
	Watcher      *fsnotify.Watcher
	Cancel       context.CancelFunc
}

// WatcherManager manages multiple collection watchers in a thread-safe manner
type WatcherManager struct {
	watchers map[string]*CollectionWatcher
	mu       sync.RWMutex
	fs       afero.Fs
}

// NewWatcherManager creates a new watcher manager
func NewWatcherManager(fs afero.Fs) *WatcherManager {
	return &WatcherManager{
		watchers: make(map[string]*CollectionWatcher),
		fs:       fs,
	}
}

// Add creates and adds a watcher for a collection
// Returns the watcher and a boolean indicating if it's a new watcher (true) or existing (false)
func (wm *WatcherManager) Add(collectionID, path string) (*CollectionWatcher, bool, error) {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	// Check if watcher already exists
	if existing, ok := wm.watchers[collectionID]; ok {
		return existing, false, nil
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, false, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	cw := &CollectionWatcher{
		CollectionID: collectionID,
		Path:         path,
		Watcher:      watcher,
		Cancel:       cancel,
	}

	// Recursively add directories to watcher (excluding .della)
	if err := wm.watchDirectory(watcher, path, ctx); err != nil {
		watcher.Close()
		cancel()
		return nil, false, err
	}

	wm.watchers[collectionID] = cw
	return cw, true, nil
}

// Remove removes and closes a watcher for a collection
func (wm *WatcherManager) Remove(collectionID string) error {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	cw, ok := wm.watchers[collectionID]
	if !ok {
		return nil // Already removed
	}

	cw.Cancel()
	if err := cw.Watcher.Close(); err != nil {
		return err
	}

	delete(wm.watchers, collectionID)
	return nil
}

// Get retrieves a watcher for a collection
func (wm *WatcherManager) Get(collectionID string) (*CollectionWatcher, bool) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()

	cw, ok := wm.watchers[collectionID]
	return cw, ok
}

// watchDirectory recursively adds directories to the watcher, excluding .della
func (wm *WatcherManager) watchDirectory(watcher *fsnotify.Watcher, rootPath string, ctx context.Context) error {
	return afero.Walk(wm.fs, rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Skip .della directory
		relPath, err := filepath.Rel(rootPath, path)
		if err != nil {
			return err
		}

		if relPath == ".della" || (len(relPath) > 7 && relPath[:7] == ".della/") {
			return nil
		}

		// Add directory to watcher
		if info.IsDir() {
			if err := watcher.Add(path); err != nil {
				return err
			}
		}

		return nil
	})
}

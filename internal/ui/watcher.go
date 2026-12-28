package ui

import (
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/MPCodeWriter21/Tigo/internal/gocui"

	"github.com/MPCodeWriter21/Tigo/pkg/db"
)

// taskFilesSnapshot fingerprints every managed TASK.md file so polling detects
// edits, creations, deletions, and renames without relying on coarse mtime
// resolution.
func taskFilesSnapshot(root string) string {
	ids, err := db.DiscoverTasks(root)
	if err != nil {
		return ""
	}
	sort.Strings(ids)
	h := fnv.New64a()
	for _, id := range ids {
		data, err := os.ReadFile(filepath.Join(root, id, "TASK.md"))
		if err != nil {
			_, _ = fmt.Fprintf(h, "%s:err:%v;", id, err)
			continue
		}
		_, _ = fmt.Fprintf(h, "%s:%d:", id, len(data))
		_, _ = h.Write(data)
	}
	return strconv.FormatUint(h.Sum64(), 16)
}

func watcherInterval(ms int) time.Duration {
	if ms <= 0 {
		ms = 1000
	}
	return time.Duration(ms) * time.Millisecond
}

// taskWatcher polls task files and calls onChange when their snapshot changes.
// Its enabled state and interval can be changed while running.
type taskWatcher struct {
	root     string
	onChange func()

	mu       sync.Mutex
	enabled  bool
	interval time.Duration

	wake chan struct{}

	startMu sync.Mutex
	started bool
	stopped bool
	stopCh  chan struct{}
	doneCh  chan struct{}
	last    string
}

func newTaskWatcher(root string, enabled bool, interval time.Duration, onChange func()) *taskWatcher {
	if interval <= 0 {
		interval = time.Second
	}
	return &taskWatcher{
		root:     root,
		onChange: onChange,
		enabled:  enabled,
		interval: interval,
		wake:     make(chan struct{}, 1),
	}
}

func (w *taskWatcher) Start() {
	w.startMu.Lock()
	defer w.startMu.Unlock()
	if w.started || w.stopped {
		return
	}
	w.started = true
	w.stopCh = make(chan struct{})
	w.doneCh = make(chan struct{})
	w.last = taskFilesSnapshot(w.root)
	go w.loop(w.stopCh, w.doneCh)
}

func (w *taskWatcher) Stop() {
	w.startMu.Lock()
	if !w.started || w.stopped {
		w.startMu.Unlock()
		return
	}
	w.stopped = true
	stopCh := w.stopCh
	doneCh := w.doneCh
	close(stopCh)
	w.startMu.Unlock()
	<-doneCh
}

func (w *taskWatcher) UpdateConfig(enabled bool, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	w.mu.Lock()
	w.enabled = enabled
	w.interval = interval
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *taskWatcher) loop(stopCh <-chan struct{}, doneCh chan<- struct{}) {
	defer close(doneCh)
	for {
		w.mu.Lock()
		enabled := w.enabled
		interval := w.interval
		w.mu.Unlock()
		if !enabled {
			select {
			case <-w.wake:
				continue
			case <-stopCh:
				return
			}
		}
		timer := time.NewTimer(interval)
		select {
		case <-timer.C:
		case <-w.wake:
			timer.Stop()
			continue
		case <-stopCh:
			timer.Stop()
			return
		}
		w.mu.Lock()
		enabled = w.enabled
		w.mu.Unlock()
		if !enabled {
			continue
		}
		snapshot := taskFilesSnapshot(w.root)
		if snapshot == w.last {
			continue
		}
		w.last = snapshot
		if w.onChange != nil {
			w.onChange()
		}
	}
}

var activeTaskWatcher *taskWatcher

func startActiveTaskWatcher(g *gocui.Gui, root string) {
	stopActiveTaskWatcher()
	enabled := cfg != nil && cfg.UI.Watch
	interval := 1000
	if cfg != nil {
		interval = cfg.UI.WatchInterval
	}
	w := newTaskWatcher(root, enabled, watcherInterval(interval), func() {
		if g == nil {
			return
		}
		g.Update(func(g *gocui.Gui) error {
			if cfg == nil || !cfg.UI.Watch {
				return nil
			}
			return reloadTasks(g, nil)
		})
	})
	activeTaskWatcher = w
	w.Start()
}

func stopActiveTaskWatcher() {
	if activeTaskWatcher == nil {
		return
	}
	activeTaskWatcher.Stop()
	activeTaskWatcher = nil
}

func updateActiveTaskWatcher() {
	if activeTaskWatcher == nil || cfg == nil {
		return
	}
	activeTaskWatcher.UpdateConfig(cfg.UI.Watch, watcherInterval(cfg.UI.WatchInterval))
}

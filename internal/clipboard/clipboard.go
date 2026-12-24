// Package clipboard optionally restores terminal-shaped text after it is copied.
// It never records clipboard text and observes only the lifetime of its watcher.
package clipboard

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	pollInterval = 100 * time.Millisecond
	maxTextBytes = 1 << 20
)

// Start watches new plain-text clipboard values. It ignores the clipboard value
// that existed at startup. restore receives a new value and returns a replacement
// only when it should be copied back. Calling stop waits for the watcher to exit.
//
// fallback, if set, is offered a value restore refused, and reports a
// replacement, whether its own session drew the text, and whether to write it.
// It runs a little later, and later still for text it did not draw: every tab
// has a watcher, and the one that can restore exactly must get there first.
func Start(restore func(string) (string, bool), fallback Fallback) (stop func(), err error) {
	if restore == nil {
		return nil, errors.New("clipboard: restore function is required")
	}

	source, err := newNativeSource()
	if err != nil {
		return nil, err
	}
	w := &watcher{source: source, restore: restore, fallback: fallback}
	if err := w.initialize(); err != nil {
		source.close()
		return nil, err
	}
	return run(w, pollInterval), nil
}

// Fallback restores text that could not be restored exactly.
type Fallback func(text string) (replacement string, matched, changed bool)

const (
	matchedDelay = 1 // polls
	foreignDelay = 3
)

type clipboardSample struct {
	changeCount int64
	text        string
	hasText     bool
}

// clipboardSource's replacement operation rechecks the pasteboard change count
// and foreground terminal before writing. NSPasteboard exposes no atomic CAS,
// so this narrows, but cannot eliminate, a concurrent-copy race.
type clipboardSource interface {
	snapshot() (clipboardSample, error)
	foreground() (bool, error)
	textIfCurrent(changeCount int64) (clipboardSample, bool, error)
	replaceIfCurrent(changeCount int64, text string) (newChangeCount int64, replaced bool, err error)
	close()
}

type watcher struct {
	source          clipboardSource
	restore         func(string) (string, bool)
	lastChangeCount int64
	ownChangeCount  int64

	fallback     Fallback
	pending      string // replacement waiting for a more exact watcher
	pendingPolls int
}

func (w *watcher) initialize() error {
	sample, err := w.source.snapshot()
	if err != nil {
		return err
	}
	w.lastChangeCount = sample.changeCount
	return nil
}

func (w *watcher) poll() error {
	sample, err := w.source.snapshot()
	if err != nil {
		return err
	}
	if sample.changeCount == w.lastChangeCount {
		if w.pendingPolls == 0 {
			return nil
		}
		if w.pendingPolls--; w.pendingPolls > 0 {
			return nil
		}
		foreground, err := w.source.foreground()
		if err != nil || !foreground {
			return err
		}
		return w.replace(sample.changeCount, w.pending)
	}
	w.pending, w.pendingPolls = "", 0
	w.lastChangeCount = sample.changeCount
	if sample.changeCount == w.ownChangeCount {
		w.ownChangeCount = 0
		return nil
	}
	foreground, err := w.source.foreground()
	if err != nil || !foreground {
		return err
	}
	sample, current, err := w.source.textIfCurrent(sample.changeCount)
	if err != nil || !current || !sample.hasText || len(sample.text) > maxTextBytes {
		return err
	}

	replacement, changed := w.restore(sample.text)
	if changed {
		return w.replace(sample.changeCount, replacement)
	}
	if w.fallback != nil {
		if replacement, matched, changed := w.fallback(sample.text); changed {
			w.pending, w.pendingPolls = replacement, foreignDelay
			if matched {
				w.pendingPolls = matchedDelay
			}
		}
	}
	return nil
}

func (w *watcher) replace(changeCount int64, text string) error {
	if len(text) > maxTextBytes {
		return nil
	}
	newChangeCount, replaced, err := w.source.replaceIfCurrent(changeCount, text)
	if err != nil || !replaced {
		return err
	}
	w.lastChangeCount = newChangeCount
	w.ownChangeCount = newChangeCount
	return nil
}

func startSource(source clipboardSource, restore func(string) (string, bool), interval time.Duration) func() {
	return run(&watcher{source: source, restore: restore}, interval)
}

func run(w *watcher, interval time.Duration) func() {
	source := w.source
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer source.close()
		if err := w.initialize(); err != nil {
			return
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// Clipboard failures are deliberately fail-closed. The next poll
				// may succeed after a transient pasteboard or focus transition.
				_ = w.poll()
			}
		}
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

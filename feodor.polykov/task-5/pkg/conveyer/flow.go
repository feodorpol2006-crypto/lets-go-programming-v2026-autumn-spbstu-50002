package conveyer

import (
	"context"
	"sync"
)

type taskFn func(context.Context) error

type Flow struct {
	capSize int
	chans   map[string]chan string
	tasks   []taskFn

	sendMu  sync.RWMutex
	runMu   sync.Mutex
	running bool
	stopCh  chan struct{}
}

var _ conveyer = (*Flow)(nil)

func New(size int) *Flow {
	if size < 0 {
		size = 0
	}
	return &Flow{
		capSize: size,
		chans:   make(map[string]chan string),
		stopCh:  make(chan struct{}),
	}
}

func (f *Flow) ensureChan(name string) chan string {
	f.sendMu.Lock()
	defer f.sendMu.Unlock()

	if ch, exists := f.chans[name]; exists {
		return ch
	}
	ch := make(chan string, f.capSize)
	f.chans[name] = ch
	return ch
}

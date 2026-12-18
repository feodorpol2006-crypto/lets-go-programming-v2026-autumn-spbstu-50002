package conveyer

import (
	"context"
	"sync"
)

func (f *Flow) Run(ctx context.Context) error {
	f.runMu.Lock()
	if f.running {
		f.runMu.Unlock()
		return errAlreadyRuns
	}
	f.running = true

	tasks := make([]taskFn, len(f.tasks))
	copy(tasks, f.tasks)
	f.runMu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 1)
	var wg sync.WaitGroup

	for _, task := range tasks {
		wg.Add(1)
		go func(fn taskFn) {
			defer wg.Done()
			if err := fn(runCtx); err != nil {
				select {
				case errCh <- err:
				default:
				}
			}
		}(task)
	}

	var resultErr error
	select {
	case <-ctx.Done():
	case resultErr = <-errCh:
	}

	cancel()
	close(f.stopCh)
	wg.Wait()

	f.sendMu.Lock()
	for _, ch := range f.chans {
		close(ch)
	}
	f.sendMu.Unlock()

	return resultErr
}

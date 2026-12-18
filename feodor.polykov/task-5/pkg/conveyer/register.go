package conveyer

import "context"

func (f *Flow) RegisterDecorator(
	fn func(context.Context, chan string, chan string) error,
	input string,
	output string,
) {
	inCh := f.ensureChan(input)
	outCh := f.ensureChan(output)

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outCh)
	})
	f.runMu.Unlock()
}

func (f *Flow) RegisterMultiplexer(
	fn func(context.Context, []chan string, chan string) error,
	inputs []string,
	output string,
) {
	inChs := make([]chan string, 0, len(inputs))
	for _, name := range inputs {
		inChs = append(inChs, f.ensureChan(name))
	}
	outCh := f.ensureChan(output)

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return fn(ctx, inChs, outCh)
	})
	f.runMu.Unlock()
}

func (f *Flow) RegisterSeparator(
	fn func(context.Context, chan string, []chan string) error,
	input string,
	outputs []string,
) {
	inCh := f.ensureChan(input)
	outChs := make([]chan string, 0, len(outputs))
	for _, name := range outputs {
		outChs = append(outChs, f.ensureChan(name))
	}

	f.runMu.Lock()
	f.tasks = append(f.tasks, func(ctx context.Context) error {
		return fn(ctx, inCh, outChs)
	})
	f.runMu.Unlock()
}

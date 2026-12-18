package handlers

import (
	"context"
	"errors"
)

var errNoOutputs = errors.New("no output channels")

func SeparatorFunc(
	ctx context.Context,
	input chan string,
	outputs []chan string,
) error {
	if len(outputs) == 0 {
		return errNoOutputs
	}

	idx := 0
	for {
		select {
		case <-ctx.Done():
			return nil
		case val, ok := <-input:
			if !ok {
				return nil
			}

			target := outputs[idx%len(outputs)]
			select {
			case <-ctx.Done():
				return nil
			case target <- val:
				idx++
			}
		}
	}
}

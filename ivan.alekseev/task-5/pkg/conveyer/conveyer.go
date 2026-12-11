package conveyer

import (
	"context"
	"errors"
	"sync"
)

const (
	undefined = "undefined"
)

var errChannelNotFound = errors.New("chan not found")

type Conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	mu       sync.RWMutex
}

func New(size int) *Conveyer {
	return &Conveyer{
		size:     size,
		channels: make(map[string]chan string),
	}
}

func (c *Conveyer) RegisterDecorator(
	fn func(
		ctx context.Context,
		input chan string,
		output chan string,
	) error,
	input string,
	output string,
) {
	in, out := c.getOrCreate(input), c.getOrCreate(output)
	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
	c.mu.Unlock()
}

func (c *Conveyer) RegisterMultiplexer(
	fn func(
		ctx context.Context,
		input []chan string,
		output chan string,
	) error,
	input []string,
	output string,
) {
	in := make([]chan string, len(input))
	for i, inputId := range input {
		in[i] = c.getOrCreate(inputId)
	}

	out := c.getOrCreate(output)

	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
	c.mu.Unlock()
}

func (c *Conveyer) RegisterSeparator(
	fn func(
		ctx context.Context,
		input chan string,
		output []chan string,
	) error,
	input string,
	output []string,
) {
	in := c.getOrCreate(input)
	out := make([]chan string, len(output))

	for i, outputId := range output {
		out[i] = c.getOrCreate(outputId)
	}

	c.mu.Lock()
	c.handlers = append(c.handlers, func(ctx context.Context) error {
		return fn(ctx, in, out)
	})
	c.mu.Unlock()
}

func (c *Conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.channels[input]
	c.mu.RUnlock()

	if ok {
		ch <- data

		return nil
	}

	return errChannelNotFound
}

func (c *Conveyer) Recv(output string) (string, error) {
	c.mu.RLock()
	ch, ok := c.channels[output]
	c.mu.RUnlock()

	if ok {
		readValue, ok := <-ch
		if !ok {
			return undefined, nil
		}

		return readValue, nil
	}

	return "", errChannelNotFound
}

func (c *Conveyer) Run(ctx context.Context) error {
	c.mu.RLock()
	handlers := append([]func(ctx context.Context) error(nil), c.handlers...)
	c.mu.RUnlock()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(handlers))

	var wg sync.WaitGroup

	for _, handler := range handlers {
		wg.Add(1)

		go func(handler func(ctx context.Context) error) {
			defer wg.Done()

			if err := handler(ctx); err != nil && !errors.Is(err, context.Canceled) {
				errCh <- err
			}
		}(handler)
	}

	var result error

	select {
	case <-ctx.Done():
	case result = <-errCh:
	}
	cancel()
	wg.Wait()

	c.mu.RLock()
	for _, ch := range c.channels {
		close(ch)
	}
	c.mu.RUnlock()

	return result
}

func (c *Conveyer) getOrCreate(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[id]; ok {
		return ch
	}

	ch := make(chan string, c.size)
	c.channels[id] = ch

	return ch
}

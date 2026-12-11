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

type conveyer struct {
	size     int
	channels map[string]chan string
	handlers []func(ctx context.Context) error
	mu       sync.RWMutex
}

func (c *conveyer) RegisterDecorator(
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

func (c *conveyer) RegisterMultiplexer(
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

func (c *conveyer) RegisterSeparator(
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

func (c *conveyer) Send(input string, data string) error {
	c.mu.RLock()
	ch, ok := c.channels[input]
	c.mu.RUnlock()
	if ok {
		ch <- data

		return nil
	}

	return errChannelNotFound
}

func (c *conveyer) Recv(output string) (string, error) {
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

func (c *conveyer) getOrCreate(id string) chan string {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ch, ok := c.channels[id]; ok {
		return ch
	}
	ch := make(chan string, c.size)
	c.channels[id] = ch
	return ch
}

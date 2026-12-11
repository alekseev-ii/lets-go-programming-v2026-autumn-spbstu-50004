package handlers

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

const (
	noMultiplexer = "no multiplexer"
)

func MultiplexerFunc(ctx context.Context,
	input []chan string,
	output chan string,
) error {
	var wg sync.WaitGroup
	for _, in := range input {
		wg.Add(1)

		go func(in chan string) {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return
				case msg, ok := <-in:
					if !ok {
						return
					}

					if !strings.Contains(msg, noMultiplexer) {
						select {
						case output <- msg:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}(in)
	}

	wg.Wait()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("multiplexer: %w", err)
	}

	return nil
}

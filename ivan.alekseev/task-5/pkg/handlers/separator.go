package handlers

import "context"

func SeparatorFunc(ctx context.Context,
	input chan string,
	output []chan string,
) error {
	chanInd := 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-input:
			if !ok {
				return nil
			}
			select {
			case output[chanInd] <- msg:
			case <-ctx.Done():
				return ctx.Err()
			}

			chanInd = (chanInd + 1) % len(output)
		}
	}
}

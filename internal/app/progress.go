package app

import "context"

type sendFunc func(string) bool

func progressSender(ctx context.Context, ch chan<- string) sendFunc {
	return func(msg string) bool {
		select {
		case ch <- msg:
			return true
		case <-ctx.Done():
			return false
		}
	}
}

package job

import (
	"context"
	"errors"
	"testing"
)

func TestJobStreamsProgressAndResult(t *testing.T) {
	j := Start(context.Background(), func(ctx context.Context, ch chan<- string) error {
		ch <- "step 1"
		ch <- "step 2"
		return nil
	})
	var messages []string
	for {
		msg, ok, err := j.Next()
		if !ok {
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			break
		}
		messages = append(messages, msg)
	}
	if len(messages) != 2 || messages[0] != "step 1" || messages[1] != "step 2" {
		t.Fatalf("messages = %v", messages)
	}
}

func TestJobCancel(t *testing.T) {
	j := Start(context.Background(), func(ctx context.Context, ch chan<- string) error {
		<-ctx.Done()
		return ctx.Err()
	})
	j.Cancel()
	_, ok, err := j.Next()
	if ok || !errors.Is(err, context.Canceled) {
		t.Fatalf("Next() ok=%v err=%v, want canceled", ok, err)
	}
}

package job

import "context"

// Job runs a cancellable task that streams progress messages and reports one
// final error. It owns the goroutine, context and channels used by the TUI.
type Job struct {
	Progress chan string
	errCh    chan error
	cancel   context.CancelFunc
}

func Start(parent context.Context, fn func(context.Context, chan<- string) error) *Job {
	ctx, cancel := context.WithCancel(parent)
	j := &Job{
		Progress: make(chan string),
		errCh:    make(chan error, 1),
		cancel:   cancel,
	}
	go func() {
		defer cancel()
		err := fn(ctx, j.Progress)
		close(j.Progress)
		j.errCh <- err
		close(j.errCh)
	}()
	return j
}

func (j *Job) Cancel() {
	if j != nil && j.cancel != nil {
		j.cancel()
	}
}

func (j *Job) Next() (msg string, ok bool, err error) {
	msg, ok = <-j.Progress
	if !ok {
		return "", false, <-j.errCh
	}
	return msg, true, nil
}

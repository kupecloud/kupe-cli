package cli

import (
	"context"
	"errors"
	"testing"
	"time"
)

// lateCancelContext reports cancellation before its AfterFunc callbacks have
// started, the short window a real context has while it is being cancelled.
type lateCancelContext struct {
	done chan struct{}
	err  error
}

func (c *lateCancelContext) Deadline() (time.Time, bool)         { return time.Time{}, false }
func (c *lateCancelContext) Done() <-chan struct{}               { return c.done }
func (c *lateCancelContext) Err() error                          { return c.err }
func (c *lateCancelContext) Value(any) any                       { return nil }
func (c *lateCancelContext) AfterFunc(func()) (stop func() bool) { return func() bool { return true } }

type cancellingInput struct {
	ctx    *lateCancelContext
	closes int
}

func (i *cancellingInput) Read(p []byte) (int, error) {
	i.ctx.err = context.Canceled
	close(i.ctx.done)
	return copy(p, "partial"), nil
}

func (i *cancellingInput) Close() error {
	i.closes++
	return nil
}

func TestReadInputClosesInputWhenItReturnsBeforeTheCancelCallback(t *testing.T) {
	ctx := &lateCancelContext{done: make(chan struct{})}
	input := &cancellingInput{ctx: ctx}
	data, err := ReadInput(ctx, input, 1024)
	if data != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("data=%q err=%v", data, err)
	}
	if input.closes != 1 {
		t.Fatalf("input closed %d times, want 1", input.closes)
	}
}

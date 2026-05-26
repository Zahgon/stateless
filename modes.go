package stateless

import (
	"context"
	"sync"
	"sync/atomic"
)

type fireMode interface {
	Fire(ctx context.Context, trigger Trigger, args ...any) error
	Firing() bool
}

type fireModeImmediate struct {
	ops atomic.Uint64
	sm  *StateMachine
}

func (f *fireModeImmediate) Firing() bool { _ = "STUB: not implemented"; return false }

func (f *fireModeImmediate) Fire(ctx context.Context, trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

type queuedTrigger struct {
	Context context.Context
	Trigger Trigger
	Args    []any
}

type fireModeQueued struct {
	firing atomic.Bool
	sm     *StateMachine

	triggers []queuedTrigger
	mu       sync.Mutex // guards triggers
}

func (f *fireModeQueued) Firing() bool { _ = "STUB: not implemented"; return false }

func (f *fireModeQueued) Fire(ctx context.Context, trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *fireModeQueued) enqueue(ctx context.Context, trigger Trigger, args ...any) {
	_ = "STUB: not implemented"
	return
}

func (f *fireModeQueued) fetch() (et queuedTrigger, ok bool) {
	_ = "STUB: not implemented"
	return *new(queuedTrigger), false
}

func (f *fireModeQueued) execute(et queuedTrigger) error { _ = "STUB: not implemented"; return nil }

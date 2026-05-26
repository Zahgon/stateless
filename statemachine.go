package stateless

import (
	"context"
	"reflect"
	"sync"
)

// State is used to to represent the possible machine states.
type State = any

// Trigger is used to represent the triggers that cause state transitions.
type Trigger = any

// FiringMode enumerate the different modes used when Fire-ing a trigger.
type FiringMode uint8

const (
	// FiringQueued mode shoud be used when run-to-completion is required. This is the recommended mode.
	FiringQueued FiringMode = iota
	// FiringImmediate should be used when the queing of trigger events are not needed.
	// Care must be taken when using this mode, as there is no run-to-completion guaranteed.
	FiringImmediate
)

// Transition describes a state transition.
type Transition struct {
	Source      State
	Destination State
	Trigger     Trigger

	isInitial bool
}

// IsReentry returns true if the transition is a re-entry,
// i.e. the identity transition.
func (t *Transition) IsReentry() bool { _ = "STUB: not implemented"; return false }

type TransitionFunc = func(context.Context, Transition)

// UnhandledTriggerActionFunc defines a function that will be called when a trigger is not handled.
type UnhandledTriggerActionFunc = func(ctx context.Context, state State, trigger Trigger, unmetGuards []string) error

// DefaultUnhandledTriggerAction is the default unhandled trigger action.
func DefaultUnhandledTriggerAction(_ context.Context, state State, trigger Trigger, unmetGuards []string) error {
	_ = "STUB: not implemented"
	return nil
}

func callEvents(events []TransitionFunc, ctx context.Context, transition Transition) {
	_ = "STUB: not implemented"
	return
}

// A StateMachine is an abstract machine that can be in exactly one of a finite number of states at any given time.
// It is safe to use the StateMachine concurrently, but non of the callbacks (state manipulation, actions, events, ...) are guarded,
// so it is up to the client to protect them against race conditions.
type StateMachine struct {
	stateConfig            map[State]*stateRepresentation
	triggerConfig          map[Trigger]triggerWithParameters
	stateAccessor          func(context.Context) (State, []any, error)
	stateMutator           func(context.Context, State, ...any) error
	unhandledTriggerAction UnhandledTriggerActionFunc
	onTransitioningEvents  []TransitionFunc
	onTransitionedEvents   []TransitionFunc
	stateMutex             sync.RWMutex
	mode                   fireMode
}

func newStateMachine(firingMode FiringMode) *StateMachine { _ = "STUB: not implemented"; return nil }

// NewStateMachine returns a queued state machine.
func NewStateMachine(initialState State) *StateMachine { _ = "STUB: not implemented"; return nil }

// NewStateMachineWithMode returns a state machine with the desired firing mode
func NewStateMachineWithMode(initialState State, firingMode FiringMode) *StateMachine {
	_ = "STUB: not implemented"
	return nil
}

// NewStateMachineWithExternalStorage returns a state machine with external state storage.
func NewStateMachineWithExternalStorage(stateAccessor func(context.Context) (State, error), stateMutator func(context.Context, State) error, firingMode FiringMode) *StateMachine {
	_ = "STUB: not implemented"
	return nil
}

// NewStateMachineWithExternalStorageAndArgs returns a state machine with external state storage. This version allows for arguments which were passed to the state mutator to be retained.
func NewStateMachineWithExternalStorageAndArgs(stateAccessor func(context.Context) (State, []any, error), stateMutator func(context.Context, State, ...any) error, firingMode FiringMode) *StateMachine {
	_ = "STUB: not implemented"
	return nil
}

// ToGraph returns the DOT representation of the state machine.
// It is not guaranteed that the returned string will be the same in different executions.
func (sm *StateMachine) ToGraph() string { _ = "STUB: not implemented"; return "" }

// State returns the current state.
func (sm *StateMachine) State(ctx context.Context) (State, error) {
	_ = "STUB: not implemented"
	return *new(State), nil
}

// StateWithArgs returns the current state along with any arguments that were passed to the state mutator.
// This is useful when using NewStateMachineWithExternalStorageAndArgs to retain additional state information.
func (sm *StateMachine) StateWithArgs(ctx context.Context) (State, []any, error) {
	_ = "STUB: not implemented"
	return *new(State), nil, nil
}

// MustState returns the current state without the error.
// It is safe to use this method when used together with NewStateMachine
// or when using NewStateMachineWithExternalStorage / NewStateMachineWithExternalStorageAndArgs with a state accessor that
// does not return an error.
func (sm *StateMachine) MustState() State { _ = "STUB: not implemented"; return *new(State) }

// PermittedTriggers see PermittedTriggersCtx.
func (sm *StateMachine) PermittedTriggers(args ...any) ([]Trigger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// PermittedTriggersCtx returns the currently-permissible trigger values.
func (sm *StateMachine) PermittedTriggersCtx(ctx context.Context, args ...any) ([]Trigger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Activate see ActivateCtx.
func (sm *StateMachine) Activate() error { _ = "STUB: not implemented"; return nil }

// ActivateCtx activates current state. Actions associated with activating the current state will be invoked.
// The activation is idempotent and subsequent activation of the same current state
// will not lead to re-execution of activation callbacks.
func (sm *StateMachine) ActivateCtx(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// Deactivate see DeactivateCtx.
func (sm *StateMachine) Deactivate() error { _ = "STUB: not implemented"; return nil }

// DeactivateCtx deactivates current state. Actions associated with deactivating the current state will be invoked.
// The deactivation is idempotent and subsequent deactivation of the same current state
// will not lead to re-execution of deactivation callbacks.
func (sm *StateMachine) DeactivateCtx(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// IsInState see IsInStateCtx.
func (sm *StateMachine) IsInState(state State) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// IsInStateCtx determine if the state machine is in the supplied state.
// Returns true if the current state is equal to, or a substate of, the supplied state.
func (sm *StateMachine) IsInStateCtx(ctx context.Context, state State) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// CanFire see CanFireCtx.
func (sm *StateMachine) CanFire(trigger Trigger, args ...any) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// CanFireCtx returns true if the trigger can be fired in the current state.
func (sm *StateMachine) CanFireCtx(ctx context.Context, trigger Trigger, args ...any) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// SetTriggerParameters specify the arguments that must be supplied when a specific trigger is fired.
func (sm *StateMachine) SetTriggerParameters(trigger Trigger, argumentTypes ...reflect.Type) {
	_ = "STUB: not implemented"
	return
}

// Fire see FireCtx
func (sm *StateMachine) Fire(trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

// FireCtx transition from the current state via the specified trigger.
// The target state is determined by the configuration of the current state.
// Actions associated with leaving the current state and entering the new one will be invoked.
//
// An error is returned if any of the state machine actions or the state callbacks return an error
// without wrapping. It can also return an error if the trigger is not mapped to any state change,
// being this error the one returned by `OnUnhandledTrigger` func.
//
// There is no rollback mechanism in case there is an action error after the state has been changed.
// Guard clauses or error states can be used gracefully handle this situations.
//
// The context is passed down to all actions and callbacks called within the scope of this method.
// There is no context error checking, although it may be implemented in future releases.
func (sm *StateMachine) FireCtx(ctx context.Context, trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

// OnTransitioned registers a callback that will be invoked every time the state machine
// successfully finishes a transitions from one state into another.
func (sm *StateMachine) OnTransitioned(fn ...TransitionFunc) { _ = "STUB: not implemented"; return }

// OnTransitioning registers a callback that will be invoked every time the state machine
// starts a transitions from one state into another.
func (sm *StateMachine) OnTransitioning(fn ...TransitionFunc) { _ = "STUB: not implemented"; return }

// OnUnhandledTrigger override the default behaviour of returning an error when an unhandled trigger.
func (sm *StateMachine) OnUnhandledTrigger(fn UnhandledTriggerActionFunc) {
	_ = "STUB: not implemented"
	return
}

// Configure begin configuration of the entry/exit actions and allowed transitions
// when the state machine is in a particular state.
func (sm *StateMachine) Configure(state State) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// Firing returns true when the state machine is processing a trigger.
func (sm *StateMachine) Firing() bool { _ = "STUB: not implemented"; return false }

// String returns a human-readable representation of the state machine.
// It is not guaranteed that the order of the PermittedTriggers is the same in consecutive executions.
func (sm *StateMachine) String() string { _ = "STUB: not implemented"; return "" }

// PermittedTriggers only returns an error if state accessor returns one, and it has already been checked.

func (sm *StateMachine) setState(ctx context.Context, state State, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sm *StateMachine) currentState(ctx context.Context) (*stateRepresentation, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sm *StateMachine) stateRepresentation(state State) *stateRepresentation {
	_ = "STUB: not implemented"
	return nil
}

// Check again, since another goroutine may have added it while we were waiting for the lock.

func (sm *StateMachine) internalFire(ctx context.Context, trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sm *StateMachine) internalFireOne(ctx context.Context, trigger Trigger, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

// ignored

// If a trigger was found on a superstate that would cause unintended reentry, don't trigger.

func (sm *StateMachine) handleReentryTrigger(ctx context.Context, sr *stateRepresentation, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sm *StateMachine) handleTransitioningTrigger(ctx context.Context, sr *stateRepresentation, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

// Check if state has changed by entering new state (by firing triggers in OnEntry or such)

func (sm *StateMachine) enterState(ctx context.Context, sr *stateRepresentation, transition Transition, args ...any) (*stateRepresentation, error) {
	_ = "STUB: not implemented"
	// Enter the new state
	return nil, nil
}

// Recursively enter substates that have an initial transition

// Verify that the target state is a substate
// Check if state has substate(s), and if an initial transition(s) has been set up.

package stateless

import (
	"context"
)

type actionBehaviour struct {
	Action      ActionFunc
	Description invocationInfo
	Trigger     *Trigger
}

func (a actionBehaviour) Execute(ctx context.Context, transition Transition, args ...any) (err error) {
	_ = "STUB: not implemented"
	return nil
}

type actionBehaviourSteady struct {
	Action      func(ctx context.Context) error
	Description invocationInfo
}

func (a actionBehaviourSteady) Execute(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

type stateRepresentation struct {
	State                   State
	InitialTransitionTarget State
	Superstate              *stateRepresentation
	EntryActions            []actionBehaviour
	ExitActions             []actionBehaviour
	ActivateActions         []actionBehaviourSteady
	DeactivateActions       []actionBehaviourSteady
	Substates               []*stateRepresentation
	TriggerBehaviours       map[Trigger][]triggerBehaviour
	HasInitialState         bool
}

func newstateRepresentation(state State) *stateRepresentation {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) SetInitialTransition(state State) { _ = "STUB: not implemented"; return }

func (sr *stateRepresentation) state() State { _ = "STUB: not implemented"; return *new(State) }

func (sr *stateRepresentation) CanHandle(ctx context.Context, trigger Trigger, args ...any) (ok bool) {
	_ = "STUB: not implemented"
	return false
}

func (sr *stateRepresentation) FindHandler(ctx context.Context, trigger Trigger, args ...any) (handler triggerBehaviourResult, ok bool) {
	_ = "STUB: not implemented"
	return *new(triggerBehaviourResult), false
}

func (sr *stateRepresentation) findHandler(ctx context.Context, trigger Trigger, args ...any) (result triggerBehaviourResult, ok bool) {
	_ = "STUB: not implemented"
	return *new(triggerBehaviourResult), false
}

func (sr *stateRepresentation) Activate(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) Deactivate(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) Enter(ctx context.Context, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) Exit(ctx context.Context, transition Transition, args ...any) (err error) {
	_ = "STUB: not implemented"
	return nil
}

// Must check if there is a superstate, and if we are leaving that superstate

// Check if destination is within the state list

// Destination state is within the list, exit first superstate only if it is NOT the the first

// Exit the superstate as well

func (sr *stateRepresentation) InternalAction(ctx context.Context, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) IncludeState(state State) bool {
	_ = "STUB: not implemented"
	return false
}

func (sr *stateRepresentation) IsIncludedInState(state State) bool {
	_ = "STUB: not implemented"
	return false
}

func (sr *stateRepresentation) AddTriggerBehaviour(tb triggerBehaviour) {
	_ = "STUB: not implemented"
	return
}

func (sr *stateRepresentation) PermittedTriggers(ctx context.Context, args ...any) (triggers []Trigger) {
	_ = "STUB: not implemented"
	return nil
}

// remove duplicated

func (sr *stateRepresentation) executeActivationActions(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) executeDeactivationActions(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) executeEntryActions(ctx context.Context, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

func (sr *stateRepresentation) executeExitActions(ctx context.Context, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

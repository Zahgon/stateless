package stateless

import (
	"context"
)

type transitionKey struct{}

func withTransition(ctx context.Context, transition Transition) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

// GetTransition returns the transition from the context.
// If there is no transition the returned value is empty.
func GetTransition(ctx context.Context) Transition {
	_ = "STUB: not implemented"
	return *new(Transition)
}

// ActionFunc describes a generic action function.
// The context will always contain Transition information.
type ActionFunc = func(ctx context.Context, args ...any) error

// GuardFunc defines a generic guard function.
type GuardFunc = func(ctx context.Context, args ...any) bool

// DestinationSelectorFunc defines a functions that is called to select a dynamic destination.
type DestinationSelectorFunc = func(ctx context.Context, args ...any) (State, error)

// StateConfiguration is the configuration for a single state value.
type StateConfiguration struct {
	sm     *StateMachine
	sr     *stateRepresentation
	lookup func(State) *stateRepresentation
}

// State is configured with this configuration.
func (sc *StateConfiguration) State() State {
	_ = "STUB: not implemented"

	// Machine that is configured with this configuration.
	return *new(State)
}

func (sc *StateConfiguration) Machine() *StateMachine {
	_ = "STUB: not implemented"

	// InitialTransition adds an initial transition to this state.
	// When entering the current state the state machine will look for an initial transition,
	// and enter the target state.
	return nil
}

func (sc *StateConfiguration) InitialTransition(targetState State) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// Permit accept the specified trigger and transition to the destination state if the guard conditions are met (if any).
func (sc *StateConfiguration) Permit(trigger Trigger, destinationState State, guards ...GuardFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// InternalTransition add an internal transition to the state machine.
// An internal action does not cause the Exit and Entry actions to be triggered, and does not change the state of the state machine.
func (sc *StateConfiguration) InternalTransition(trigger Trigger, action ActionFunc, guards ...GuardFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// PermitReentry accept the specified trigger, execute exit actions and re-execute entry actions.
// Reentry behaves as though the configured state transitions to an identical sibling state.
// Applies to the current state only. Will not re-execute superstate actions, or
// cause actions to execute transitioning between super- and sub-states.
func (sc *StateConfiguration) PermitReentry(trigger Trigger, guards ...GuardFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// Ignore the specified trigger when in the configured state, if the guards return true.
func (sc *StateConfiguration) Ignore(trigger Trigger, guards ...GuardFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// PermitDynamic accept the specified trigger and transition to the destination state, calculated dynamically by the supplied function.
func (sc *StateConfiguration) PermitDynamic(trigger Trigger, selector DestinationSelectorFunc, guards ...GuardFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnActive specify an action that will execute when activating the configured state.
func (sc *StateConfiguration) OnActive(action func(context.Context) error) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnDeactivate specify an action that will execute when deactivating the configured state.
func (sc *StateConfiguration) OnDeactivate(action func(context.Context) error) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnEntry specify an action that will execute when transitioning into the configured state.
func (sc *StateConfiguration) OnEntry(action ActionFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnEntryFrom Specify an action that will execute when transitioning into the configured state from a specific trigger.
func (sc *StateConfiguration) OnEntryFrom(trigger Trigger, action ActionFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnExit specify an action that will execute when transitioning from the configured state.
func (sc *StateConfiguration) OnExit(action ActionFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// OnExitWith specifies an action that will execute when transitioning from the configured state with a specific trigger.
func (sc *StateConfiguration) OnExitWith(trigger Trigger, action ActionFunc) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil
}

// SubstateOf sets the superstate that the configured state is a substate of.
// Substates inherit the allowed transitions of their superstate.
// When entering directly into a substate from outside of the superstate,
// entry actions for the superstate are executed.
// Likewise when leaving from the substate to outside the supserstate,
// exit actions for the superstate will execute.
func (sc *StateConfiguration) SubstateOf(superstate State) *StateConfiguration {
	_ = "STUB: not implemented"
	return nil

	// Check for accidental identical cyclic configuration
}

// Check for accidental identical nested cyclic configuration

// Build list of super states and check for

// Check if superstate is already added to hashset

// The check was OK, we can add this

package stateless

import (
	"context"
	"reflect"
)

type invocationInfo struct {
	Method string
}

func newinvocationInfo(method any) invocationInfo {
	_ = "STUB: not implemented"
	return *new(invocationInfo)
}

func (inv invocationInfo) String() string { _ = "STUB: not implemented"; return "" }

type guardCondition struct {
	Guard       GuardFunc
	Description invocationInfo
}

type transitionGuard struct {
	Guards []guardCondition
}

func newtransitionGuard(guards ...GuardFunc) transitionGuard {
	_ = "STUB: not implemented"
	return *new(transitionGuard)
}

// GuardConditionsMet is true if all of the guard functions return true.
func (t transitionGuard) GuardConditionMet(ctx context.Context, args ...any) bool {
	_ = "STUB: not implemented"
	return false
}

func (t transitionGuard) UnmetGuardConditions(ctx context.Context, buf []string, args ...any) []string {
	_ = "STUB: not implemented"
	return nil
}

type triggerBehaviour interface {
	GuardConditionMet(context.Context, ...any) bool
	UnmetGuardConditions(context.Context, []string, ...any) []string
	GetTrigger() Trigger
}

type baseTriggerBehaviour struct {
	Guard   transitionGuard
	Trigger Trigger
}

func (t *baseTriggerBehaviour) GetTrigger() Trigger {
	_ = "STUB: not implemented"
	return *new(Trigger)
}

func (t *baseTriggerBehaviour) GuardConditionMet(ctx context.Context, args ...any) bool {
	_ = "STUB: not implemented"
	return false
}

func (t *baseTriggerBehaviour) UnmetGuardConditions(ctx context.Context, buf []string, args ...any) []string {
	_ = "STUB: not implemented"
	return nil
}

type ignoredTriggerBehaviour struct {
	baseTriggerBehaviour
}

type reentryTriggerBehaviour struct {
	baseTriggerBehaviour
	Destination State
}

type transitioningTriggerBehaviour struct {
	baseTriggerBehaviour
	Destination State
}

type dynamicTriggerBehaviour struct {
	baseTriggerBehaviour
	Destination func(context.Context, ...any) (State, error)
}

type internalTriggerBehaviour struct {
	baseTriggerBehaviour
	Action ActionFunc
}

func (t *internalTriggerBehaviour) Execute(ctx context.Context, transition Transition, args ...any) error {
	_ = "STUB: not implemented"
	return nil
}

type triggerBehaviourResult struct {
	Handler              triggerBehaviour
	UnmetGuardConditions []string
}

// triggerWithParameters associates configured parameters with an underlying trigger value.
type triggerWithParameters struct {
	Trigger       Trigger
	ArgumentTypes []reflect.Type
}

func (t triggerWithParameters) validateParameters(args ...any) { _ = "STUB: not implemented"; return }

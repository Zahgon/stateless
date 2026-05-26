package stateless

import (
	"strings"
)

type graph struct{}

type transitionLabel struct {
	reentry       []string
	internal      []string
	transitioning []string
	ignored       []string
}

type usedTransitionTypes struct {
	hasReentry  bool
	hasInternal bool
	hasIgnored  bool
}

func (g *graph) formatStateMachine(sm *StateMachine) string { _ = "STUB: not implemented"; return "" }

func (g *graph) writeLegend(used usedTransitionTypes, sb *strings.Builder) {
	_ = "STUB: not implemented"
	return
}

// Legend at bottom right (only if there are special transitions)

func (g *graph) formatActions(sr *stateRepresentation) string { _ = "STUB: not implemented"; return "" }

func (g *graph) formatOneState(sb *strings.Builder, sr *stateRepresentation, level int) {
	_ = "STUB: not implemented"
	return
}

func (g *graph) getEntryActions(ab []actionBehaviour, t Trigger) []string {
	_ = "STUB: not implemented"
	return nil
}

func (g *graph) collectTransitionTypes(sr *stateRepresentation, used *usedTransitionTypes) {
	_ = "STUB: not implemented"
	return
}

func (g *graph) formatAllStateTransitions(sb *strings.Builder, sm *StateMachine, sr *stateRepresentation) {
	_ = "STUB: not implemented"
	return
}

// TODO: not supported yet

func (g *graph) toTransitionsLabel(t transitionLabel) string { _ = "STUB: not implemented"; return "" }

func (g *graph) formatOneTransition(trigger Trigger, actions []string, guards transitionGuard) string {
	_ = "STUB: not implemented"
	return ""
}

func (g *graph) formatOneLine(sb *strings.Builder, fromNodeName, toNodeName, label string) {
	_ = "STUB: not implemented"
	return
}

func clusterStr(state any, quote, init bool) string { _ = "STUB: not implemented"; return "" }

func str(v any, quote bool) string { _ = "STUB: not implemented"; return "" }

func isHTML(s string) bool { _ = "STUB: not implemented"; return false }

func isLetter(ch rune) bool { _ = "STUB: not implemented"; return false }

func isID(s string) bool { _ = "STUB: not implemented"; return false }

func isDigit(ch rune) bool { _ = "STUB: not implemented"; return false }

func isNumber(s string) bool { _ = "STUB: not implemented"; return false }

func isStringLit(s string) bool { _ = "STUB: not implemented"; return false }

func esc(s string, quote bool) string { _ = "STUB: not implemented"; return "" }

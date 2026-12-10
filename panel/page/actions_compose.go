package page

import (
	actionspkg "go.feluqa.numerimondes.com/actions"
	actionview "go.feluqa.numerimondes.com/panel/dsl/actions"
)

// Action registers an action by name on this page.
func (s *PageBuilder) Action(name string) *actionview.ActionBuilder {
	return register(s, kindAction, s.actions, name, actionview.NewAction(name))
}

// CloseButton registers an action that closes the current modal.
func (s *PageBuilder) CloseButton(name, label string) *actionview.ActionBuilder {
	return s.Action(name).Label(label).Handle(func(*actionview.ActionCtx) (actionspkg.Outcome, error) {
		return actionspkg.NewEffects().CloseModal(), nil
	})
}

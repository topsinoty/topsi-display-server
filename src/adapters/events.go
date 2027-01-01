package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-display-server/modules/bindings/display"
	"github.com/topsinoty/topsi-display-server/modules/bindings/process"
	"github.com/topsinoty/topsi-display-server/src/core"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/values"
	"github.com/topsinoty/topsi-lib/go/wire"
)

type Replier struct{}

type next struct {
	Event variant `json:"event"`
}

type variant struct {
	Tag string `json:"tag"`
	Val *typed `json:"val,omitempty"`
}

type typed struct {
	Text    string `json:"text"`
	Entered bool   `json:"entered"`
}

var tags = map[core.EventKind]string{core.Shown: "shown", core.Input: "input", core.Closed: "closed"}

func (Replier) Defer(key string) error {
	return wire.Ended(process.Defer(types.ID(key)))
}

func (Replier) Reply(key string, event core.Event, refused error) error {
	outcome := values.Encoded(refused)

	if refused == nil {
		outcome = values.Encode(map[string]next{"ok": {Event: encoded(event)}})
	}

	return wire.Ended(process.Reply(types.ID(key), cm.ToList(outcome)))
}

func (Replier) Kill(target string) error {
	return wire.Ended(process.Kill(types.ProcessID(target)))
}

func encoded(event core.Event) variant {
	if event.Kind != core.Input {
		return variant{Tag: tags[event.Kind]}
	}

	return variant{Tag: tags[event.Kind], Val: &typed{Text: event.Typed.Text, Entered: event.Typed.Entered}}
}

func fromEvent(event display.Event) core.Event {
	if typed := event.Input(); typed != nil {
		return core.Event{Kind: core.Input, Typed: core.Typed{Text: typed.Text, Entered: typed.Entered}}
	}

	if event.Closed() {
		return core.Event{Kind: core.Closed}
	}

	return core.Event{Kind: core.Shown}
}

func toEvent(event core.Event) display.Event {
	switch event.Kind {
	case core.Input:
		return display.EventInput(display.Typed{Text: event.Typed.Text, Entered: event.Typed.Entered})

	case core.Closed:
		return display.EventClosed()
	}

	return display.EventShown()
}

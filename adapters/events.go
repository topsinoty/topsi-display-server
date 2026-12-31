package adapters

import (
	"github.com/topsinoty/topsi-display-server/bindings/display"
	"github.com/topsinoty/topsi-display-server/bindings/process"
	"github.com/topsinoty/topsi-display-server/core"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
)

type Sleeper struct{}

func (Sleeper) Sleep(key string) error {
	return wire.Ended(process.Sleep(types.ID(key)))
}

func (Sleeper) Wake(key string) error {
	return wire.Ended(process.Wake(types.ID(key)))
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

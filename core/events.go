package core

import "github.com/topsinoty/topsi-lib/go/values"

type EventKind uint8

const (
	Shown EventKind = iota
	Input
	Closed
)

type Event struct {
	Kind  EventKind
	Typed Typed
}

type Typed struct {
	Text    string
	Entered bool
}

func (server *DisplayServer) Send(process string, event Event) (waiting bool, err error) {
	if _, err := server.admit(displayService, "Send"); err != nil {
		return false, err
	}

	if _, served := server.serving[process]; !served {
		return false, values.Missing
	}

	if server.deferred[process] {
		server.answer(process, event, nil)

		return true, nil
	}

	server.events[process] = append(server.events[process], event)

	return false, nil
}

func (server *DisplayServer) Next() (event Event, ready bool, err error) {
	_, _, process, err := server.callersWindow("Next")

	if err != nil {
		return Event{}, false, err
	}

	if len(server.events[process]) == 0 {
		err = server.replier.Defer(process)
		server.deferred[process] = err == nil

		return Event{}, false, err
	}

	event = server.events[process][0]
	server.events[process] = server.events[process][1:]

	return event, true, nil
}

func (server *DisplayServer) answer(process string, event Event, refused error) {
	if !server.deferred[process] {
		return
	}

	delete(server.deferred, process)
	_ = server.replier.Reply(process, event, refused)
}

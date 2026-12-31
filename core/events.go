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

func (server *DisplayServer) Send(process string, event Event) error {
	if _, err := server.admit(displayService, "Send"); err != nil {
		return err
	}

	if _, served := server.serving[process]; !served {
		return values.Missing
	}

	server.events[process] = append(server.events[process], event)

	return server.sleeper.Wake(process)
}

func (server *DisplayServer) Next() (Event, error) {
	_, _, process, err := server.callersWindow("Next")

	for err == nil && len(server.events[process]) == 0 {
		err = server.waitFor(process)
	}

	if err != nil {
		return Event{}, err
	}

	event := server.events[process][0]
	server.events[process] = server.events[process][1:]

	return event, nil
}

func (server *DisplayServer) waitFor(process string) error {
	if _, served := server.serving[process]; !served {
		return values.Missing
	}

	return server.sleeper.Sleep(process)
}

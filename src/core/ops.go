package core

import (
	"maps"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

const (
	displayService = "os.display#Display"
	sessionService = "os.session#Session"
)

func (server *DisplayServer) Save(base string, arrangement Arrangement, serving Serving) (string, error) {
	if _, err := server.admit(sessionService, "Save"); err != nil {
		return "", err
	}

	previous, err := server.sessionAt(base)

	if err != nil {
		return "", err
	}

	if err := arrangement.validate(); err != nil {
		return "", err
	}

	next := previous.rearranged(arrangement)

	return next.Revision, server.commit(next, server.kept(next, serving))
}

func (server *DisplayServer) kept(next Session, serving Serving) Serving {
	merged := Serving{}
	maps.Copy(merged, serving)
	taken := slices.Collect(maps.Values(serving))

	for process, key := range server.serving {
		if _, named := serving[process]; !named && next.hasWindow(key) && !slices.Contains(taken, key) {
			merged[process] = key
		}
	}

	return merged
}

func (server *DisplayServer) Restore() (session Session, serving Serving, found bool, err error) {
	if _, err := server.admit(sessionService, "Restore"); err != nil {
		return Session{}, nil, false, err
	}

	session, err = server.loadSession()

	if err != nil || session.Revision == "" {
		return Session{}, nil, false, err
	}

	return session, server.serving, true, server.files.Restore(session.FilesRevision)
}

func (server *DisplayServer) Draw(surface Surface) error {
	session, key, _, err := server.callersWindow("Draw")

	if err != nil {
		return err
	}

	return server.commit(session.withSurface(key, surface), server.serving)
}

func (server *DisplayServer) Recall() (surface Surface, found bool, err error) {
	session, key, _, err := server.callersWindow("Recall")

	if err != nil {
		return Surface{}, false, err
	}

	surface, found = session.Held[key]

	return surface, found, nil
}

func (server *DisplayServer) admit(service, operation string) (Caller, error) {
	caller, err := server.authority.Caller()

	if err != nil {
		return Caller{}, err
	}

	return caller, caller.Authorize(service, operation)
}

func (server *DisplayServer) sessionAt(base string) (Session, error) {
	if base == "" {
		return Session{}, nil
	}

	session, err := server.loadSession()

	if err == nil && session.Revision != base {
		return Session{}, values.Conflict
	}

	return session, err
}

func (server *DisplayServer) callersWindow(operation string) (session Session, key, process string, err error) {
	caller, err := server.admit(displayService, operation)

	if err != nil {
		return Session{}, "", "", err
	}

	session, err = server.loadSession()

	if err != nil {
		return Session{}, "", "", err
	}

	key, served := server.serving[caller.Process]

	if served && session.hasWindow(key) {
		return session, key, caller.Process, nil
	}

	serving := Serving{}
	maps.Copy(serving, server.serving)

	if key, found := session.unclaimed(caller.Module, slices.Collect(maps.Values(serving))); found {
		serving[caller.Process] = key
		server.serving = serving
		server.events[caller.Process] = []Event{{Kind: Shown}}

		return session, key, caller.Process, nil
	}

	opened, key := session.opened(caller.Module)
	serving[caller.Process] = key

	if err := server.commit(opened, serving); err != nil {
		return Session{}, "", "", err
	}

	server.events[caller.Process] = []Event{{Kind: Shown}}

	return opened, key, caller.Process, nil
}

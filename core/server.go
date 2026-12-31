package core

import (
	"errors"
	"maps"
	"slices"

	"github.com/topsinoty/topsi-lib/go/values"
)

type DisplayServer struct {
	files        Files
	persistence  Persistence
	presentation Presentation
	authority    Authority
	sleeper      Sleeper
	committed    *Session
	serving      Serving
	events       map[string][]Event
}

type Serving map[string]string

func New(
	files Files,
	persistence Persistence,
	presentation Presentation,
	authority Authority,
	sleeper Sleeper,
) *DisplayServer {
	return &DisplayServer{
		files:        files,
		persistence:  persistence,
		presentation: presentation,
		authority:    authority,
		sleeper:      sleeper,
		events:       map[string][]Event{},
	}
}

func (server *DisplayServer) loadSession() (Session, error) {
	if server.committed != nil {
		return *server.committed, nil
	}

	session, err := server.persistence.Load()

	if err != nil {
		return Session{}, err
	}

	if err := session.validate(); err != nil {
		return Session{}, err
	}

	server.committed = &session

	return session, nil
}

func (server *DisplayServer) commit(next Session, serving Serving) error {
	checkpoint, err := server.files.Checkpoint()

	if err != nil {
		return err
	}

	next.FilesRevision = checkpoint

	if err := server.persist(next); err != nil {
		return err
	}

	server.committed = &next
	server.release(serving)
	server.serving = serving
	server.presentation.Show(next)

	return nil
}

func (server *DisplayServer) persist(next Session) error {
	err := server.persistence.Save(next)

	if _, interrupted := errors.AsType[values.Ending](err); interrupted {
		server.committed = nil
	}

	return err
}

func (server *DisplayServer) release(serving Serving) {
	for _, process := range slices.Sorted(maps.Keys(server.serving)) {
		if _, kept := serving[process]; !kept {
			delete(server.events, process)
			_ = server.sleeper.Wake(process)
		}
	}
}

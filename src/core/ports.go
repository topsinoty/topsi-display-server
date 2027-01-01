package core

type Files interface {
	Checkpoint() (revision string, err error)
	Restore(revision string) error
}

type Persistence interface {
	Load() (Session, error)
	Save(session Session) error
}

type Presentation interface {
	Show(session Session)
}

type Replier interface {
	Defer(key string) error
	Reply(key string, event Event, refused error) error
	Kill(process string) error
}

type Authority interface {
	Caller() (Caller, error)
}

type Caller struct {
	Process   string
	Module    string
	Authorize func(service, operation string) error
}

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

type Sleeper interface {
	Sleep(key string) error
	Wake(key string) error
}

type Authority interface {
	Caller() (Caller, error)
}

type Caller struct {
	Process   string
	Module    string
	Authorize func(service, operation string) error
}

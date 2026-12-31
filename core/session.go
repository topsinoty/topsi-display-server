package core

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/topsinoty/topsi-lib/go/values"
)

type Session struct {
	Arrangement
	Revision      string
	FilesRevision string
	Held          map[string]Surface
}

type Arrangement struct {
	Windows []Window
	Focused *string
}

type Window struct {
	Key         string
	Application string
	X           int32
	Y           int32
	Width       uint64
	Height      uint64
	Minimized   bool
}

type Surface struct {
	Title string
	Text  string
	Field *Field
}

type Field struct {
	Label string
	Text  string
}

func (session Session) validate() error {
	for key := range session.Held {
		if !session.hasWindow(key) {
			return values.Invalid
		}
	}

	return session.Arrangement.validate()
}

func (arrangement Arrangement) validate() error {
	keys := map[string]bool{}

	for _, window := range arrangement.Windows {
		if keys[window.Key] {
			return values.Invalid
		}

		keys[window.Key] = true
	}

	if arrangement.Focused != nil && !keys[*arrangement.Focused] {
		return values.Invalid
	}

	return nil
}

func (arrangement Arrangement) hasWindow(key string) bool {
	return slices.ContainsFunc(arrangement.Windows, func(window Window) bool { return window.Key == key })
}

func (session Session) rearranged(arrangement Arrangement) Session {
	next := Session{
		Arrangement: arrangement,
		Revision:    values.Pin(values.Encode(arrangement)),
		Held:        maps.Clone(session.Held),
	}

	maps.DeleteFunc(next.Held, func(key string, _ Surface) bool { return !next.hasWindow(key) })

	return next
}

func (session Session) withSurface(key string, surface Surface) Session {
	held := map[string]Surface{}
	maps.Copy(held, session.Held)
	held[key] = surface
	session.Held = held

	return session
}

func (session Session) unclaimed(application string, claimed []string) (string, bool) {
	at := slices.IndexFunc(session.Windows, func(window Window) bool {
		return window.Application == application && !slices.Contains(claimed, window.Key)
	})

	if at < 0 {
		return "", false
	}

	return session.Windows[at].Key, true
}

func (session Session) opened(application string) (Session, string) {
	key := session.freshKey()
	arrangement := Arrangement{
		Windows: append(slices.Clone(session.Windows), Window{
			Key:         key,
			Application: application,
			X:           32,
			Y:           32,
			Width:       640,
			Height:      400,
		}),
		Focused: &key,
	}

	return session.rearranged(arrangement), key
}

func (session Session) freshKey() string {
	var highest uint64

	for _, window := range session.Windows {
		digits, numbered := strings.CutPrefix(window.Key, "w")

		if number, err := strconv.ParseUint(digits, 10, 64); numbered && err == nil {
			highest = max(highest, number)
		}
	}

	return "w" + strconv.FormatUint(highest+1, 10)
}

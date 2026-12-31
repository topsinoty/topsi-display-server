package core_test

import (
	"testing"

	"github.com/topsinoty/topsi-display-server/core"
	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
)

var (
	shown  = core.Event{Kind: core.Shown}
	closed = core.Event{Kind: core.Closed}
	typed  = core.Event{Kind: core.Input, Typed: core.Typed{Text: "ls", Entered: true}}
)

func sends(t *testing.T, server *core.DisplayServer, machine *machine, process string, events ...core.Event) {
	t.Helper()

	before := []string{machine.role, machine.process}
	machine.as("manager", "p1")

	for _, event := range events {
		test.Expect(t, server.Send(process, event), "ok")
	}

	machine.as(before[0], before[1])
}

func nexts(t *testing.T, server *core.DisplayServer, want core.Event) {
	t.Helper()

	event, err := server.Next()
	test.Expect(t, err, "ok")

	if event != want {
		t.Fatalf("got %v, want %v", event, want)
	}
}

func Test_s13_a_first_display_call_opens_a_focused_window_for_the_callers_module(t *testing.T) {
	server, machine, revision := opened(t)

	machine.as("application", "p9")
	recalls(t, server, "")
	machine.called(t, "checkpoint", "save", "show")
	recalls(t, server, "")
	machine.called(t)

	machine.as("manager", "p1")
	restored, serving, _, err := server.Restore()
	test.Expect(t, err, "ok")
	last := restored.Windows[len(restored.Windows)-1]

	if restored.Revision == revision || last.Key != "w1" || last.Application != "demo" || *restored.Focused != "w1" {
		t.Fatal(restored)
	}

	if serving["p9"] != "w1" || serving["pa"] != "a" {
		t.Fatal(serving)
	}

	_, err = server.Save(revision, arranged("a"), nil)
	test.Expect(t, err, "CONFLICT")

	machine.as("application", "p9")
	nexts(t, server, shown)
}

func Test_s13_only_the_manager_sends_and_only_to_a_process_with_a_window(t *testing.T) {
	server, machine, _ := opened(t)

	machine.as("application", "pa")
	test.Expect(t, server.Send("pa", shown), "DENIED")
	machine.as("manager", "p1")
	test.Expect(t, server.Send("p9", shown), "MISSING")
	machine.called(t)
}

func Test_s13_next_returns_a_windows_events_in_the_order_they_were_sent(t *testing.T) {
	server, machine, _ := opened(t)
	sends(t, server, machine, "pa", shown, typed)
	sends(t, server, machine, "pb", closed)
	machine.called(t, "wake pa", "wake pa", "wake pb")

	machine.as("application", "pa")
	nexts(t, server, shown)
	nexts(t, server, typed)
	machine.called(t)

	machine.waiting = func() error {
		sends(t, server, machine, "pa", closed)

		return nil
	}
	nexts(t, server, closed)
	machine.called(t, "sleep pa", "wake pa")

	machine.as("application", "pb")
	nexts(t, server, closed)
}

func Test_s13_a_sleeping_next_ends_when_its_window_goes_or_its_sleep_is_refused(t *testing.T) {
	server, machine, first := opened(t)

	machine.as("application", "pa")
	machine.waiting = func() error { return values.Closed }
	_, err := server.Next()
	test.Expect(t, err, "CLOSED")
	machine.called(t, "sleep pa")

	machine.waiting = func() error {
		machine.as("manager", "p1")
		_, err := server.Save(first, arranged("b"), core.Serving{"pb": "b"})
		machine.as("application", "pa")

		return err
	}
	_, err = server.Next()
	test.Expect(t, err, "MISSING")
	machine.called(t, "sleep pa", "checkpoint", "save", "wake pa", "show")
}

func Test_s13_a_process_that_loses_its_window_loses_its_events(t *testing.T) {
	server, machine, first := opened(t)
	sends(t, server, machine, "pa", typed)

	machine.as("manager", "p1")
	second, err := server.Save(first, arranged("a", "b"), core.Serving{"pb": "b"})
	test.Expect(t, err, "ok")
	_, err = server.Save(second, arranged("a", "b"), core.Serving{"pa": "a", "pb": "b"})
	test.Expect(t, err, "ok")
	machine.calls = nil

	machine.as("application", "pa")
	machine.waiting = func() error { return values.Closed }
	_, err = server.Next()
	test.Expect(t, err, "CLOSED")
	machine.called(t, "sleep pa")
}

func Test_s13_a_new_window_takes_a_key_after_the_highest_one_in_use(t *testing.T) {
	server, machine, first := opened(t)
	_, err := server.Save(first, arranged("w7", "other", "w2"), nil)
	test.Expect(t, err, "ok")

	machine.as("application", "p9")
	test.Expect(t, server.Draw(core.Surface{Text: "new"}), "ok")

	if machine.stored.Windows[3].Key != "w8" || machine.stored.Held["w8"].Text != "new" {
		t.Fatal(machine.stored)
	}
}

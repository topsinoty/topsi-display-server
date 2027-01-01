package core_test

import (
	"testing"

	"github.com/topsinoty/topsi-display-server/src/core"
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
		_, err := server.Send(process, event)
		test.Expect(t, err, "ok")
	}

	machine.as(before[0], before[1])
}

func nexts(t *testing.T, server *core.DisplayServer, want core.Event) {
	t.Helper()

	event, ready, err := server.Next()
	test.Expect(t, err, "ok")

	if !ready || event != want {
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
	_, err := server.Send("pa", shown)
	test.Expect(t, err, "DENIED")
	machine.as("manager", "p1")
	_, err = server.Send("p9", shown)
	test.Expect(t, err, "MISSING")
	machine.called(t)
}

func defers(t *testing.T, server *core.DisplayServer, want string) {
	t.Helper()

	_, ready, err := server.Next()
	test.Expect(t, err, want)

	if ready {
		t.Fatal("next returned an event it did not have")
	}
}

func Test_s13_next_returns_a_windows_events_in_the_order_they_were_sent(t *testing.T) {
	server, machine, _ := opened(t)
	sends(t, server, machine, "pa", shown, typed)
	sends(t, server, machine, "pb", closed)
	machine.called(t)

	machine.as("application", "pa")
	nexts(t, server, shown)
	nexts(t, server, typed)
	machine.called(t)

	defers(t, server, "ok")
	machine.called(t, "defer pa")
	machine.as("manager", "p1")
	waiting, err := server.Send("pa", closed)
	test.Expect(t, err, "ok")
	busy, err := server.Send("pa", typed)
	test.Expect(t, err, "ok")

	if !waiting || busy {
		t.Fatal("waiting is reported only for a process waiting in Next", waiting, busy)
	}

	machine.called(t, "reply pa")

	if machine.replies[0] != (reply{key: "pa", event: closed}) {
		t.Fatal(machine.replies)
	}

	machine.as("application", "pa")
	nexts(t, server, typed)
	machine.as("application", "pb")
	nexts(t, server, closed)
}

func Test_s13_a_deferred_next_is_refused_when_its_window_goes_or_it_cannot_defer(t *testing.T) {
	server, machine, first := opened(t)

	machine.as("application", "pa")
	machine.undeferred = values.Closed
	defers(t, server, "CLOSED")
	sends(t, server, machine, "pa", shown)
	machine.called(t, "defer pa")
	machine.as("application", "pa")
	nexts(t, server, shown)

	machine.undeferred = nil
	defers(t, server, "ok")
	machine.as("manager", "p1")
	_, err := server.Save(first, arranged("b"), core.Serving{"pb": "b"})
	test.Expect(t, err, "ok")
	machine.called(t, "defer pa", "checkpoint", "save", "reply pa", "kill pa", "show")
	test.Expect(t, machine.replies[0].refused, "MISSING")
}

func Test_s13_a_process_that_loses_its_window_loses_its_events(t *testing.T) {
	server, machine, first := opened(t)
	sends(t, server, machine, "pa", typed)

	machine.as("manager", "p1")
	second, err := server.Save(first, arranged("b"), core.Serving{"pb": "b"})
	test.Expect(t, err, "ok")
	_, err = server.Save(second, arranged("a", "b"), core.Serving{"pa": "a", "pb": "b"})
	test.Expect(t, err, "ok")
	machine.calls = nil

	machine.as("application", "pa")
	defers(t, server, "ok")
	machine.called(t, "defer pa")
}

func Test_s13_a_new_window_takes_a_key_after_the_highest_one_in_use(t *testing.T) {
	server, machine, first := opened(t)
	elsewhere := arranged("w7", "other", "w2")

	for at := range elsewhere.Windows {
		elsewhere.Windows[at].Application = "notes"
	}

	_, err := server.Save(first, elsewhere, nil)
	test.Expect(t, err, "ok")

	machine.as("application", "p9")
	test.Expect(t, server.Draw(core.Surface{Text: "new"}), "ok")

	if machine.stored.Windows[3].Key != "w8" || machine.stored.Held["w8"].Text != "new" {
		t.Fatal(machine.stored)
	}
}

func Test_d03_s13_a_restored_window_is_claimed_by_the_first_process_of_its_application_and_kept_by_saves(t *testing.T) {
	server, machine, _ := opened(t)
	machine.as("application", "pa")
	test.Expect(t, server.Draw(core.Surface{Text: "kept"}), "ok")

	reloaded := started(machine)
	machine.as("manager", "p1")
	restored, _, _, err := reloaded.Restore()
	test.Expect(t, err, "ok")
	machine.as("application", "pc")
	recalls(t, reloaded, "kept")

	machine.as("manager", "p1")
	_, err = reloaded.Save(restored.Revision, arranged("a", "b"), nil)
	test.Expect(t, err, "ok")
	_, serving, _, err := reloaded.Restore()
	test.Expect(t, err, "ok")

	if serving["pc"] != "a" || len(machine.stored.Windows) != 2 {
		t.Fatal(serving, machine.stored.Windows)
	}
}

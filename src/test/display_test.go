package core_test

import (
	"testing"

	"github.com/topsinoty/topsi-display-server/src/core"
	"github.com/topsinoty/topsi-lib/go/test"
	"github.com/topsinoty/topsi-lib/go/values"
)

func Test_s12_a_draw_changes_only_the_callers_window_and_keeps_the_revision(t *testing.T) {
	server, machine, revision := opened(t)

	machine.as("application", "pa")
	recalls(t, server, "")
	test.Expect(t, server.Draw(core.Surface{Text: "one"}), "ok")
	machine.called(t, "checkpoint", "save", "show")
	machine.as("application", "pb")
	recalls(t, server, "")
	test.Expect(t, server.Draw(core.Surface{Text: "two"}), "ok")
	machine.as("application", "pa")
	recalls(t, server, "one")

	if machine.shown.Revision != revision || len(machine.shown.Held) != 2 {
		t.Fatal(machine.shown)
	}
}

func Test_s11_what_a_window_holds_stays_with_its_key_and_goes_with_it(t *testing.T) {
	server, machine, first := opened(t)

	machine.as("application", "pa")
	test.Expect(t, server.Draw(core.Surface{Text: "held"}), "ok")
	machine.as("manager", "p1")
	second, err := server.Save(first, arranged("b", "a"), core.Serving{"p7": "a"})
	test.Expect(t, err, "ok")
	machine.as("application", "p7")
	recalls(t, server, "held")

	machine.as("manager", "p1")
	third, err := server.Save(second, arranged("b"), nil)
	test.Expect(t, err, "ok")
	_, err = server.Save(third, arranged("a"), core.Serving{"p7": "a"})
	test.Expect(t, err, "ok")
	machine.as("application", "p7")
	recalls(t, server, "")
}

func Test_s04_s12_v02_a_caller_is_identified_then_authorized_then_given_its_window(t *testing.T) {
	server, machine, revision := opened(t)

	refuseAll := func(want string) {
		t.Helper()
		_, err := server.Save(revision, arranged("a"), nil)
		test.Expect(t, err, want)
		_, _, _, err = server.Restore()
		test.Expect(t, err, want)
		test.Expect(t, server.Draw(core.Surface{}), want)
		_, _, err = server.Recall()
		test.Expect(t, err, want)
	}

	machine.as("stranger", "pa")
	refuseAll("DENIED")
	machine.unidentified = values.Closed
	refuseAll("CLOSED")
	machine.unidentified = nil

	machine.as("manager", "pa")
	test.Expect(t, server.Draw(core.Surface{}), "DENIED")
	machine.called(t)
}

func Test_s12_s13_f08_after_an_uncertain_save_a_removed_windows_process_gets_a_new_window(t *testing.T) {
	server, machine, first := opened(t)
	machine.unsaved = values.Unknown
	machine.lands = true
	_, err := server.Save(first, arranged("b"), nil)
	test.Expect(t, err, "UNKNOWN")
	machine.unsaved = nil
	machine.calls = nil

	machine.as("application", "pa")
	test.Expect(t, server.Draw(core.Surface{Text: "new"}), "ok")
	machine.called(t, "load", "checkpoint", "save", "show", "checkpoint", "save", "show")
	machine.as("application", "pb")
	test.Expect(t, server.Draw(core.Surface{Text: "kept"}), "ok")

	if len(machine.stored.Held) != 2 || machine.stored.Held["b"].Text != "kept" || machine.stored.Held["w1"].Text != "new" {
		t.Fatal(machine.stored)
	}
}

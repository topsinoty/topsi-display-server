package adapters

import (
	"go.bytecodealliance.org/cm"

	"github.com/topsinoty/topsi-display-server/modules/bindings/display"
	"github.com/topsinoty/topsi-display-server/modules/bindings/session"
	"github.com/topsinoty/topsi-display-server/src/core"
	"github.com/topsinoty/topsi-lib/go/types"
	"github.com/topsinoty/topsi-lib/go/wire"
)

type (
	recallResult  = cm.Result[display.OptionSurfaceShape, cm.Option[types.Surface], types.Error]
	nextResult    = cm.Result[display.EventShape, display.Event, types.Error]
	sentResult    = cm.Result[display.ErrorShape, bool, types.Error]
	restoreResult = cm.Result[session.OptionSnapshotShape, cm.Option[session.Snapshot], types.Error]
)

func Export(server *core.DisplayServer) {
	session.Exports.Save = wire.Serve1(func(snapshot session.Snapshot) wire.Named[types.ID] {
		arrangement, serving := fromSnapshot(snapshot)

		return wire.Identified[types.ID](server.Save(snapshot.Revision, arrangement, serving))
	})

	session.Exports.Restore = wire.Serve0(func() restoreResult {
		restored, serving, found, err := server.Restore()

		return wire.Answer[restoreResult](toSnapshot(restored, serving, found), err)
	})

	display.Exports.Draw = wire.Serve1(func(surface types.Surface) wire.Unit {
		return wire.Done(server.Draw(fromSurface(surface)))
	})

	display.Exports.Recall = wire.Serve0(func() recallResult {
		held, found, err := server.Recall()

		return wire.Answer[recallResult](toSurface(held, found), err)
	})

	display.Exports.Next = wire.Serve0(func() nextResult {
		event, _, err := server.Next()

		return wire.Answer[nextResult](toEvent(event), err)
	})

	display.Exports.Send = wire.Serve2(func(event display.Event, process display.ProcessID) sentResult {
		waiting, err := server.Send(string(process), fromEvent(event))

		return wire.Answer[sentResult](waiting, err)
	})
}

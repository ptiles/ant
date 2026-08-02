package pgrid

import (
	"fmt"
	"image"
)

type Turn struct {
	CurrLine GridLine
	PrevLine GridLine
	sign     bool
}

func (t Turn) GridAxes() GridAxes {
	return GridAxes{
		Axis0: t.CurrLine.Axis, Axis1: t.PrevLine.Axis,
		Coords: GridCoords{
			Offset0: t.CurrLine.Offset, Offset1: t.PrevLine.Offset,
		},
	}
}

func (t Turn) String() string {
	prevPointSignString := "-"
	if t.sign {
		prevPointSignString = "+"
	}
	return fmt.Sprintf("%s%s%s", t.CurrLine.String(), prevPointSignString, t.PrevLine.String())
}

func (f *Field) InitialPointOutside(r image.Rectangle) bool {
	return !f.InitialCenterPoint().In(r)
}

func (f *Field) InitialCenterPoint() image.Point {
	return f.GetCenterPoint(f.CurrTurn.GridAxes())
}

func (f *Field) SeedString(seedDropBits uint8) string {
	turn := f.CurrTurn
	turn.CurrLine.Offset >>= seedDropBits
	turn.PrevLine.Offset >>= seedDropBits

	// Same seed for five symmetric points
	//return fmt.Sprintf(
	//	"%d%t%d%d",
	//	(GridLinesTotal+turn.CurrLine.Axis-turn.PrevLine.Axis)%GridLinesTotal,
	//	turn.sign,
	//	turn.CurrLine.Offset, turn.PrevLine.Offset,
	//)

	// Different seeds
	return turn.String()
}

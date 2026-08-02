package pgrid

import (
	"github.com/ptiles/ant/pgrid/parse"
)

type Field struct {
	geometry Geometry
	Rules    []bool
	Limit    uint8
	CurrTurn Turn
}

func New(radius float64, rules []bool, initialPoint string) *Field {
	currAxis, currOffset, prevPointSign, prevAxis, prevOffset := parse.InitialPoint(initialPoint)

	currLine := GridLine{Axis: currAxis, Offset: OffsetInt(currOffset)}
	prevLine := GridLine{Axis: prevAxis, Offset: OffsetInt(prevOffset)}

	turn := Turn{
		CurrLine: currLine,
		PrevLine: prevLine,
		sign:     prevPointSign,
	}

	return &Field{
		Rules:    rules,
		Limit:    uint8(len(rules)),
		CurrTurn: turn,
		geometry: newGeometry(radius),
	}
}

type GridLine struct {
	Axis   uint8
	Offset OffsetInt
}

type GridPoint struct {
	Axes    GridAxes
	Offsets GridOffsets
}

type OffsetInt int32

type GridAxes struct {
	Axis0  uint8
	Axis1  uint8
	Coords GridCoords
}

type GridCoords struct {
	Offset0 OffsetInt
	Offset1 OffsetInt
}

type GridOffsets [GridLinesTotal]OffsetInt

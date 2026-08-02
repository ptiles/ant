package pgrid

import (
	"image"
	"iter"
)

func (f *Field) start() (
	Geometry, uint8, []bool,
	GridLine, GridLine, bool,
	GridAxes, GridLine, bool,
) {
	geometry, limit, rules := f.geometry, f.Limit, f.Rules
	currLine, prevLine, pointSign := f.CurrTurn.CurrLine, f.CurrTurn.PrevLine, f.CurrTurn.sign

	var (
		currAxes      GridAxes
		nextLine      GridLine
		nextPointSign bool
	)

	return geometry, limit, rules,
		currLine, prevLine, pointSign,
		currAxes, nextLine, nextPointSign
}

func (f *Field) stop(currLine, prevLine GridLine, pointSign bool) {
	f.CurrTurn = Turn{
		CurrLine: currLine,
		PrevLine: prevLine,
		sign:     pointSign,
	}
}

// RunAxesColor is used in cmd/ant
func (f *Field) RunAxesColor(maxSteps int) iter.Seq2[GridAxes, uint8] {
	return func(yield func(GridAxes, uint8) bool) {
		geometry, limit, rules,
			currLine, prevLine, pointSign,
			currAxes, nextLine, nextPointSign := f.start()

		for range maxSteps {
			axisRotation := geometry[prevLine.Axis][currLine.Axis].rotation

			// Keep axes in canon order
			if axisRotation {
				currAxes.Axis0, currAxes.Coords.Offset0 = prevLine.Axis, prevLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = currLine.Axis, currLine.Offset
			} else {
				currAxes.Axis0, currAxes.Coords.Offset0 = currLine.Axis, currLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = prevLine.Axis, prevLine.Offset
			}

			rule, pointColor := StepColor(currAxes, limit)
			isRightTurn := rules[rule]

			if !yield(currAxes, pointColor) {
				f.stop(currLine, prevLine, pointSign)
				return
			}

			positiveSide := isRightTurn != axisRotation != pointSign

			nextLine, nextPointSign = geometry[prevLine.Axis][currLine.Axis].deltas.nearestNeighbor(
				float64(prevLine.Offset), float64(currLine.Offset), positiveSide)

			currLine, prevLine, pointSign = nextLine, currLine, nextPointSign
		}

		f.stop(currLine, prevLine, pointSign)
	}
}

// RunPoint was used in cmd/ant-dry
func (f *Field) RunPoint(maxSteps int) iter.Seq2[GridAxes, image.Point] {
	return func(yield func(GridAxes, image.Point) bool) {
		geometry, limit, rules,
			currLine, prevLine, pointSign,
			currAxes, nextLine, nextPointSign := f.start()

		for range maxSteps {
			axisRotation := geometry[prevLine.Axis][currLine.Axis].rotation

			// Keep axes in canon order
			if axisRotation {
				currAxes.Axis0, currAxes.Coords.Offset0 = prevLine.Axis, prevLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = currLine.Axis, currLine.Offset
			} else {
				currAxes.Axis0, currAxes.Coords.Offset0 = currLine.Axis, currLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = prevLine.Axis, prevLine.Offset
			}

			rule := Step(currAxes, limit)
			isRightTurn := rules[rule]

			//centerPoint := f.GetCenterPoint(currAxes)
			centerPoint := currAxes.GetCenterPoint()
			if !yield(currAxes, centerPoint) {
				f.stop(currLine, prevLine, pointSign)
				return
			}

			positiveSide := isRightTurn != axisRotation != pointSign

			nextLine, nextPointSign = geometry[prevLine.Axis][currLine.Axis].deltas.nearestNeighbor(
				float64(prevLine.Offset), float64(currLine.Offset), positiveSide)

			currLine, prevLine, pointSign = nextLine, currLine, nextPointSign
		}

		f.stop(currLine, prevLine, pointSign)
	}
}

// RunAxes is used in cmd/ant-dry and cmd/ant-batch/path
func (f *Field) RunAxes(maxSteps int) iter.Seq[GridAxes] {
	return func(yield func(GridAxes) bool) {
		geometry, limit, rules,
			currLine, prevLine, pointSign,
			currAxes, nextLine, nextPointSign := f.start()

		for range maxSteps {
			axisRotation := geometry[prevLine.Axis][currLine.Axis].rotation

			// Keep axes in canon order
			if axisRotation {
				currAxes.Axis0, currAxes.Coords.Offset0 = prevLine.Axis, prevLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = currLine.Axis, currLine.Offset
			} else {
				currAxes.Axis0, currAxes.Coords.Offset0 = currLine.Axis, currLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = prevLine.Axis, prevLine.Offset
			}

			rule := Step(currAxes, limit)
			isRightTurn := rules[rule]

			if !yield(currAxes) {
				f.stop(currLine, prevLine, pointSign)
				return
			}

			positiveSide := isRightTurn != axisRotation != pointSign

			nextLine, nextPointSign = geometry[prevLine.Axis][currLine.Axis].deltas.nearestNeighbor(
				float64(prevLine.Offset), float64(currLine.Offset), positiveSide)

			currLine, prevLine, pointSign = nextLine, currLine, nextPointSign
		}

		f.stop(currLine, prevLine, pointSign)
	}
}

// RunTurns is used in cmd/ant-batch -ip
func (f *Field) RunTurns(maxSteps int) iter.Seq2[int, Turn] {
	return func(yield func(int, Turn) bool) {
		geometry, limit, rules,
			currLine, prevLine, pointSign,
			currAxes, nextLine, nextPointSign := f.start()

		for i := range maxSteps {
			axisRotation := geometry[prevLine.Axis][currLine.Axis].rotation

			// Keep axes in canon order
			if axisRotation {
				currAxes.Axis0, currAxes.Coords.Offset0 = prevLine.Axis, prevLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = currLine.Axis, currLine.Offset
			} else {
				currAxes.Axis0, currAxes.Coords.Offset0 = currLine.Axis, currLine.Offset
				currAxes.Axis1, currAxes.Coords.Offset1 = prevLine.Axis, prevLine.Offset
			}

			rule := Step(currAxes, limit)
			isRightTurn := rules[rule]

			if !yield(i, Turn{CurrLine: currLine, PrevLine: prevLine, sign: pointSign}) {
				f.stop(currLine, prevLine, pointSign)
				return
			}

			positiveSide := isRightTurn != axisRotation != pointSign

			nextLine, nextPointSign = geometry[prevLine.Axis][currLine.Axis].deltas.nearestNeighbor(
				float64(prevLine.Offset), float64(currLine.Offset), positiveSide)

			currLine, prevLine, pointSign = nextLine, currLine, nextPointSign
		}

		f.stop(currLine, prevLine, pointSign)
	}
}

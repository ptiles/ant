package ximage

import (
	"fmt"
	"image"
)

type RectN struct {
	image.Rectangle
	ScaleFactor int
}

func NewRectN(rectN image.Rectangle, scaleFactor int) RectN {
	return RectN{
		Rectangle:   rectN,
		ScaleFactor: scaleFactor,
	}
}

func NewRectNFromS(rectS image.Rectangle, scaleFactor int) RectN {
	return RectN{
		Rectangle:   rectMul(rectS, scaleFactor),
		ScaleFactor: scaleFactor,
	}
}

func (rn *RectN) String() string {
	return fmt.Sprintf("%sN%d", rn.Rectangle, rn.ScaleFactor)
}

func (rn *RectN) RectangleS() image.Rectangle {
	return rectDiv(rn.Rectangle, rn.ScaleFactor)
}

func (rn *RectN) RectangleN() image.Rectangle {
	return rn.Rectangle
}

func (rn *RectN) ToRectS() RectS {
	return RectS{
		Rectangle:   rectDiv(rn.Rectangle, rn.ScaleFactor),
		ScaleFactor: rn.ScaleFactor,
	}
}

func (rn *RectN) CenteredString() string {
	if rn.ScaleFactor == 0 {
		rn.ScaleFactor = NewRectSMaxSide(rn.Rectangle, 16*1024).ScaleFactor
	}

	center := RectCenter(rn.Rectangle)
	sizeS := rn.RectangleS().Size()
	return fmt.Sprintf("[%d,%d]#[%d,%d]*%d",
		center.X, center.Y, sizeS.X, sizeS.Y, rn.ScaleFactor,
	)
}

type RectS struct {
	image.Rectangle
	ScaleFactor int
}

func NewRectS(rectS image.Rectangle, scaleFactor int) RectS {
	return RectS{
		Rectangle:   rectS,
		ScaleFactor: scaleFactor,
	}
}

func NewRectSMaxSide(rect image.Rectangle, maxSide int) RectS {
	scaleFactor := 1

	for max(rect.Dx(), rect.Dy()) > maxSide {
		scaleFactor *= 2
		rect = rectDiv(rect, 2)
	}

	return RectS{
		Rectangle:   rect,
		ScaleFactor: scaleFactor,
	}
}

func NewRectSFromN(rectN image.Rectangle, scaleFactor int) RectS {
	return RectS{
		Rectangle:   rectDiv(rectN, scaleFactor),
		ScaleFactor: scaleFactor,
	}
}

func (rs *RectS) String() string {
	return fmt.Sprintf("%sS%d", rs.Rectangle, rs.ScaleFactor)
}

func (rs *RectS) RectangleN() image.Rectangle {
	return rectMul(rs.Rectangle, rs.ScaleFactor)
}

func (rs *RectS) RectangleS() image.Rectangle {
	return rs.Rectangle
}

func (rs *RectS) ToRectN() RectN {
	return RectN{
		Rectangle:   rectMul(rs.Rectangle, rs.ScaleFactor),
		ScaleFactor: rs.ScaleFactor,
	}
}

func floorSnap(v int) int {
	return (v >> 8) << 8
}

func ceilSnap(v int) int {
	return (v>>8 + 1) << 8
}

func SnapRect(rect image.Rectangle, padding int) image.Rectangle {
	return image.Rectangle{
		Min: image.Point{X: floorSnap(rect.Min.X - padding), Y: floorSnap(rect.Min.Y - padding)},
		Max: image.Point{X: ceilSnap(rect.Max.X + padding), Y: ceilSnap(rect.Max.Y + padding)},
	}
}

func RectGrow(rect image.Rectangle, maxDimension int) image.Rectangle {
	center := RectCenter(rect)
	size := image.Point{X: maxDimension, Y: maxDimension}
	return RectCenterSize(center, size)
}

func rectDiv(rect image.Rectangle, scaleFactor int) image.Rectangle {
	if scaleFactor == 0 || rect.Empty() {
		return image.Rectangle{}
	}
	if scaleFactor == 1 {
		return rect
	}
	return image.Rectangle{Min: rect.Min.Div(scaleFactor), Max: rect.Max.Div(scaleFactor)}
}

func rectMul(rect image.Rectangle, scaleFactor int) image.Rectangle {
	if scaleFactor == 0 || rect.Empty() {
		return image.Rectangle{}
	}
	if scaleFactor == 1 {
		return rect
	}
	return image.Rectangle{Min: rect.Min.Mul(scaleFactor), Max: rect.Max.Mul(scaleFactor)}
}

func RectCenter(rect image.Rectangle) image.Point {
	return rect.Min.Add(rect.Max).Div(2)
}

func RectCenterSize(center, size image.Point) image.Rectangle {
	halfSize := size.Div(2)
	return image.Rectangle{
		Min: center.Sub(halfSize),
		Max: center.Add(halfSize),
	}
}

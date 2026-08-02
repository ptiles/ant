package output

import (
	"image"

	"github.com/ptiles/ant/utils/txt"
	"github.com/ptiles/ant/utils/ximage"
	"golang.org/x/image/draw"
)

type Image struct {
	ResultRectN  image.Rectangle // ant rect
	ImageRectN   image.Rectangle // image rect
	imageS       *image.RGBA
	ScaleFactor  int
	maxDimension int
	dynamic      bool
}

func NewImage(rectangleN ximage.RectN, maxDimension int) *Image {
	return &Image{
		ResultRectN:  rectangleN.Rectangle,
		ImageRectN:   rectangleN.Rectangle,
		imageS:       image.NewRGBA(rectangleN.RectangleS()),
		ScaleFactor:  rectangleN.ScaleFactor,
		maxDimension: maxDimension,
		dynamic:      rectangleN.Empty(),
	}
}

func (i *Image) outputRectN() image.Rectangle {
	if i.dynamic {
		return i.ResultRectN
	}
	return i.ImageRectN
}

func (i *Image) RectCenteredString() string {
	rectN := ximage.NewRectN(i.ResultRectN, i.ScaleFactor)
	return rectN.CenteredString()
}

func (i *Image) halveImage() {
	i.ImageRectN = ximage.RectGrow(i.ResultRectN, i.maxDimension)
	imageRectS := ximage.NewRectSFromN(i.ImageRectN, i.ScaleFactor)

	newResultImageS := image.NewRGBA(imageRectS.Rectangle)
	draw.ApproxBiLinear.Scale(
		newResultImageS, rectHalf(i.imageS.Rect),
		i.imageS, i.imageS.Rect,
		draw.Over, nil,
	)
	i.imageS = newResultImageS
}

func (i *Image) mergeImage(modifiedImage *image.RGBA) {
	draw.BiLinear.Scale(
		i.imageS, ximage.NewRectSFromN(modifiedImage.Rect, i.ScaleFactor).Rectangle,
		modifiedImage, modifiedImage.Rect,
		draw.Over, nil,
	)
}

func (i *Image) Merge(modifiedImage *image.RGBA) {
	i.ResultRectN = i.ResultRectN.Union(modifiedImage.Rect)
	if i.dynamic {
		if !i.ResultRectN.In(i.ImageRectN) {
			if i.ScaleFactor == 0 {
				i.ScaleFactor = 1
			} else {
				i.ScaleFactor *= 2
				i.maxDimension *= 2
			}
			i.halveImage()
		}
	}
	i.mergeImage(modifiedImage)
}

func (i *Image) SaveImages(fileName string, keepAlpha bool) image.Rectangle {
	outputRectS := ximage.NewRectSFromN(i.outputRectN(), i.ScaleFactor)
	croppedRect := image.Rectangle{Min: image.Point{}, Max: outputRectS.Size()}

	croppedImg := image.NewNRGBA(croppedRect)
	sourcePoint := outputRectS.Min

	draw.Draw(croppedImg, croppedImg.Rect, i.imageS, sourcePoint, draw.Over)

	if !keepAlpha {
		ximage.RemoveAlpha(croppedImg)
	}

	ximage.SavePNG(croppedImg, fileName, txt.NewFromRect(outputRectS.ToRectN()))

	return croppedImg.Rect
}

func rectHalf(rect image.Rectangle) image.Rectangle {
	return image.Rectangle{Min: rect.Min.Div(2), Max: rect.Max.Div(2)}
}

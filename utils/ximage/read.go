package ximage

import (
	"image"
	"image/png"
	"os"
)

func ReadPNG(fileName string) (image.Image, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	return png.Decode(file)
}

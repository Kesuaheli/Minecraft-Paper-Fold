package paperfold

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/disintegration/imaging"
)

const (
	Width  = 830
	Height = 1174
)

type Type interface {
	Export() (img *image.NRGBA)
}

func GetSubImage(img image.Image, x, y, dx, dy int) (subImg *image.NRGBA) {
	subImg = image.NewNRGBA(image.Rect(0, 0, dx, dy))
	for i := range dx {
		for j := range dy {
			subImg.Set(i, j, img.At(x+i, y+j))
		}
	}
	return subImg
}

func Folds(path string) (img *image.NRGBA) {
	file, err := os.Open(path + "folds.png")
	if errors.Is(err, os.ErrNotExist) {
		return &image.NRGBA{}
	} else if err != nil {
		panic(fmt.Sprintf("could not open cat folds: %+v\n", err))
	}
	defer file.Close()
	imgRaw, err := png.Decode(file)
	if err != nil {
		panic(fmt.Sprintf("could not decode cat folds: %+v\n", err))
	}
	return imaging.Clone(imgRaw)
}

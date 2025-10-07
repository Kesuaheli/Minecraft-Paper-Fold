package cat

import (
	"image"
	"image/color"

	"github.com/Kesuaheli/papercraft/pxpc"
	"github.com/disintegration/imaging"
)

const (
	FLAG_TYPE = "cat"
	scale     = 8
)

type Cat struct {
	Head                        *pxpc.Element
	Nose                        *pxpc.Element
	LeftEar, RightEar           *pxpc.Element
	Body                        *pxpc.Element
	LeftFrontLeg, RightFrontLeg *pxpc.Element
	LeftBackLeg, RightBackLeg   *pxpc.Element
	Tail1, Tail2                *pxpc.Element
}

func New(i image.Image) (c *Cat) {
	return &Cat{
		Head:          pxpc.NewElement(i, 5, 4, 5, 0, 0),
		Nose:          pxpc.NewElement(i, 3, 2, 2, 0, 24),
		LeftEar:       pxpc.NewElement(i, 1, 1, 2, 6, 10),
		RightEar:      pxpc.NewElement(i, 1, 1, 2, 0, 10),
		Body:          pxpc.NewElement(i, 4, 16, 6, 20, 0),
		LeftFrontLeg:  pxpc.NewElement(i, 2, 10, 2, 40, 0),
		RightFrontLeg: pxpc.NewElement(i, 2, 10, 2, 40, 0),
		LeftBackLeg:   pxpc.NewElement(i, 2, 6, 2, 8, 13),
		RightBackLeg:  pxpc.NewElement(i, 2, 6, 2, 8, 13),
		Tail1:         pxpc.NewElement(i, 1, 8, 1, 0, 15),
		Tail2:         pxpc.NewElement(i, 1, 8, 1, 4, 15),
	}
}

func (c *Cat) Export() (img *image.NRGBA) {
	img = imaging.New(pxpc.Width/8, pxpc.Height/8, color.White)
	img = c.Head.Export(img, image.Pt(9, 4), "",
		" T",
		"WSEN",
		" xB",
	)
	img = c.Nose.Export(img, image.Pt(31, 16), "",
		" T",
		"WSE",
		" xB",
	)
	img = c.LeftEar.Export(img, image.Pt(43, 39), "",
		" tN",
		"rWTlEyB",
		" S",
	)
	img = c.RightEar.Export(img, image.Pt(35, 39), "",
		"  tN",
		"yBrWTlE",
		"  S",
	)
	img = c.Body.Export(img, image.Pt(9, 21), "",
		"  tT",
		"SENW",
		"  yB",
	)
	img = c.LeftFrontLeg.Export(img, image.Pt(59, 4), "",
		" T",
		"WSEN",
		" xB",
	)
	img = c.RightFrontLeg.Export(img, image.Pt(45, 4), "",
		"  tT",
		"NWSE",
		"  xB",
	)
	img = c.LeftBackLeg.Export(img, image.Pt(59, 22), "",
		"  tT",
		"SENW",
		"  yB",
	)
	img = c.RightBackLeg.Export(img, image.Pt(45, 22), "",
		" tT",
		"ENWS",
		" yB",
	)
	img = c.Tail1.Export(img, image.Pt(52, 36), "",
		"  T",
		"SENW",
		"  xB",
	)
	img = c.Tail2.Export(img, image.Pt(62, 36), "",
		"  T",
		"SENW",
		"  xB",
	)
	img = imaging.Resize(img, pxpc.Width, pxpc.Height, imaging.NearestNeighbor)
	return imaging.Overlay(img, Folds(), image.Pt(0, 0), 1)
}

func Folds() (img *image.NRGBA) {
	return pxpc.Folds("cat/")
}

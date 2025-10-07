package cat

import (
	"image"
	"image/color"

	"github.com/Kesuaheli/Minecraft-Paper-Fold/paperfold"
	"github.com/disintegration/imaging"
)

const (
	FLAG_TYPE = "cat"
	scale     = 8
)

type Cat struct {
	Head                        *paperfold.Element
	Nose                        *paperfold.Element
	LeftEar, RightEar           *paperfold.Element
	Body                        *paperfold.Element
	LeftFrontLeg, RightFrontLeg *paperfold.Element
	LeftBackLeg, RightBackLeg   *paperfold.Element
	Tail1, Tail2                *paperfold.Element
}

func New(i image.Image) (c *Cat) {
	return &Cat{
		Head:          paperfold.NewElement(i, 5, 4, 5, 0, 0),
		Nose:          paperfold.NewElement(i, 3, 2, 2, 0, 24),
		LeftEar:       paperfold.NewElement(i, 1, 1, 2, 6, 10),
		RightEar:      paperfold.NewElement(i, 1, 1, 2, 0, 10),
		Body:          paperfold.NewElement(i, 4, 16, 6, 20, 0),
		LeftFrontLeg:  paperfold.NewElement(i, 2, 10, 2, 40, 0),
		RightFrontLeg: paperfold.NewElement(i, 2, 10, 2, 40, 0),
		LeftBackLeg:   paperfold.NewElement(i, 2, 6, 2, 8, 13),
		RightBackLeg:  paperfold.NewElement(i, 2, 6, 2, 8, 13),
		Tail1:         paperfold.NewElement(i, 1, 8, 1, 0, 15),
		Tail2:         paperfold.NewElement(i, 1, 8, 1, 4, 15),
	}
}

func (c *Cat) Export() (img *image.NRGBA) {
	img = imaging.New(paperfold.Width/8, paperfold.Height/8, color.White)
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
	img = imaging.Resize(img, paperfold.Width, paperfold.Height, imaging.NearestNeighbor)
	return imaging.Overlay(img, Folds(), image.Pt(0, 0), 1)
}

func Folds() (img *image.NRGBA) {
	return paperfold.Folds("cat/")
}

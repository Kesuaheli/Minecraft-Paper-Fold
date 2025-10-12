package player

import (
	"image"
	"image/color"

	"github.com/Kesuaheli/Minecraft-Paper-Fold/paperfold"
	"github.com/disintegration/imaging"
)

const (
	FLAG_TYPE_WIDE = "player_wide"
	FLAG_TYPE_SLIM = "player_slim"
	SCALE          = 10

	SHEET_WIDTH  = paperfold.Width / SCALE
	SHEET_HEIGHT = paperfold.Height / SCALE / 2
)

type Player struct {
	Head, HeadOverlay         *paperfold.Element
	Body, BodyOverlay         *paperfold.Element
	LeftArm, LeftArmOverlay   *paperfold.Element
	LeftLeg, LeftLegOverlay   *paperfold.Element
	RightArm, RightArmOverlay *paperfold.Element
	RightLeg, RightLegOverlay *paperfold.Element

	flagType string
}

func New(i image.Image, flagType string) (p *Player) {
	armWidth := 4
	if flagType == FLAG_TYPE_SLIM {
		armWidth = 3
	}
	p = &Player{
		Head:        paperfold.NewElement(i, 8, 8, 8, 0, 0),
		HeadOverlay: paperfold.NewElement(i, 8, 8, 8, 32, 0),
		Body:        paperfold.NewElement(i, 8, 12, 4, 16, 16),
		RightArm:    paperfold.NewElement(i, armWidth, 12, 4, 40, 16),
		RightLeg:    paperfold.NewElement(i, 4, 12, 4, 0, 16),

		flagType: flagType,
	}
	if i.Bounds().Max.Y < 64 {
		// player has old skin format (no overlay, no left arm/leg)
		p.LeftArm = p.RightArm
		p.LeftLeg = p.RightLeg
	} else {
		p.LeftArm = paperfold.NewElement(i, armWidth, 12, 4, 32, 48)
		p.LeftLeg = paperfold.NewElement(i, 4, 12, 4, 16, 48)
		p.BodyOverlay = paperfold.NewElement(i, 8, 12, 4, 16, 32)
		p.LeftArmOverlay = paperfold.NewElement(i, armWidth, 12, 4, 48, 48)
		p.LeftLegOverlay = paperfold.NewElement(i, 4, 12, 4, 0, 48)
		p.RightArmOverlay = paperfold.NewElement(i, armWidth, 12, 4, 40, 32)
		p.RightLegOverlay = paperfold.NewElement(i, 4, 12, 4, 0, 32)
	}
	return p
}

func (p *Player) Export() (img *image.NRGBA) {
	return p.ExportWithBase(imaging.New(paperfold.Width, paperfold.Height, color.White))
}

func (p *Player) ExportWithBase(base *image.NRGBA) (img *image.NRGBA) {
	img = imaging.New(SHEET_WIDTH, SHEET_HEIGHT, color.Transparent)
	img = p.Head.Export(img, image.Pt(9, 4), "",
		" T",
		"WSEN",
		" xB",
	)
	img = p.HeadOverlay.Export(img, image.Pt(9, 4), "",
		" T",
		"WSEN",
		" xB",
	)
	img = p.Body.Export(img, image.Pt(17, 29), "",
		" T",
		"WSEN",
		" xB",
	)
	rightArmX := 42
	if p.flagType == FLAG_TYPE_SLIM {
		rightArmX = 44
	}
	img = p.LeftArm.Export(img, image.Pt(64, 6), "",
		" T",
		"WSEN",
		" xB",
	)
	img = p.RightArm.Export(img, image.Pt(rightArmX, 6), "",
		"  T",
		"NWSE",
		"  xB",
	)
	img = p.LeftLeg.Export(img, image.Pt(64, 29), "",
		" T",
		"WSEN",
		" xB",
	)
	img = p.RightLeg.Export(img, image.Pt(42, 29), "",
		"  T",
		"NWSE",
		"  xB",
	)

	if p.BodyOverlay != nil {
		img = p.BodyOverlay.Export(img, image.Pt(17, 29), "",
			" T",
			"WSEN",
			" xB",
		)
		img = p.LeftArmOverlay.Export(img, image.Pt(64, 6), "",
			" T",
			"WSEN",
			" xB",
		)
		img = p.RightArmOverlay.Export(img, image.Pt(rightArmX, 6), "",
			"  T",
			"NWSE",
			"  xB",
		)
		img = p.LeftLegOverlay.Export(img, image.Pt(64, 29), "",
			" T",
			"WSEN",
			" xB",
		)
		img = p.RightLegOverlay.Export(img, image.Pt(42, 29), "",
			"  T",
			"NWSE",
			"  xB",
		)
	}
	img = imaging.Resize(img, SHEET_WIDTH*SCALE, SHEET_HEIGHT*SCALE, imaging.NearestNeighbor)

	base = imaging.Overlay(base, img, image.Pt(0, 0), 1)
	return imaging.Overlay(base, Folds(p.flagType == FLAG_TYPE_SLIM), image.Pt(0, 0), 1)
}

func Folds(slim bool) (img *image.NRGBA) {
	if slim {
		return paperfold.Folds("player/slim_")
	}
	return paperfold.Folds("player/wide_")
}

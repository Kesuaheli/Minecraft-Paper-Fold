package paperfold

import (
	"image"

	"github.com/disintegration/imaging"
)

type Element struct {
	North, East, South, West, Top, Bottom *image.NRGBA
}

func NewElement(img image.Image, x, y, z, u, v int) *Element {
	return &Element{
		North:  GetSubImage(img, u+x+2*z, v+z, x, y),
		East:   GetSubImage(img, u+x+z, v+z, z, y),
		South:  GetSubImage(img, u+z, v+z, x, y),
		West:   GetSubImage(img, u, v+z, z, y),
		Top:    GetSubImage(img, u+z, v, x, z),
		Bottom: GetSubImage(img, u+x+z, v, x, z),
	}
}

func (e *Element) Export(background *image.NRGBA, pos image.Point, layout ...string) (img *image.NRGBA) {
	var (
		rowHeights    = make([]int, len(layout))
		colWidths     = make([]int, 0)
		width, height int
		indecies      = make(map[*image.NRGBA]image.Point)
	)
	for row, rowLayout := range layout {
		if len(colWidths) < len(rowLayout) {
			colWidths = append(colWidths, make([]int, len(rowLayout)-len(colWidths))...)
		}
		const (
			modifyNone = iota
			modifyRotate90
			modifyRotate180
			modifyRotate270
			modifyMirrorX
			modifyMirrorY
		)
		modifier := modifyNone
		var col int
		for _, faceLayout := range rowLayout {
			var face *image.NRGBA
			switch faceLayout {
			case 'l':
				modifier = modifyRotate90
				continue
			case 't':
				modifier = modifyRotate180
				continue
			case 'r':
				modifier = modifyRotate270
				continue
			case 'x':
				modifier = modifyMirrorX
				continue
			case 'y':
				modifier = modifyMirrorY
				continue
			case 'N':
				face = e.North
			case 'E':
				face = e.East
			case 'S':
				face = e.South
			case 'W':
				face = e.West
			case 'T':
				face = e.Top
			case 'B':
				face = e.Bottom
			default:
				modifier = modifyNone
				col++
				continue
			}

			switch modifier {
			case modifyRotate90:
				face = imaging.Rotate90(face)
			case modifyRotate180:
				face = imaging.Rotate180(face)
			case modifyRotate270:
				face = imaging.Rotate270(face)
			case modifyMirrorX:
				face = imaging.FlipV(face)
			case modifyMirrorY:
				face = imaging.FlipH(face)
			}
			modifier = modifyNone
			indecies[face] = image.Point{col, row}

			if colWidths[col] < face.Bounds().Dx() {
				width += face.Bounds().Dx() - colWidths[col]
				colWidths[col] = face.Bounds().Dx()
			}
			if rowHeights[row] < face.Bounds().Dy() {
				height += face.Bounds().Dy() - rowHeights[row]
				rowHeights[row] = face.Bounds().Dy()
			}
			col++
		}
	}

	img = image.NewNRGBA(image.Rect(0, 0, width, height))
	for face, index := range indecies {
		p := image.Point{}
		for _, height := range rowHeights[:index.Y] {
			p.Y += height
		}
		for _, width := range colWidths[:index.X] {
			p.X += width
		}
		background = imaging.Overlay(background, face, pos.Add(p), 1)
	}
	return background
}

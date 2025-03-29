package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type TextStyle struct {
	ForegroundColor   color.Color
	BackgroundColor   color.Color
	PaddingHorizontal float32
	PaddingVertical   float32
}

func DrawText(image *ebiten.Image, content string, x float32, y float32, font *text.GoTextFace, style *TextStyle) {
	op := &text.DrawOptions{}

	if style == nil {
		op.GeoM.Translate(float64(x), float64(y))
		text.Draw(image, content, font, op)
		return
	}

	width, height := text.Measure(content, font, 0)
	r, g, b, a := style.BackgroundColor.RGBA()
	vector.DrawFilledRect(image, x, y, float32(width)+style.PaddingHorizontal, float32(height)+style.PaddingVertical, color.RGBA{
		R: uint8(r),
		G: uint8(g),
		B: uint8(b),
		A: uint8(a),
	}, true)

	r, g, b, a = style.ForegroundColor.RGBA()
	op.ColorScale.SetR(float32(r))
	op.ColorScale.SetG(float32(g))
	op.ColorScale.SetB(float32(b))
	op.ColorScale.SetA(float32(a))
	op.GeoM.Translate(float64(x+(style.PaddingHorizontal/2)), float64(y+(style.PaddingVertical/2)))
	text.Draw(image, content, font, op)
}

func MeasureText(content string, font *text.GoTextFace) (float64, float64) {
	return text.Measure(content, font, 0)
}

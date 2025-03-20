package widgets

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Widget struct {
	Name      string
	Height    int
	Width     int
	OffScreen *ebiten.Image
	Font      *text.GoTextFaceSource
}

type Widgeter interface {
	Render(screen *ebiten.Image)
	RenderAt(screen *ebiten.Image, x float64, y float64)
}

func (w *Widget) Render() {
	w.RenderAt(w.OffScreen, 0.0, 0.0)
}

func (w *Widget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Clear()

	vector.DrawFilledRect(w.OffScreen, 0, float32(w.Height)-32, float32(w.Width), 32, color.White, true)
	textWidth, _ := text.Measure(w.Name, &text.GoTextFace{
		Source: w.Font,
		Size:   28,
	}, 0)
	op := &text.DrawOptions{}
	op.ColorScale.SetR(0)
	op.ColorScale.SetG(0)
	op.ColorScale.SetB(0)
	op.GeoM.Translate(float64(w.Width/2)-textWidth, float64(w.Height)-32)
	text.Draw(w.OffScreen, w.Name, &text.GoTextFace{
		Source: w.Font,
		Size:   28,
	}, op)
}

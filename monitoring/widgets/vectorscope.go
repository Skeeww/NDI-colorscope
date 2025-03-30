package widgets

import (
	"image"
	"image/color"

	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

type VectorscopeWidget struct {
	Widget
	op        *ebiten.DrawImageOptions
	bankA     **image.RGBA
	bankB     **image.RGBA
	bankAUsed *bool
}

func NewVectorscopeWidget(bankA **image.RGBA, bankB **image.RGBA, bankAUsed *bool) (*VectorscopeWidget, error) {
	vectorScope := &VectorscopeWidget{
		Widget: Widget{
			Name:   "Vectorscope",
			Height: 250,
			Width:  250,
			OffScreen: ebiten.NewImageWithOptions(image.Rect(0, 0, 250, 250), &ebiten.NewImageOptions{
				Unmanaged: true,
			}),
		},
		op:        &ebiten.DrawImageOptions{},
		bankA:     bankA,
		bankB:     bankB,
		bankAUsed: bankAUsed,
	}
	return vectorScope, nil
}

func (w *VectorscopeWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *VectorscopeWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Fill(color.Black)

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	if *w.bankAUsed && *w.bankB != nil {
		w.OffScreen.WritePixels((*w.bankB).Pix)
	} else if !*w.bankAUsed && *w.bankA != nil {
		*w.bankAUsed = true
		w.OffScreen.WritePixels((*w.bankA).Pix)
		*w.bankAUsed = false
	}

	w.op.GeoM.Reset()
	w.op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, w.op)
}

package widgets

import (
	"image/color"

	"enssat.tv/monitoring/libs/ndi"
	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type VectorscopeWidget struct {
	Widget
	frame *ndi.VideoFrame
}

func NewVectorscopeWidget(frame *ndi.VideoFrame) (*VectorscopeWidget, error) {
	return &VectorscopeWidget{
		Widget: Widget{
			Name:      "Vectorscope",
			Height:    250,
			Width:     250,
			OffScreen: ebiten.NewImage(250, 250),
		},
		frame: frame,
	}, nil
}

func (w *VectorscopeWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *VectorscopeWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Clear()

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	vector.DrawFilledRect(w.OffScreen, 0, 0, float32(w.Width), float32(w.Height), color.Black, false)
	for i := 0; i < int(w.frame.XRes*w.frame.YRes*4)-4; i += 4 {
		r0 := (*w.frame.Frame)[i]
		g0 := (*w.frame.Frame)[i+1]
		b0 := (*w.frame.Frame)[i+2]
		r1 := (*w.frame.Frame)[i+4]
		g1 := (*w.frame.Frame)[i+5]
		b1 := (*w.frame.Frame)[i+6]

		_, u0, v0 := color.RGBToYCbCr(r0, g0, b0)
		_, u1, v1 := color.RGBToYCbCr(r1, g1, b1)

		startPoint := []float32{float32(u0) / 255.0 * float32(w.Width), float32(v0) / 255.0 * float32(w.Height)}
		endPoint := []float32{float32(u1) / 255.0 * float32(w.Width), float32(v1) / 255.0 * float32(w.Height)}
		vector.StrokeLine(w.OffScreen, startPoint[0], startPoint[1], endPoint[0], endPoint[1], 1, color.White, false)
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}

package widgets

import (
	"image"
	"image/color"

	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
)

type WaveformWidget struct {
	Widget
	op         *ebiten.DrawImageOptions
	imageBank  *utils.TwoBankRGBAImage
	foreground *ebiten.Image
}

func NewWaveformWidget(imageBank *utils.TwoBankRGBAImage) (*WaveformWidget, error) {
	waveform := &WaveformWidget{
		Widget: Widget{
			Name:   "Waveform",
			Height: 250,
			Width:  450,
			OffScreen: ebiten.NewImageWithOptions(image.Rect(0, 0, 450, 250), &ebiten.NewImageOptions{
				Unmanaged: true,
			}),
		},
		op:        &ebiten.DrawImageOptions{},
		imageBank: imageBank,
		foreground: ebiten.NewImageWithOptions(image.Rect(0, 0, 450, 250), &ebiten.NewImageOptions{
			Unmanaged: true,
		}),
	}
	return waveform, nil
}

func (w *WaveformWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *WaveformWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Fill(color.Black)

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	bankImage := w.imageBank.GetImage()
	if bankImage != nil {
		w.foreground.WritePixels(bankImage.Pix)
	}

	w.op.GeoM.Reset()
	w.op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, w.op)
	screen.DrawImage(w.foreground, w.op)
}

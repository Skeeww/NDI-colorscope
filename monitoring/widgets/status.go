package widgets

import (
	"image"
	"image/color"

	"enssat.tv/monitoring/assets"
	"enssat.tv/monitoring/services"
	"enssat.tv/monitoring/ui"
	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type StatusWidget struct {
	Widget
	fontRegular *text.GoTextFaceSource
	fontBold    *text.GoTextFaceSource
	services    []services.Servicer
}

func NewStatusWidget(services []services.Servicer) (*StatusWidget, error) {
	fontRegular, err := utils.LoadFont(assets.JetBrainsMonoRegular)
	if err != nil {
		return nil, err
	}
	fontBold, err := utils.LoadFont(assets.JetBrainsMonoExtraBold)
	if err != nil {
		return nil, err
	}

	return &StatusWidget{
		Widget: Widget{
			Name:   "Status",
			Height: 250,
			Width:  200,
			OffScreen: ebiten.NewImageWithOptions(image.Rect(0, 0, 200, 250), &ebiten.NewImageOptions{
				Unmanaged: true,
			}),
			Font: fontRegular,
		},
		fontRegular: fontRegular,
		fontBold:    fontBold,
		services:    services,
	}, nil
}

func (w *StatusWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *StatusWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Clear()

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	font := &text.GoTextFace{
		Source: w.fontRegular,
		Size:   32,
	}

	for i, service := range w.services {
		style := &ui.TextStyle{
			ForegroundColor:   color.White,
			BackgroundColor:   color.RGBA{A: 255},
			PaddingHorizontal: 32,
			PaddingVertical:   8,
		}

		if srv, ok := service.(services.SingleServicer); ok {
			switch srv.GetStatus() {
			case services.StatusWorking:
				style.BackgroundColor = color.RGBA{G: 255, A: 255}
			case services.StatusDegraded:
				style.BackgroundColor = color.RGBA{R: 255, G: 165, A: 255}
			case services.StatusFailed:
				style.BackgroundColor = color.RGBA{R: 255, A: 255}
			default:
				style.BackgroundColor = color.Transparent
			}
			ui.DrawText(w.OffScreen, srv.GetName(), 0, float32(i)*50, font, style)
		} else if srvs, ok := service.(services.MultiServicer); ok {
			servicesName, servicesStatus := srvs.GetStatus()
			for j, name := range servicesName {
				switch servicesStatus[j] {
				case services.StatusWorking:
					style.BackgroundColor = color.RGBA{G: 255, A: 255}
				case services.StatusDegraded:
					style.BackgroundColor = color.RGBA{R: 255, G: 165, A: 255}
				case services.StatusFailed:
					style.BackgroundColor = color.RGBA{R: 255, A: 255}
				default:
					style.BackgroundColor = color.Transparent
				}
				ui.DrawText(w.OffScreen, name, 0, float32(i+j)*50, font, style)
			}
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}

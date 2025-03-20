package widgets

import (
	"enssat.tv/monitoring/services"
	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type StatusWidget struct {
	Widget
	textFont     *text.GoTextFace
	onlineAsset  *utils.Asset
	offlineAsset *utils.Asset
	obsService   *services.ObsService
}

func NewStatusWidget(service *services.ObsService) (*StatusWidget, error) {
	font, err := utils.LoadFontAsset("./assets/fonts/JetBrainsMono-ExtraBold.ttf")
	if err != nil {
		return nil, err
	}

	online, err := utils.NewAssetFromPath("./assets/status-online.png")
	if err != nil {
		return nil, err
	}
	online.SetScale(32, 32)

	offline, err := utils.NewAssetFromPath("./assets/status-offline.png")
	if err != nil {
		return nil, err
	}
	offline.SetScale(32, 32)

	return &StatusWidget{
		Widget: Widget{
			Name:      "Status",
			Height:    200,
			Width:     400,
			OffScreen: ebiten.NewImage(200, 400),
			Font:      font,
		},
		textFont: &text.GoTextFace{
			Source: font,
			Size:   24,
		},
		onlineAsset:  online,
		offlineAsset: offline,
		obsService:   service,
	}, nil
}

func (w *StatusWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *StatusWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.Widget.RenderAt(screen, x, y)

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	if w.obsService.IsOnline {
		w.onlineAsset.SetPosition(16, 16)
		w.onlineAsset.Draw(w.OffScreen)
	} else {
		w.offlineAsset.SetPosition(16, 16)
		w.offlineAsset.Draw(w.OffScreen)
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}

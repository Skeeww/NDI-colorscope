package widgets

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"enssat.tv/monitoring/assets"
	"enssat.tv/monitoring/ui"
	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type StatisticWidget struct {
	Widget
	fontRegular *text.GoTextFaceSource
	fontBold    *text.GoTextFaceSource
	title       string
	value       *float64
}

func NewStatisticWidget(title string, value *float64) (*StatisticWidget, error) {
	fontRegular, err := utils.LoadFont(assets.JetBrainsMonoRegular)
	if err != nil {
		return nil, err
	}
	fontBold, err := utils.LoadFont(assets.JetBrainsMonoExtraBold)
	if err != nil {
		return nil, err
	}

	return &StatisticWidget{
		Widget: Widget{
			Name:   "Statistic",
			Height: 200,
			Width:  250,
			OffScreen: ebiten.NewImageWithOptions(image.Rect(0, 0, 250, 200), &ebiten.NewImageOptions{
				Unmanaged: true,
			}),
			Font: fontRegular,
		},
		fontRegular: fontRegular,
		fontBold:    fontBold,
		title:       title,
		value:       value,
	}, nil
}

func (w *StatisticWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *StatisticWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Clear()

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	font := &text.GoTextFace{
		Source: w.fontRegular,
		Size:   32,
	}

	titleWidth, titleHeight := ui.MeasureText(w.title, font)
	vector.DrawFilledRect(w.OffScreen, 0, float32(w.Height)-float32(titleHeight), float32(w.Width), float32(w.Height), color.White, true)
	ui.DrawText(w.OffScreen, w.title, float32(w.Width/2)-float32(titleWidth/2), float32(w.Height)-float32(titleHeight), font, &ui.TextStyle{
		BackgroundColor: color.Transparent,
		ForegroundColor: color.Black,
	})
	if w.value != nil {
		ui.DrawText(w.OffScreen, strconv.Itoa(int(math.Round(*w.value))), 0, 50, font, &ui.TextStyle{
			BackgroundColor: color.Transparent,
			ForegroundColor: color.White,
		})
	}

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}

package widgets

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"time"

	"enssat.tv/monitoring/assets"
	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ClockWidget struct {
	Widget
	hourFont *text.GoTextFace
}

func NewClockWidget() (*ClockWidget, error) {
	font, err := utils.LoadFont(assets.JetBrainsMonoExtraBold)
	if err != nil {
		return nil, err
	}

	return &ClockWidget{
		Widget: Widget{
			Name:   "Clock",
			Height: 400,
			Width:  400,
			OffScreen: ebiten.NewImageWithOptions(image.Rect(0, 0, 400, 400), &ebiten.NewImageOptions{
				Unmanaged: true,
			}),
			Font: font,
		},
		hourFont: &text.GoTextFace{
			Source: font,
			Size:   60,
		},
	}, nil
}

func (w *ClockWidget) Render(screen *ebiten.Image) {
	w.RenderAt(screen, 0.0, 0.0)
}

func (w *ClockWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	w.OffScreen.Clear()

	x = utils.Clamp(x-float64(w.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(w.Height)/2, 0, float64(screen.Bounds().Dy()))

	radius := 195.0
	alpha := (math.Pi * 2.0) / 60.0
	offset := -math.Pi / 2
	currentTime := time.Now()
	for i := 0; i < 60; i++ {
		x := float64(w.OffScreen.Bounds().Dx()/2) + math.Cos(alpha*float64(i)+offset)*float64(radius)
		y := float64(w.OffScreen.Bounds().Dy()/2) + math.Sin(alpha*float64(i)+offset)*float64(radius)
		if currentTime.Second() > i {
			vector.DrawFilledCircle(w.OffScreen, float32(x), float32(y), 5, color.White, true)
		}
	}
	textW, textH := text.Measure(fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), w.hourFont, 0.0)
	clockX := float64(w.OffScreen.Bounds().Dx()/2) - (textW / 2)
	clockY := float64(w.OffScreen.Bounds().Dy()/2) - (textH / 2)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(clockX, clockY)
	if currentTime.Second()%2 == 0 {
		text.Draw(w.OffScreen, fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), w.hourFont, &text.DrawOptions{
			DrawImageOptions: *op,
		})
	} else {
		text.Draw(w.OffScreen, fmt.Sprintf("%d %02d", currentTime.Hour(), currentTime.Minute()), w.hourFont, &text.DrawOptions{
			DrawImageOptions: *op,
		})
	}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(w.OffScreen, op)
}

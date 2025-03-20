package widgets

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"enssat.tv/monitoring/utils"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ClockWidget struct {
	Widget
	offScreen *ebiten.Image
	hourFont  *text.GoTextFace
}

func NewClockWidget() (*ClockWidget, error) {
	font, err := utils.LoadFontAsset("./assets/fonts/JetBrainsMono-ExtraBold.ttf")
	if err != nil {
		return nil, err
	}

	widget := Widget{
		Name:   "Clock",
		Height: 400,
		Width:  400,
	}

	return &ClockWidget{
		Widget:    widget,
		offScreen: ebiten.NewImage(widget.Width, widget.Height),
		hourFont: &text.GoTextFace{
			Source: font,
			Size:   60,
		},
	}, nil
}

func (clock *ClockWidget) Render(screen *ebiten.Image) {
	clock.RenderAt(screen, 0.0, 0.0)
}

func (clock *ClockWidget) RenderAt(screen *ebiten.Image, x float64, y float64) {
	clock.offScreen.Clear()

	x = utils.Clamp(x-float64(clock.Width)/2, 0, float64(screen.Bounds().Dx()))
	y = utils.Clamp(y-float64(clock.Height)/2, 0, float64(screen.Bounds().Dy()))

	radius := 195.0
	alpha := (math.Pi * 2.0) / 60.0
	offset := -math.Pi / 2
	currentTime := time.Now()
	for i := 1; i < 60; i++ {
		x := float64(clock.offScreen.Bounds().Dx()/2) + math.Cos(alpha*float64(i)+offset)*float64(radius)
		y := float64(clock.offScreen.Bounds().Dy()/2) + math.Sin(alpha*float64(i)+offset)*float64(radius)
		if currentTime.Second() > i {
			vector.DrawFilledCircle(clock.offScreen, float32(x), float32(y), 5, color.White, true)
		}
	}
	textW, textH := text.Measure(fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), clock.hourFont, 0.0)
	clockX := float64(clock.offScreen.Bounds().Dx()/2) - (textW / 2)
	clockY := float64(clock.offScreen.Bounds().Dy()/2) - (textH / 2)
	op := ebiten.DrawImageOptions{}
	op.GeoM.Translate(clockX, clockY)
	if currentTime.Second()%2 == 0 {
		text.Draw(clock.offScreen, fmt.Sprintf("%d:%02d", currentTime.Hour(), currentTime.Minute()), clock.hourFont, &text.DrawOptions{
			DrawImageOptions: op,
		})
	} else {
		text.Draw(clock.offScreen, fmt.Sprintf("%d %02d", currentTime.Hour(), currentTime.Minute()), clock.hourFont, &text.DrawOptions{
			DrawImageOptions: op,
		})
	}
	op.GeoM.Reset()
	op.GeoM.Translate(x, y)
	screen.DrawImage(clock.offScreen, &op)
}

package widgets

import "github.com/hajimehoshi/ebiten/v2"

type Widget struct {
	Name   string
	Height int
	Width  int
}

type Widgeter interface {
	Render(screen *ebiten.Image)
	RenderAt(screen *ebiten.Image, x float64, y float64)
}

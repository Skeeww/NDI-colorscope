package utils

import "github.com/hajimehoshi/ebiten/v2"

type Asset struct {
	Image   *ebiten.Image
	Options *ebiten.DrawImageOptions
}

func NewAssetFromPath(path string) (*Asset, error) {
	image, err := LoadImageAsset(path)
	if err != nil {
		return nil, err
	}

	return &Asset{
		Image:   image,
		Options: &ebiten.DrawImageOptions{},
	}, nil
}

func (a *Asset) SetPosition(x, y float64) {
	a.Options.GeoM.Reset()
	a.Options.GeoM.Translate(x, y)
}

func (a *Asset) Draw(screen *ebiten.Image) {
	screen.DrawImage(a.Image, a.Options)
}

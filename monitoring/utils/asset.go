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
	a.Options.GeoM.SetElement(0, 2, x)
	a.Options.GeoM.SetElement(1, 2, y)
}

func (a *Asset) Draw(screen *ebiten.Image) {
	screen.DrawImage(a.Image, a.Options)
}

func (a *Asset) SetScale(width, height float64) {
	size := a.Image.Bounds().Size()
	a.Options.GeoM.SetElement(0, 0, width/float64(size.X))
	a.Options.GeoM.SetElement(1, 1, height/float64(size.Y))
}

func (a *Asset) SetScaleFactor(factor float64) {
	a.Options.GeoM.SetElement(0, 0, a.Options.GeoM.Element(0, 0)*factor)
	a.Options.GeoM.SetElement(1, 1, a.Options.GeoM.Element(1, 1)*factor)
}

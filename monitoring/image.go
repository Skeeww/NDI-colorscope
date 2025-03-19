package main

import (
	"image"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

func LoadImageAsset(path string) (*ebiten.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}

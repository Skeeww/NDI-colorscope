package utils

import (
	"bytes"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func LoadImage(buffer []byte) (*ebiten.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(buffer))
	if err != nil {
		return nil, err
	}

	return ebiten.NewImageFromImage(img), nil
}

func LoadFont(buffer []byte) (*text.GoTextFaceSource, error) {
	face, err := text.NewGoTextFaceSource(bytes.NewReader(buffer))
	if err != nil {
		return nil, err
	}

	return face, nil
}

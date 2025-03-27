package scopes

import (
	"image/color"

	"enssat.tv/monitoring/libs/ndi"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	vectorScopeWidth  = 250
	vectorScopeHeight = 250
)

var l, u, v uint8
var x, y int

func GenerateVectorscope(frame *ndi.VideoFrame) *ebiten.Image {
	vectorScopeImage := ebiten.NewImage(vectorScopeWidth, vectorScopeHeight)
	iterations := int(frame.XRes * frame.YRes)

	for i := 0; i < iterations; i += 3 {
		l = (*frame.YUVFrame)[i]
		u = (*frame.YUVFrame)[i+1]
		v = (*frame.YUVFrame)[i+2]

		x = int(float32(u) / 255.0 * vectorScopeWidth)
		y = int(float32(v) / 255.0 * vectorScopeHeight)

		vectorScopeImage.Set(x, y, color.YCbCr{
			Y:  128,
			Cb: u,
			Cr: v,
		})
	}

	return vectorScopeImage
}

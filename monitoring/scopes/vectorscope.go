package scopes

import (
	"image"
	"image/color"

	"enssat.tv/monitoring/libs/ndi"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	vectoreScopeWidth = 250
	vectorScopeHeight = 250
)

type VectorscopeOptions struct {
	Downsampling int
}

func GenerateVectorscope(frame *ndi.VideoFrame, opts *VectorscopeOptions) *ebiten.Image {
	if opts == nil {
		opts = &VectorscopeOptions{
			Downsampling: 1,
		}
	}

	var _, u, v uint8
	var x, y int

	vectorScopeImage := ebiten.NewImageWithOptions(image.Rect(0, 0, vectoreScopeWidth, vectorScopeHeight), &ebiten.NewImageOptions{
		Unmanaged: true,
	})
	iterations := int(frame.XRes * frame.YRes)

	for i := 0; i < iterations; i += opts.Downsampling {
		_ = (*frame.YUVFrame)[i*3]
		u = (*frame.YUVFrame)[(i*3)+1]
		v = (*frame.YUVFrame)[(i*3)+2]

		x = int(float32(u) / 255.0 * vectoreScopeWidth)
		y = vectorScopeHeight - 1 - int(float32(v)/255.0*vectorScopeHeight)

		vectorScopeImage.Set(x, y, color.YCbCr{
			Y:  255,
			Cb: u,
			Cr: v,
		})
	}

	return vectorScopeImage
}

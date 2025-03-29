package scopes

import (
	"image"
	"image/color"

	"enssat.tv/monitoring/libs/ndi"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ColorBlue = iota
	ColorGreen
	ColorRed
	ColorAll
)

const (
	waveformWidth  = 450
	waveformHeight = 250
)

type WaveformOptions struct {
	Downsampling int
	Color        int
}

func GenerateWaveform(frame *ndi.VideoFrame, opts *WaveformOptions) *ebiten.Image {
	if opts == nil {
		opts = &WaveformOptions{
			Downsampling: 1,
			Color:        ColorAll,
		}
	}

	var l, u, v, r, g, b uint8
	var x, y int

	waveformImage := ebiten.NewImageWithOptions(image.Rect(0, 0, waveformWidth, waveformHeight), &ebiten.NewImageOptions{
		Unmanaged: true,
	})
	ratioW := float32(waveformWidth) / float32(frame.XRes)
	iterations := int(frame.XRes * frame.YRes)

	for i := 0; i < iterations; i += opts.Downsampling {
		l = (*frame.YUVFrame)[i*3]
		u = (*frame.YUVFrame)[(i*3)+1]
		v = (*frame.YUVFrame)[(i*3)+2]
		r = (*frame.Frame)[i*4]
		g = (*frame.Frame)[(i*4)+1]
		b = (*frame.Frame)[(i*4)+2]

		x = int(ratioW * float32(i%int(frame.XRes)))

		switch opts.Color {
		case ColorAll:
			y = int(waveformHeight - 1 - (float32(l) / 255 * waveformHeight))

			waveformImage.Set(x, y, color.YCbCr{
				Y:  l,
				Cb: u,
				Cr: v,
			})
			break
		case ColorRed:
			y = int(waveformHeight - 1 - (float32(r) / 255 * waveformHeight))

			waveformImage.Set(x, y, color.RGBA{
				R: r,
			})
			break
		case ColorGreen:
			y = int(waveformHeight - 1 - (float32(g) / 255 * waveformHeight))

			waveformImage.Set(x, y, color.RGBA{
				G: g,
			})
			break
		case ColorBlue:
			y = int(waveformHeight - 1 - (float32(b) / 255 * waveformHeight))

			waveformImage.Set(x, y, color.RGBA{
				B: b,
			})
			break
		}
	}

	return waveformImage
}

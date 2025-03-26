package ndi

import "unsafe"

type Macropixel struct {
	U0 uint8
	Y0 uint8
	V0 uint8
	Y1 uint8
}

const (
	BT709Wr = 0.2126
	BT709Wg = 0.7152
	BT709Wb = 0.0722
	Umax    = 0.436
	Vmax    = 0.615
)

func UYVYProgressiveToRGBAProgressive(pVideoFrame *NDIVideoFrameV2) *[]uint8 {
	frame := make([]uint8, pVideoFrame.XRes*pVideoFrame.YRes*4)
	pBlock := unsafe.Pointer(pVideoFrame.Pdata)
	var macropixelBuffer *Macropixel
	for y := 0; y < int(pVideoFrame.YRes); y++ {
		for x := 0; x < int(pVideoFrame.LineStride)/2; x += 2 {
			macropixelBuffer = (*Macropixel)(pBlock)
			r, g, b := YUV2RGB(macropixelBuffer.Y0, macropixelBuffer.U0, macropixelBuffer.V0)
			idx := y*int(pVideoFrame.LineStride)/2 + x
			// First pixel
			frame[idx*4] = r
			frame[idx*4+1] = g
			frame[idx*4+2] = b
			frame[idx*4+3] = 255
			// Second pixel
			r, g, b = YUV2RGB(macropixelBuffer.Y1, macropixelBuffer.U0, macropixelBuffer.V0)
			frame[(idx+1)*4] = r
			frame[(idx+1)*4+1] = g
			frame[(idx+1)*4+2] = b
			frame[(idx+1)*4+3] = 255
			pBlock = unsafe.Add(pBlock, unsafe.Sizeof(Macropixel{}))
		}
	}
	return &frame
}

func YUV2RGB(y, u, v uint8) (r, g, b uint8) {
	Y, U, V := float32(y), (float32(u)-128)/(255.0*Umax), (float32(v)-128)/(255.0*Vmax)
	R, G, B := Y+V*(1.0-BT709Wr)/Vmax,
		Y-U*(1.0-BT709Wb)/(Umax*BT709Wg)-V*(1.0-BT709Wr)/(Vmax*BT709Wg),
		Y+U*(1.0-BT709Wb)/Umax
	return uint8(R), uint8(G), uint8(B)
}

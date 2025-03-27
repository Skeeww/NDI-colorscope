package ndi

import (
	"image/color"
	"unsafe"
)

type Macropixel struct {
	U0 uint8
	Y0 uint8
	V0 uint8
	Y1 uint8
}

func UYVYProgressiveToRGBA(pVideoFrame *NDIVideoFrameV2) *[]uint8 {
	frame := make([]uint8, pVideoFrame.XRes*pVideoFrame.YRes*4)
	pBlock := unsafe.Pointer(pVideoFrame.Pdata)
	var macropixelBuffer *Macropixel
	for y := 0; y < int(pVideoFrame.YRes); y++ {
		for x := 0; x < int(pVideoFrame.LineStride)/2; x += 2 {
			macropixelBuffer = (*Macropixel)(pBlock)
			r, g, b := color.YCbCrToRGB(macropixelBuffer.Y0, macropixelBuffer.U0, macropixelBuffer.V0)
			idx := y*int(pVideoFrame.LineStride)/2 + x
			// First pixel
			frame[idx*4] = r
			frame[idx*4+1] = g
			frame[idx*4+2] = b
			frame[idx*4+3] = 255
			// Second pixel
			r, g, b = color.YCbCrToRGB(macropixelBuffer.Y1, macropixelBuffer.U0, macropixelBuffer.V0)
			frame[(idx+1)*4] = r
			frame[(idx+1)*4+1] = g
			frame[(idx+1)*4+2] = b
			frame[(idx+1)*4+3] = 255
			pBlock = unsafe.Add(pBlock, unsafe.Sizeof(Macropixel{}))
		}
	}
	return &frame
}

func UYVYProgressive(pVideoFrame *NDIVideoFrameV2) *[]uint8 {
	frame := make([]uint8, pVideoFrame.XRes*pVideoFrame.YRes*3)
	pBlock := unsafe.Pointer(pVideoFrame.Pdata)
	var macropixelBuffer *Macropixel
	for y := 0; y < int(pVideoFrame.YRes); y++ {
		for x := 0; x < int(pVideoFrame.LineStride)/2; x += 2 {
			macropixelBuffer = (*Macropixel)(pBlock)
			idx := y*int(pVideoFrame.LineStride)/2 + x

			// First pixel
			frame[idx*3] = macropixelBuffer.Y0
			frame[idx*3+1] = macropixelBuffer.U0
			frame[idx*3+2] = macropixelBuffer.V0

			// Second pixel
			frame[(idx+1)*3] = macropixelBuffer.Y1
			frame[(idx+1)*3+1] = macropixelBuffer.U0
			frame[(idx+1)*3+2] = macropixelBuffer.V0
			pBlock = unsafe.Add(pBlock, unsafe.Sizeof(Macropixel{}))
		}
	}
	return &frame
}

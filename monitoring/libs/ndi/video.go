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
	var lineLength = int(pVideoFrame.LineStride) / 2
	var macropixelBuffer *Macropixel
	var r, g, b uint8
	var idx int

	frame := make([]uint8, (pVideoFrame.YRes*(pVideoFrame.LineStride)/2)*4)
	pBlock := unsafe.Pointer(pVideoFrame.Pdata)

	for y := range int(pVideoFrame.YRes) {
		for x := 0; x < lineLength; x += 2 {
			macropixelBuffer = (*Macropixel)(pBlock)
			// TODO: Replace this function by a pixel shader to improve performance
			r, g, b = color.YCbCrToRGB(macropixelBuffer.Y0, macropixelBuffer.U0, macropixelBuffer.V0)
			idx = y*lineLength + x

			// First pixel
			frame[idx*4] = r
			frame[idx*4+1] = g
			frame[idx*4+2] = b
			frame[idx*4+3] = 255

			// Second pixel
			// TODO: Replace this function by a pixel shader to improve performance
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
	var lineLength = int(pVideoFrame.LineStride) / 2
	var macropixelBuffer *Macropixel
	var idx int

	frame := make([]uint8, pVideoFrame.XRes*pVideoFrame.YRes*3)
	pBlock := unsafe.Pointer(pVideoFrame.Pdata)

	for y := range int(pVideoFrame.YRes) {
		for x := 0; x < lineLength; x += 2 {
			macropixelBuffer = (*Macropixel)(pBlock)
			idx = y*int(pVideoFrame.LineStride)/2 + x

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

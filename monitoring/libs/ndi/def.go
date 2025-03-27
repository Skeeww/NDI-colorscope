package ndi

import (
	"fmt"
	"unsafe"

	"enssat.tv/monitoring/utils"
)

const (
	RecvBandwidthMetadataOnly int32 = -10
	RecvBandwidthAudioOnly    int32 = 10
	RecvBandwidthLowest       int32 = 0
	RecvBandwidthHighest      int32 = 100

	RecvColorFormatBgrxBgra        int32 = 0
	RecvColorFormatUyvyBgra        int32 = 1
	RecvColorFormatRgbxRgba        int32 = 2
	RecvColorFormatUyvyRgba        int32 = 3
	RecvColorFormatFastest         int32 = 100
	RecvColorFormatBest            int32 = 101
	RecvColorFormatBgrxBgraFlipped int32 = 1000 + RecvColorFormatBgrxBgra

	FrameFormatTypeProgressive int32 = 1
	FrameFormatTypeInterleaved int32 = 0
	FrameFormatTypeField0      int32 = 2
	FrameFormatTypeField1      int32 = 3

	FrameTypeNone         int32 = 0
	FrameTypeVideo        int32 = 1
	FrameTypeAudio        int32 = 2
	FrameTypeMetadata     int32 = 3
	FrameTypeError        int32 = 4
	FrameTypeStatusChange int32 = 100
)

var (
	FourCCTypeUyvy = FourCC('U', 'Y', 'V', 'Y')
	FourCCTypeUyva = FourCC('U', 'Y', 'V', 'A')
	FourCCTypeP216 = FourCC('P', '2', '1', '6')
	FourCCTypePa16 = FourCC('P', 'A', '1', '6')
	FourCCTypeYv12 = FourCC('Y', 'V', '1', '2')
	FourCCTypeI420 = FourCC('I', '4', '2', '0')
	FourCCTypeNv12 = FourCC('N', 'V', '1', '2')
	FourCCTypeBgra = FourCC('B', 'G', 'R', 'A')
	FourCCTypeBgrx = FourCC('B', 'G', 'R', 'X')
	FourCCTypeRgba = FourCC('R', 'G', 'B', 'A')
	FourCCTypeRgbx = FourCC('R', 'G', 'B', 'X')
)

var (
	NDILibInitialize func() bool
	NDILibDestroy    func()
	NDILibVersion    func() *byte

	NDILibFindCreateV2          func() uintptr
	NDILibFindWaitForSources    func(pInstance uintptr, timeoutInMs uint32) (hasChanged bool)
	NDILibFindGetCurrentSources func(pInstance uintptr, pNoSources *uint32) (pSource uintptr)

	NDILibRecvCreateV3    func(pCreateSettings uintptr) uintptr
	NDILibRecvCaptureV3   func(pInstance uintptr, pVideoData *NDIVideoFrameV2, pAudioData *uintptr, pMetadata *uintptr, timeoutInMs uint32) int32
	NDILibRecvFreeVideoV2 func(pInstance uintptr, pVideoData *NDIVideoFrameV2)
)

type NDISource struct {
	Name *byte
	Url  *byte
}

type NDIRecvCreateV3 struct {
	Source           NDISource
	ColorFormat      int32
	Bandwidth        int32
	AllowVideoFields bool
	Name             *byte
}

type NDIRecvPerformance struct {
	VideoFrames    int64
	AudioFrames    int64
	MetadataFrames int64
}

type NDIRecvQueue struct {
	VideoFrames    int
	AudioFrames    int
	MetadataFrames int
}

type NDIVideoFrameV2 struct {
	XRes, YRes             int32
	FourCC                 uint32
	FrameRateN, FrameRateD int32
	AspectRatio            float32
	FrameFormat            int32
	Timecode               int64
	Pdata                  uintptr
	LineStride             int32
	DataSize               int32
	Pmetadata              *byte
	Timestamp              int64
}

type VideoFrame struct {
	*NDIVideoFrameV2
	Frame    *[]uint8
	YUVFrame *[]uint8
}

func (s *NDISource) GetName() string {
	return utils.CStringToGo(uintptr(unsafe.Pointer(s.Name)))
}

func (s *NDISource) ToString() string {
	name := s.GetName()
	url := utils.CStringToGo(uintptr(unsafe.Pointer(s.Url)))
	return fmt.Sprintf("{name: %s, url: %s}", name, url)
}

func (frame *NDIVideoFrameV2) ToString() string {
	ch0, ch1, ch2, ch3 := FourCCToString(frame.FourCC)
	fourCC := string(ch0) + string(ch1) + string(ch2) + string(ch3)
	return fmt.Sprintf("{timecode: %d, timestamp: %d, line stride: %d, data size: %d, x: %d, y: %d, fourCC: %s, framerate: %d, aspectratio: %f, format: %d}", frame.Timecode, frame.Timestamp, frame.LineStride, frame.DataSize, frame.XRes, frame.YRes, fourCC, frame.FrameRateN/frame.FrameRateD, frame.AspectRatio, frame.FrameFormat)
}

func FourCC(ch0, ch1, ch2, ch3 rune) uint32 {
	return uint32(uint8(ch0)) |
		(uint32(uint8(ch1)) << 8) |
		(uint32(uint8(ch2)) << 16) |
		(uint32(uint8(ch3)) << 24)
}

func FourCCToString(fourCC uint32) (ch0, ch1, ch2, ch3 rune) {
	return rune(uint8(fourCC)),
		rune(uint8(fourCC >> 8)),
		rune(uint8(fourCC >> 16)),
		rune(uint8(fourCC >> 24))
}

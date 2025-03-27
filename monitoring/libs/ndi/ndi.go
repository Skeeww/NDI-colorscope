//go:build darwin || freebsd || linux || netbsd || windows

package ndi

import (
	"errors"
	"fmt"
	"log"
	"os"
	"unsafe"

	"enssat.tv/monitoring/utils"
	"github.com/ebitengine/purego"
)

var logger log.Logger = *log.New(os.Stdout, "NDI", log.Default().Flags())
var ndiFindInstance uintptr
var sources = make([]*NDISource, 0)

func LoadNDI() (uintptr, error) {
	ndiHandler, err := GetNDILibraryHandler()
	if err != nil {
		return 0, err
	}

	logger.Println("libndi.so found")

	purego.RegisterLibFunc(&NDILibInitialize, ndiHandler, "NDIlib_initialize")
	logger.Println("registred function NDIlib_initialize()")
	purego.RegisterLibFunc(&NDILibDestroy, ndiHandler, "NDIlib_destroy")
	logger.Println("registred function NDIlib_destroy()")
	purego.RegisterLibFunc(&NDILibVersion, ndiHandler, "NDIlib_version")

	logger.Println("registred function NDIlib_version()")
	purego.RegisterLibFunc(&NDILibFindCreateV2, ndiHandler, "NDIlib_find_create_v2")
	logger.Println("registred function NDIlib_find_create_v2()")
	purego.RegisterLibFunc(&NDILibFindWaitForSources, ndiHandler, "NDIlib_find_wait_for_sources")
	logger.Println("registred function NDIlib_find_wait_for_sources()")
	purego.RegisterLibFunc(&NDILibFindGetCurrentSources, ndiHandler, "NDIlib_find_get_current_sources")
	logger.Println("registred function NDIlib_find_get_current_sources()")

	purego.RegisterLibFunc(&NDILibRecvCreateV3, ndiHandler, "NDIlib_recv_create_v3")
	logger.Println("registred function NDIlib_recv_create_v3()")
	purego.RegisterLibFunc(&NDILibRecvCaptureV3, ndiHandler, "NDIlib_recv_capture_v3")
	logger.Println("registred function NDIlib_recv_capture_v3()")
	purego.RegisterLibFunc(&NDILibRecvFreeVideoV2, ndiHandler, "NDIlib_recv_free_video_v2")
	logger.Println("registred function NDIlib_recv_free_video_v2()")

	if !NDILibInitialize() {
		return 0, errors.New("NDIlib failed to initialize")
	}

	pVersion := NDILibVersion()
	version := utils.CStringToGo(uintptr(unsafe.Pointer(pVersion)))
	logger.Println("NDIlib version", version)

	ndiFindInstance = NDILibFindCreateV2()

	logger.Println("NDI library loaded")
	return ndiHandler, nil
}

func ListSources(timeout uint32) ([]*NDISource, error) {
	if ndiFindInstance == 0 {
		return nil, errors.New("ndi library has not been initialized, make sure you have called LoadNDI() before")
	}

	if !NDILibFindWaitForSources(ndiFindInstance, timeout) {
		logger.Println("no new sources found")
		return sources, nil
	}

	var nbNDISources uint32 = 0
	pFirstNDISource := NDILibFindGetCurrentSources(ndiFindInstance, &nbNDISources)
	logger.Println("found", nbNDISources, "sources")

	pointer := *(*unsafe.Pointer)(unsafe.Pointer(&pFirstNDISource))
	if len(sources) < int(nbNDISources) {
		sources = make([]*NDISource, 0)
		for range int(nbNDISources) {
			sources = append(sources, (*NDISource)(pointer))
			pointer = unsafe.Add(pointer, unsafe.Sizeof(NDISource{}))
		}
	}

	return sources, nil
}

func RecvSource(source NDISource) (frameChannel chan *VideoFrame, err error) {
	if ndiFindInstance == 0 {
		return nil, errors.New("ndi library has not been initialized, make sure you have called LoadNDI() before")
	}

	ndiRecvCreateSettings := &NDIRecvCreateV3{
		Source:           source,
		ColorFormat:      RecvColorFormatFastest,
		Bandwidth:        RecvBandwidthHighest,
		AllowVideoFields: true,
		Name:             nil,
	}

	pReceiver := NDILibRecvCreateV3(uintptr(unsafe.Pointer(ndiRecvCreateSettings)))
	pVideoData := new(NDIVideoFrameV2)
	bufferChannel := make(chan *VideoFrame, 20)

	go func() {
		for {
			// Get a whole frame
			frameType := NDILibRecvCaptureV3(pReceiver, pVideoData, nil, nil, 1000)
			if frameType != FrameTypeVideo || pVideoData.LineStride == 0 || pVideoData.FourCC != FourCCTypeUyvy {
				fmt.Println(frameType)
				continue
			}
			frame := UYVYProgressiveToRGBA(pVideoData)
			yuvFrame := UYVYProgressive(pVideoData)
			NDILibRecvFreeVideoV2(pReceiver, pVideoData)
			bufferChannel <- &VideoFrame{
				NDIVideoFrameV2: pVideoData,
				Frame:           frame,
				YUVFrame:        yuvFrame,
			}
		}
	}()

	return bufferChannel, nil
}

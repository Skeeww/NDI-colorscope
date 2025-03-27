//go:build darwin || freebsd || linux || netbsd || windows

package ndi

import (
	"errors"
	"fmt"
	"log"
	"os"
	"runtime"
	"unsafe"

	"enssat.tv/monitoring/utils"
	"github.com/ebitengine/purego"
)

var logger log.Logger = *log.New(os.Stdout, "NDI", log.Default().Flags())
var ndiFindInstance uintptr

func LoadNDI() (uintptr, error) {
	var ndiHandler uintptr

	switch runtime.GOOS {
	case "linux":
		handler, err := purego.Dlopen("/usr/lib/libndi.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return 0, err
		}
		ndiHandler = handler
	case "windows":
		panic("windows is not currently supported!")
		// handler, err := windows.NewLazyDLL()
		// if err != nil {
		// 	return 0, err
		// }
		// ndiHandler = uintptr(handler)
		// break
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

func UnloadNDI(ndiHandler uintptr) error {
	if ndiHandler == 0 {
		return errors.New("ndi library has not been initialized, make sure you have called LoadNDI() before")
	}

	if ndiFindInstance != 0 {
		// TODO: Call unload ndi find instance method
	}

	// TODO: Call ndi unload method
	NDILibDestroy()

	if err := purego.Dlclose(ndiHandler); err != nil {
		return err
	}

	logger.Println("NDI library unloaded")

	return nil
}

func ListSources(timeout uint32) ([]*NDISource, error) {
	if ndiFindInstance == 0 {
		return nil, errors.New("ndi library has not been initialized, make sure you have called LoadNDI() before")
	}

	if !NDILibFindWaitForSources(ndiFindInstance, timeout) {
		logger.Println("no new sources found")
		return nil, nil
	}

	var nbNDISources uint32 = 0
	pFirstNDISource := NDILibFindGetCurrentSources(ndiFindInstance, &nbNDISources)
	logger.Println("found", nbNDISources, "sources")

	sources := make([]*NDISource, nbNDISources)
	pointer := *(*unsafe.Pointer)(unsafe.Pointer(&pFirstNDISource))
	for i := range sources {
		sources[i] = (*NDISource)(pointer)
		fmt.Println("source pointer", pointer)
		fmt.Println("source struct pointer", unsafe.Pointer(sources[i]))
		pointer = unsafe.Add(pointer, unsafe.Sizeof(NDISource{}))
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

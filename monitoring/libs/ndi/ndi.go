package ndi

import (
	"errors"
	"log"
	"os"
	"unsafe"

	"github.com/ebitengine/purego"
)

var logger log.Logger = *log.New(os.Stdout, "NDI", log.Default().Flags())
var ndiFindInstance uintptr

func LoadNDI() (uintptr, error) {
	ndiHandler, err := purego.Dlopen("/mnt/NDI/NDI_SDK/lib/x86_64-linux-gnu/libndi.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, err
	}
	logger.Println("NDI library loaded")

	purego.RegisterLibFunc(&NDILibInitialize, ndiHandler, "NDIlib_initialize")
	logger.Println("registred function NDIlib_initialize()")
	purego.RegisterLibFunc(&NDILibFindCreateV2, ndiHandler, "NDIlib_find_create_v2")
	logger.Println("registred function NDIlib_find_create_v2()")
	purego.RegisterLibFunc(&NDILibFindWaitForSources, ndiHandler, "NDIlib_find_wait_for_sources")
	logger.Println("registred function NDIlib_find_wait_for_sources()")
	purego.RegisterLibFunc(&NDILibFindGetCurrentSources, ndiHandler, "NDIlib_find_get_current_sources")
	logger.Println("registred function NDIlib_find_get_current_sources()")

	NDILibInitialize()

	ndiFindInstance = NDILibFindCreateV2()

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
		pointer = unsafe.Add(pointer, unsafe.Sizeof(NDISource{}))
	}

	return sources, nil
}

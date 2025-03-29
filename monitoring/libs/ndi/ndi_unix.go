//go:build darwin || freebsd || linux || netbsd

package ndi

import (
	"errors"

	"github.com/ebitengine/purego"
)

func GetNDILibraryHandler() (handler uintptr, err error) {
	return purego.Dlopen("/usr/local/lib/libndi.so", purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func UnloadNDI(ndiHandler uintptr) error {
	if ndiHandler == 0 {
		return errors.New("ndi library has not been initialized, make sure you have called LoadNDI() before")
	}

	if ndiFindInstance != 0 {
		// TODO: Call unload ndi find instance method
	}

	// Call ndi unload method
	NDILibDestroy()

	if err := purego.Dlclose(ndiHandler); err != nil {
		return err
	}

	logger.Println("NDI library unloaded")

	return nil
}

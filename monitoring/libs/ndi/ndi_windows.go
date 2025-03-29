package ndi

import (
	"errors"

	"golang.org/x/sys/windows"
)

func GetNDILibraryHandler() (handler uintptr, err error) {
	dll := windows.NewLazyDLL("C:\\Program Files\\NDI\\NDI 6 Tools\\Runtime\\Processing.NDI.Lib.x64.dll")
	if err := dll.Load(); err != nil {
		dll = windows.NewLazyDLL("C:\\Program Files\\NDI\\NDI 6 Runtime\\v6\\Processing.NDI.Lib.x64.dll")
		if err := dll.Load(); err != nil {
			return 0, err
		}
	}
	return dll.Handle(), nil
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

	logger.Println("NDI library unloaded")

	return nil
}

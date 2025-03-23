package ndi

import (
	"fmt"
	"unsafe"

	"enssat.tv/monitoring/utils"
)

var (
	NDILibInitialize            func()
	NDILibFindCreateV2          func() uintptr
	NDILibFindWaitForSources    func(pInstance uintptr, timeoutInMs uint32) (hasChanged bool)
	NDILibFindGetCurrentSources func(pInstance uintptr, pNoSources *uint32) (pSource uintptr)
)

type NDISource struct {
	Name *byte
	Url  *byte
}

func (s *NDISource) ToString() string {
	name := utils.CStringToGo(uintptr(unsafe.Pointer(s.Name)))
	url := utils.CStringToGo(uintptr(unsafe.Pointer(s.Url)))
	return fmt.Sprintf("{name: %s, url: %s}", name, url)
}

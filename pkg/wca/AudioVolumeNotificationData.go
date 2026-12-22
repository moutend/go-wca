package wca

import (
	"unsafe"

	"github.com/go-ole/go-ole"
)

type AudioVolumeNotificationData struct {
	GuidEventContext ole.GUID
	BMuted           int32
	FMasterVolume    float32
	NChannels        uint32
	afChannelVolumes float32
}

func (d *AudioVolumeNotificationData) GetChannelVolumes() []float32 {
	if d.NChannels == 0 {
		return nil
	}

	// NOTE: can be replaced with unsafe.Slice in modern versions of golang
	volumes := make([]float32, d.NChannels)
	base := uintptr(unsafe.Pointer(&d.afChannelVolumes))

	for i := range volumes {
		ptr := unsafe.Pointer(base + uintptr(i)*unsafe.Sizeof(float32(0)))
		volumes[i] = *(*float32)(ptr)
	}

	return volumes
}

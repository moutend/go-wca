package wca

import (
	"github.com/go-ole/go-ole"
)

type IAudioEndpointVolumeCallbackCallback struct {
	OnNotify func(pNotify *AudioVolumeNotificationData) error
}

type IAudioEndpointVolumeCallback struct {
	vTable   *IAudioEndpointVolumeCallbackVtbl
	refCount int
	callback IAudioEndpointVolumeCallbackCallback
}

type IAudioEndpointVolumeCallbackVtbl struct {
	ole.IUnknownVtbl

	OnNotify uintptr
}

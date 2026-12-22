//go:build windows
// +build windows

package wca

import (
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
)

func aevcQueryInterface(this uintptr, riid *ole.GUID, ppInterface *uintptr) int64 {
	*ppInterface = 0

	if ole.IsEqualGUID(riid, ole.IID_IUnknown) ||
		ole.IsEqualGUID(riid, IID_IAudioEndpointVolumeCallback) {
		aevcAddRef(this)
		*ppInterface = this

		return ole.S_OK
	}

	return ole.E_NOINTERFACE
}

func aevcAddRef(this uintptr) int64 {
	aevc := (*IAudioEndpointVolumeCallback)(unsafe.Pointer(this))
	aevc.refCount++
	return int64(aevc.refCount)
}

func aevcRelease(this uintptr) int64 {
	aevc := (*IAudioEndpointVolumeCallback)(unsafe.Pointer(this))
	aevc.refCount--
	return int64(aevc.refCount)
}

func aevcOnNotify(this uintptr, avnd uintptr) int64 {
	if avnd == 0 {
		return ole.E_POINTER
	}

	aevc := (*IAudioEndpointVolumeCallback)(unsafe.Pointer(this))

	if aevc.callback.OnNotify == nil {
		return ole.S_OK
	}

	err := aevc.callback.OnNotify((*AudioVolumeNotificationData)(unsafe.Pointer(avnd)))
	if err != nil {
		return ole.E_FAIL
	}

	return ole.S_OK
}

func NewAudioEndpointVolumeCallback(callback IAudioEndpointVolumeCallbackCallback) *IAudioEndpointVolumeCallback {
	vTable := &IAudioEndpointVolumeCallbackVtbl{}

	// IUnknown methods
	vTable.QueryInterface = syscall.NewCallback(aevcQueryInterface)
	vTable.AddRef = syscall.NewCallback(aevcAddRef)
	vTable.Release = syscall.NewCallback(aevcRelease)

	// IAudioEndpointVolumeCallback methods
	vTable.OnNotify = syscall.NewCallback(aevcOnNotify)

	aevc := &IAudioEndpointVolumeCallback{}

	aevc.vTable = vTable
	aevc.callback = callback

	return aevc
}

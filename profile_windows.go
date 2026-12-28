package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// netlistmgr.h 的双接口都以 IDispatch 开头。只读取所选网卡的网络 ID 和类别，
// 不保存 Wi-Fi 名称。同一网段并不意味着同一个家庭网络。
type networkCOM struct{ methods *[19]uintptr }

func (c *networkCOM) release() {
	syscall.SyscallN(c.methods[2], uintptr(unsafe.Pointer(c)))
}
func (c *networkCOM) get(slot int, out unsafe.Pointer) bool {
	hr, _, _ := syscall.SyscallN(c.methods[slot], uintptr(unsafe.Pointer(c)), uintptr(out))
	return int32(hr) == 0
}

func readProfile(index int) (string, int32, string) {
	var luid uint64
	var adapter windows.GUID
	ip := windows.NewLazySystemDLL("iphlpapi.dll")
	if rc, _, _ := ip.NewProc("ConvertInterfaceIndexToLuid").Call(uintptr(index), uintptr(unsafe.Pointer(&luid))); rc != 0 {
		return "", -1, ""
	}
	if rc, _, _ := ip.NewProc("ConvertInterfaceLuidToGuid").Call(uintptr(unsafe.Pointer(&luid)), uintptr(unsafe.Pointer(&adapter))); rc != 0 {
		return "", -1, ""
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) < 0 {
		return "", -1, ""
	}
	defer win.CoUninitialize()
	cls, _ := windows.GUIDFromString("{DCB00C01-570F-4A9B-8D69-199FDBA5723B}")
	iid, _ := windows.GUIDFromString("{DCB00000-570F-4A9B-8D69-199FDBA5723B}")
	var manager, connections *networkCOM
	hr, _, _ := windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&manager)))
	if int32(hr) != 0 || manager == nil {
		return "", -1, ""
	}
	defer manager.release()
	if !manager.get(9, unsafe.Pointer(&connections)) {
		return "", -1, ""
	} // GetNetworkConnections
	defer connections.release()
	for {
		var conn, network *networkCOM
		var fetched uint32
		hr, _, _ := syscall.SyscallN(connections.methods[8], uintptr(unsafe.Pointer(connections)), 1, uintptr(unsafe.Pointer(&conn)), uintptr(unsafe.Pointer(&fetched)))
		if int32(hr) != 0 || fetched != 1 {
			return "", -1, ""
		}
		var id windows.GUID
		var connected int16
		if !conn.get(12, unsafe.Pointer(&id)) || id != adapter || !conn.get(9, unsafe.Pointer(&connected)) || connected == 0 {
			conn.release()
			continue
		}
		defer conn.release()
		if !conn.get(7, unsafe.Pointer(&network)) {
			return "", -1, ""
		}
		defer network.release()
		var category int32
		if !network.get(11, unsafe.Pointer(&id)) || id == (windows.GUID{}) || !network.get(18, unsafe.Pointer(&category)) {
			return "", -1, ""
		}
		var name *uint16
		if network.get(7, unsafe.Pointer(&name)) && name != nil {
			defer win.SysFreeString(name)
			return id.String(), category, windows.UTF16PtrToString(name)
		}
		return id.String(), category, ""
	}
}

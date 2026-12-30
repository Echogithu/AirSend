package main

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

var (
	shellDLL     = windows.NewLazySystemDLL("shell32.dll")
	parseItem    = shellDLL.NewProc("SHParseDisplayName")
	selectItem   = shellDLL.NewProc("SHOpenFolderAndSelectItems")
	restoreAsync = windows.NewLazySystemDLL("user32.dll").NewProc("ShowWindowAsync")
	errInbox     = errors.New("收件夹打不开")
	errMissing   = errors.New("文件已移动或删除，请打开收件夹查看")
)

// 只允许定位当前收件夹里本次收到的文件。调用资源管理器时不占用传输锁。
func (b *bridge) showInbox(w http.ResponseWriter, name string) {
	b.Lock()
	dir, recent, stopping := b.inbox(), b.recent, b.stopping
	b.Unlock()
	if stopping {
		fail(w, 409, "轻送正在更新，请稍后再试")
		return
	}
	if name != "" && !recentFile(recent, name) {
		fail(w, 404, errMissing.Error())
		return
	}
	front, err := revealInbox(dir, name)
	if err != nil {
		fail(w, 500, err.Error())
		return
	}
	reply(w, 200, object{"ok": true, "foreground": front, "inbox": dir})
}

func recentFile(recent []fileReceipt, name string) bool {
	if !filepath.IsLocal(name) || filepath.Base(name) != name || name == "." || strings.ContainsAny(name, ":/\\\x00") {
		return false
	}
	for _, f := range recent {
		if f.Name == name {
			return true
		}
	}
	return false
}

func revealInbox(dir, name string) (bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) < 0 {
		return false, errInbox
	}
	defer win.CoUninitialize()
	start := win.GetForegroundWindow()
	shell := explorerWindows()
	if shell != nil {
		defer syscall.SyscallN(shell.vtbl.Release, uintptr(unsafe.Pointer(shell)))
	}
	if name == "" {
		if os.MkdirAll(dir, 0700) != nil {
			return false, errInbox
		}
		if h := shell.find(dir); h != 0 {
			return activateInbox(h, start), nil
		}
		if !openLocal(dir) {
			return false, errInbox
		}
	} else {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			return false, errMissing
		}
		// 传绝对 PIDL 并指定 0 个子项，只在父目录中选中，绝不执行收到的文件。
		var item uintptr
		hr, _, _ := parseItem.Call(uintptr(unsafe.Pointer(wide(path))), 0, uintptr(unsafe.Pointer(&item)), 0, 0)
		if int32(hr) < 0 || item == 0 {
			return false, errMissing
		}
		defer win.CoTaskMemFree(item)
		hr, _, _ = selectItem.Call(item, 0, 0, 0)
		if int32(hr) < 0 {
			return false, errors.New("无法选中文件，请打开收件夹查看")
		}
	}
	if shell != nil {
		for range 6 {
			time.Sleep(90 * time.Millisecond)
			if h := shell.find(dir); h != 0 {
				return activateInbox(h, start), nil
			}
		}
	}
	return false, nil
}

func activateInbox(h, start win.HWND) bool {
	current := win.GetForegroundWindow()
	if current == h {
		return true
	}
	// 等待期间用户切到了其他窗口时不打扰。Windows 拒绝前置时由网页提示任务栏入口。
	if current != start {
		return false
	}
	if win.IsIconic(h) {
		restoreAsync.Call(uintptr(h), win.SW_RESTORE)
	}
	win.SetForegroundWindow(h)
	return win.GetForegroundWindow() == h
}

// IShellWindows 继承 IDispatch。按完整本地路径匹配，避免误激活同名文件夹。
type shellCollection struct {
	vtbl *struct {
		win.IDispatchVtbl
		Count, Item uintptr
	}
}

func explorerWindows() *shellCollection {
	clsid := win.CLSID{Data1: 0x9ba05972, Data2: 0xf6a8, Data3: 0x11cf, Data4: [8]byte{0xa4, 0x42, 0, 0xa0, 0xc9, 0x0a, 0x8f, 0x39}}
	iid := win.IID{Data1: 0x85cb6900, Data2: 0x4d95, Data3: 0x11cf, Data4: [8]byte{0x96, 0x0c, 0, 0x80, 0xc7, 0xf4, 0xee, 0x85}}
	var p unsafe.Pointer
	if int32(win.CoCreateInstance(&clsid, nil, win.CLSCTX_LOCAL_SERVER, &iid, &p)) < 0 {
		return nil
	}
	return (*shellCollection)(p)
}
func (s *shellCollection) find(dir string) win.HWND {
	if s == nil {
		return 0
	}
	var n int32
	hr, _, _ := syscall.SyscallN(s.vtbl.Count, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&n)))
	if int32(hr) < 0 {
		return 0
	}
	for i := int32(0); i < n; i++ {
		// Windows x64 采用间接方式传递 24 字节的 VARIANT。
		var index win.VARIANT
		index.SetLong(i)
		var dispatch *win.IDispatch
		hr, _, _ = syscall.SyscallN(s.vtbl.Item, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(&index)), uintptr(unsafe.Pointer(&dispatch)))
		if int32(hr) < 0 || dispatch == nil {
			continue
		}
		h := matchingWindow(dispatch, dir)
		syscall.SyscallN(dispatch.LpVtbl.Release, uintptr(unsafe.Pointer(dispatch)))
		if h != 0 {
			return h
		}
	}
	return 0
}

func matchingWindow(d *win.IDispatch, dir string) win.HWND {
	var p unsafe.Pointer
	hr, _, _ := syscall.SyscallN(d.LpVtbl.QueryInterface, uintptr(unsafe.Pointer(d)), uintptr(unsafe.Pointer(&win.IID_IWebBrowser2)), uintptr(unsafe.Pointer(&p)))
	if int32(hr) < 0 || p == nil {
		return 0
	}
	wb := (*win.IWebBrowser2)(p)
	defer wb.Release()
	var raw *uint16
	if int32(wb.Get_LocationURL(&raw)) < 0 || raw == nil {
		return 0
	}
	defer win.SysFreeString(raw)
	if !sameFolder(windows.UTF16PtrToString(raw), dir) {
		return 0
	}
	var h win.HWND
	hr, _, _ = syscall.SyscallN(wb.LpVtbl.Get_HWND, uintptr(p), uintptr(unsafe.Pointer(&h)))
	if int32(hr) < 0 || h == 0 || class(h) != "cabinetwclass" {
		return 0
	}
	return h
}
func sameFolder(raw, dir string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "file" || u.Host != "" {
		return false
	}
	path := filepath.FromSlash(strings.TrimPrefix(u.Path, "/"))
	return filepath.IsAbs(path) && strings.EqualFold(filepath.Clean(path), filepath.Clean(dir))
}

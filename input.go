package main

import (
	"errors"
	"fmt"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"
)

var errUncertain = errors.New("请核对电脑")
var user = windows.NewLazySystemDLL("user32.dll")
var enum = user.NewProc("EnumClipboardFormats")
var sequence = user.NewProc("GetClipboardSequenceNumber")
var globalSize = windows.NewLazySystemDLL("kernel32.dll").NewProc("GlobalSize")
var gui = user.NewProc("GetGUIThreadInfo")
var keyState = user.NewProc("GetAsyncKeyState")
var regFmt = user.NewProc("RegisterClipboardFormatW")

func wide(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

type Target struct {
	window win.HWND
	pid    uint32
	Name   string
}

func foreground() Target {
	t := Target{window: win.GetForegroundWindow()}
	if t.window == 0 {
		return t
	}
	win.GetWindowThreadProcessId(t.window, &t.pid)
	h, e := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, t.pid)
	if e != nil {
		return t
	}
	defer windows.CloseHandle(h)
	var b [1024]uint16
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(h, 0, &b[0], &n) == nil {
		t.Name = strings.TrimSuffix(filepath.Base(windows.UTF16ToString(b[:])), ".exe")
	}
	return t
}
func class(w win.HWND) string {
	var b [256]uint16
	win.GetClassName(w, &b[0], len(b))
	return strings.ToLower(windows.UTF16ToString(b[:]))
}
func ready(t Target) (win.HWND, error) {
	if t.window == 0 || t.Name == "" || foreground() != t {
		return 0, errors.New("前台窗口已变化，请回到目标输入框")
	}
	switch strings.ToLower(t.Name) {
	case "windowsterminal", "cmd", "powershell", "pwsh", "conhost", "wezterm-gui", "mintty", "alacritty", "wezterm", "loginui", "lockapp":
		return 0, errors.New("此窗口只支持送到剪贴板，请手动粘贴")
	}
	var info struct {
		Size, Flags                               uint32
		Active, Focus, Capture, Menu, Move, Caret win.HWND
		Rect                                      win.RECT
	}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := gui.Call(0, uintptr(unsafe.Pointer(&info)))
	if ok == 0 || info.Active != t.window || info.Focus == 0 || info.Flags&30 != 0 {
		return 0, errors.New("请先点选电脑输入框")
	}
	switch class(info.Focus) {
	case "consolewindowclass", "cascadia_hosting_window_class", "progman", "workerw", "syslistview32", "shell_traywnd":
		return 0, errors.New("请切换到普通输入框")
	}
	if strings.Contains(class(info.Focus), "edit") && win.GetWindowLong(info.Focus, -16)&0x20 != 0 {
		return 0, errors.New("不向密码框粘贴")
	}
	for _, k := range []uintptr{16, 17, 18, 91, 92, 86} {
		state, _, _ := keyState.Call(k)
		if state&0x8000 != 0 {
			return 0, errors.New("请松开电脑快捷键")
		}
	}
	return info.Focus, nil
}

type clipPart struct {
	format uint32
	mem    win.HGLOBAL
}
type clipboard []clipPart

func (c clipboard) free() {
	for _, p := range c {
		if p.mem != 0 {
			win.GlobalFree(p.mem)
		}
	}
}
func (c clipboard) put() error {
	if !win.EmptyClipboard() {
		return errors.New("剪贴板忙，请重试")
	}
	var err error
	for i, p := range c {
		if win.SetClipboardData(p.format, win.HANDLE(p.mem)) == 0 {
			err = errors.New("无法完整写入剪贴板")
			continue
		}
		c[i].mem = 0
	}
	return err
}
func alloc(data []byte) win.HGLOBAL {
	h := win.GlobalAlloc(2, uintptr(len(data)))
	p := win.GlobalLock(h)
	if p == nil {
		win.GlobalFree(h)
		return 0
	}
	copy(unsafe.Slice((*byte)(p), len(data)), data)
	win.GlobalUnlock(h)
	return h
}

// 截图工具常把一张图片同时存成十多种格式，预算按所有格式合计。
func fitsBackup(used, next uintptr) bool {
	const max = 256 << 20
	return used <= max && next > 0 && next <= max-used
}

// 只接管能在清空前完整复制的内存格式，位图由系统根据 DIB 再生成。
func snapshot() (clipboard, error) {
	var saved clipboard
	var f, total uintptr
	var bitmap, dib bool
	for {
		f, _, _ = enum.Call(f)
		if f == 0 && (!bitmap || dib) {
			return saved, nil
		}
		if f == 2 {
			bitmap = true
			continue
		}
		if f == 8 || f == 17 {
			dib = true
		}
		if f == 0 || f == 3 || f == 9 || f == 14 || f >= 0x80 && f < 0xc000 {
			break
		}
		h := win.HGLOBAL(win.GetClipboardData(uint32(f)))
		size, _, _ := globalSize.Call(uintptr(h))
		if !fitsBackup(total, size) {
			if size != 0 {
				saved.free()
				return nil, errors.New("原剪贴板各格式合计超过 256 MB，未粘贴。请先保存原内容")
			}
			break
		}
		total += size
		ptr := win.GlobalLock(h)
		if ptr == nil {
			break
		}
		dup := alloc(unsafe.Slice((*byte)(ptr), int(size)))
		win.GlobalUnlock(h)
		if dup == 0 {
			break
		}
		saved = append(saved, clipPart{uint32(f), dup})
	}
	saved.free()
	return nil, errors.New("原剪贴板暂时无法保护，未执行粘贴")
}
func seq() uintptr { v, _, _ := sequence.Call(); return v }

// 持有剪贴板期间，其他应用复制会同步通知旧所有者，必须处理该线程的消息。
func serveClipboard(d time.Duration) {
	until := time.Now().Add(d)
	var m win.MSG
	for time.Now().Before(until) {
		win.PeekMessage(&m, 0, 0, 0, 0)
		time.Sleep(5 * time.Millisecond)
	}
}
func openClip(owner win.HWND) bool {
	for i := 0; i < 20; i++ {
		if win.OpenClipboard(owner) {
			return true
		}
		serveClipboard(15 * time.Millisecond)
	}
	return false
}

const textLimit = 128 << 10

func validText(s string) bool {
	return len(s) <= textLimit && utf8.ValidString(s) && strings.TrimSpace(s) != "" && !strings.ContainsRune(s, 0)
}

func deliver(s string, locked *Target, copyOnly bool) (msg string, err error) {
	if !validText(s) {
		return "", errors.New("请发送非空且不超过 128 KB 的文字")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t := foreground()
	var focus win.HWND
	if !copyOnly {
		if locked != nil && t != *locked {
			return "", errors.New("锁定的窗口不在前台，未粘贴")
		}
		if focus, err = ready(t); err != nil {
			return "", err
		}
	}
	return pasteText(s, t, focus, copyOnly)
}

func pasteText(s string, t Target, focus win.HWND, copyOnly bool) (string, error) {
	raw, _ := windows.UTF16FromString(strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n"))
	parts := clipboard{{13, alloc(unsafe.Slice((*byte)(unsafe.Pointer(&raw[0])), len(raw)*2))}}
	if parts[0].mem == 0 {
		return "", errors.New("文字过长")
	}
	return pasteClipboard(parts, t, focus, copyOnly, 380*time.Millisecond)
}

// 调用者将内存所有权交给这里。文字和图片共用焦点复核、剪贴板快照与恢复。
func pasteClipboard(parts clipboard, t Target, focus win.HWND, copyOnly bool, hold time.Duration) (msg string, err error) {
	defer func() { parts.free() }()
	owner := win.CreateWindowEx(0, wide("STATIC"), nil, 0, 0, 0, 0, 0, 0, 0, 0, nil)
	if owner == 0 {
		return "", errors.New("无法创建剪贴板窗口")
	}
	defer win.DestroyWindow(owner)
	if !copyOnly {
		f, _, _ := regFmt.Call(uintptr(unsafe.Pointer(wide("ExcludeClipboardContentFromMonitorProcessing"))))
		if f != 0 {
			if m := alloc([]byte{1, 0, 0, 0}); m != 0 {
				parts = append(parts, clipPart{uint32(f), m})
			}
		}
	}
	if !openClip(owner) {
		return "", errors.New("剪贴板被占用")
	}
	if copyOnly {
		defer win.CloseClipboard()
		return "已复制到电脑剪贴板", parts.put()
	}
	saved, e := snapshot()
	if e != nil {
		win.CloseClipboard()
		return "", e
	}
	defer saved.free()
	if e = parts.put(); e != nil {
		saved.put()
		win.CloseClipboard()
		return "", e
	}
	win.CloseClipboard()
	version := seq()
	isOurs := func() bool {
		h, _, _ := user.NewProc("GetClipboardOwner").Call()
		return h == uintptr(owner) && seq() == version
	}
	defer func() {
		if !openClip(owner) {
			err = fmt.Errorf("%w，原剪贴板恢复失败", errUncertain)
			return
		}
		defer win.CloseClipboard()
		if isOurs() {
			if saved.put() != nil {
				err = fmt.Errorf("%w，原剪贴板未完整恢复", errUncertain)
			}
		}
	}()
	// 剪贴板监听器可能在写入通知后立即占用它。先等待通知处理完，再确保目标能打开。
	serveClipboard(65 * time.Millisecond)
	if !openClip(owner) {
		return "", errors.New("剪贴板仍在使用，未粘贴")
	}
	win.CloseClipboard()
	if f, e := ready(t); e != nil || f != focus || !isOurs() {
		return "", errors.New("目标或剪贴板已变化，未粘贴")
	}
	// 标准编辑控件接受定向粘贴，等待控件处理完再还原剪贴板，避免模拟按键还在消息队列里。
	if class(focus) == "edit" {
		var result uintptr
		ok, _, _ := user.NewProc("SendMessageTimeoutW").Call(uintptr(focus), 0x302, 0, 0, 0x22, 1650, uintptr(unsafe.Pointer(&result)))
		if ok == 0 {
			return "", fmt.Errorf("%w，目标输入框未响应", errUncertain)
		}
		return "已请求粘贴到 " + t.Name + "，请核对", nil
	}
	var keys [4]win.KEYBD_INPUT
	for i, k := range []uint16{17, 86, 86, 17} {
		keys[i].Type = 1
		keys[i].Ki.WVk = k
		if i > 1 {
			keys[i].Ki.DwFlags = 2
		}
	}
	if win.SendInput(4, unsafe.Pointer(&keys[0]), int32(unsafe.Sizeof(keys[0]))) != 4 {
		return "", fmt.Errorf("%w，系统未完成粘贴", errUncertain)
	}
	serveClipboard(hold)
	return "已请求粘贴到 " + t.Name + "，请核对", nil
}

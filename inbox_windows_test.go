package main

import (
	"net/http/httptest"
	"runtime"
	"syscall"
	"testing"
	"unsafe"

	"github.com/lxn/win"
)

func TestDailyInboxLocation(t *testing.T) {
	const folder = "D:\\同步 空间\\AirSend 收件夹"
	if !sameFolder("file:///d:/同步%20空间/AirSend%20收件夹/", folder) {
		t.Fatal("escaped path")
	}
	for _, s := range []string{"file://remote/d:/同步%20空间/AirSend%20收件夹", "https://site/path", "file:///D:/another/AirSend%20收件夹", "file:///D:/%zz"} {
		if sameFolder(s, folder) {
			t.Fatal("wrong folder", s)
		}
	}
	files := []fileReceipt{{Name: "报告 (1).txt"}}
	if !recentFile(files, files[0].Name) || recentFile(files, "other.txt") {
		t.Fatal("receipt mismatch")
	}
	for _, s := range []string{"..", "a:b", "../a", `..\a`, `C:\data`, ".", "a\x00b"} {
		if recentFile([]fileReceipt{{Name: s}}, s) {
			t.Fatal("unexpected name", s)
		}
	}
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", false)
	b.recent = files
	w := httptest.NewRecorder()
	b.showInbox(w, "other.txt")
	if w.Code != 404 {
		t.Fatal("name outside receipts")
	}
	w = httptest.NewRecorder()
	b.showInbox(w, files[0].Name)
	if w.Code != 500 {
		t.Fatal("missing file")
	}
}

// 只读检查 Windows Shell 的 COM 接口，不打开窗口、不切换前台。
func TestExplorerLookup(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) < 0 {
		t.Fatal("COM")
	}
	defer win.CoUninitialize()
	shell := explorerWindows()
	if shell == nil {
		t.Fatal("no ShellWindows")
	}
	defer syscall.SyscallN(shell.vtbl.Release, uintptr(unsafe.Pointer(shell)))
	if shell.find(t.TempDir()) != 0 {
		t.Fatal("unrelated window matched")
	}
}

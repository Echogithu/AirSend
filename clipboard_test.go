package main

import (
	"bytes"
	"encoding/binary"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
	"unsafe"
)

func utf(s string) []byte {
	v, _ := windows.UTF16FromString(s)
	return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), len(v)*2)
}
func matches(f uint32, buf []byte) bool {
	h := win.HGLOBAL(win.GetClipboardData(f))
	n, _, _ := globalSize.Call(uintptr(h))
	if n < uintptr(len(buf)) {
		return false
	}
	v := win.GlobalLock(h)
	if v == nil {
		return false
	}
	defer win.GlobalUnlock(h)
	return bytes.Equal(buf, unsafe.Slice((*byte)(v), len(buf)))
}
func TestDesktopClipboard(t *testing.T) {
	if os.Getenv("LIGHT_HWND") == "" {
		t.Skip("由 desktop_test.py 启动")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	target := foreground()
	n, err := strconv.ParseUint(os.Getenv("LIGHT_HWND"), 10, 64)
	if err != nil || n == 0 || target.window != win.HWND(n) {
		t.Fatal("测试窗口未获得前台焦点")
	}
	owner := win.CreateWindowEx(0, wide("STATIC"), nil, 0, 0, 0, 0, 0, 0, 0, 0, nil)
	defer win.DestroyWindow(owner)
	if !openClip(owner) {
		t.Fatal("clipboard busy")
	}
	backup, err := snapshot()
	win.CloseClipboard()
	if err != nil {
		t.Fatal(err)
	}
	defer backup.free()
	var expect []byte
	var format uint32
	defer func() {
		if !openClip(owner) {
			t.Fatal("无法恢复现场")
		}
		defer win.CloseClipboard()
		if matches(format, expect) {
			if err := backup.put(); err != nil {
				t.Fatal(err)
			}
		} else {
			t.Error("检测到其他复制，保留最新内容")
		}
	}()
	dib := make([]byte, 44)
	for i, j := range []uint32{40, 1, 1, 0x00180001, 0, 4} {
		binary.LittleEndian.PutUint32(dib[i*4:], j)
	}
	dib[40] = 0xef
	drop := make([]byte, 20)
	drop[0] = 20
	drop[16] = 1
	path, _ := os.Executable()
	drop = append(drop, utf(path)...)
	drop = append(drop, 0, 0)
	for i, part := range []struct {
		format uint32
		data   []byte
	}{{13, utf("原有文本")}, {8, dib}, {15, drop}, {13, utf("旧的")}} {
		if i == 0 {
			if _, e := deliver("原有文本", nil, true); e != nil {
				t.Fatal(e)
			}
		} else {
			if !openClip(owner) {
				t.Fatal("clipboard busy")
			}
			if !matches(format, expect) {
				win.CloseClipboard()
				t.Fatal("unexpected change")
			}
			e := clipboard{{part.format, alloc(part.data)}}.put()
			win.CloseClipboard()
			if e != nil {
				t.Fatal(e)
			}
		}
		format = part.format
		expect = part.data
		done := make(chan error, 1)
		if i == 3 {
			expect = utf("发送时新复制")
			go func() {
				time.Sleep(160 * time.Millisecond)
				_, e := deliver("发送时新复制", nil, true)
				done <- e
			}()
		}
		if _, e := deliver("验", &target, false); e != nil {
			t.Fatal(e)
		}
		if i == 3 {
			if e := <-done; e != nil {
				t.Fatal(e)
			}
		}
		if !openClip(owner) {
			t.Fatal("clipboard busy")
		}
		ok := matches(format, expect)
		win.CloseClipboard()
		if !ok {
			t.Fatalf("clipboard changed in case %d", i)
		}
		t.Logf("PASS %d", i)
	}
}

func TestDailyClipBudget(t *testing.T) {
	// 同一张大截图以 DIB、DIBV5 和多种编码同时出现在剪贴板，总量刚超过 128 MiB。
	if !fitsBackup(113350000, 21968764) || fitsBackup(255<<20, 2<<20) || fitsBackup(1, ^uintptr(0)) || fitsBackup(0, 0) {
		t.Fatal("剪贴板快照预算不正确")
	}
}

func TestCurrentClipboardSnapshot(t *testing.T) {
	if os.Getenv("VOICEDROP_READONLY_CHECK") != "1" {
		t.Skip("仅手动验证当前剪贴板的可备份性")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !openClip(0) {
		t.Fatal("无法打开剪贴板")
	}
	defer win.CloseClipboard()
	parts, e := snapshot()
	if e != nil {
		t.Fatal(e)
	}
	defer parts.free()
	if len(parts) == 0 {
		t.Fatal("当前剪贴板为空")
	}
	t.Log("可完整备份的内存格式数", len(parts))
}

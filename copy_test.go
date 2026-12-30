package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

func TestImageCopyGuards(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", false)
	post := func(id string, header string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", b.phoneURL+"api/copyImage", strings.NewReader("invalid"))
		r.Header.Set("Origin", strings.TrimSuffix(b.phoneURL, "/"))
		r.Header.Set("X-VoiceDrop", "1")
		r.Header.Set("X-Request-ID", id)
		if header != "" {
			r.Header.Set(header, "7")
		}
		r.Header.Set("Cookie", "voicedrop-lan=fixture")
		w := httptest.NewRecorder()
		b.handler(false).ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d, want %d: %s", id, w.Code, want, w.Body.String())
		}
	}
	post("not-approved", "", 403)
	b.devices[b.deviceKey("fixture")] = time.Now().Unix() + 60
	b.paused = true
	post("paused-image", "", 403)
	b.paused = false
	post("invalid-data", "", 400)
	post("invalid-data", "", 403)
	post("multiple-images", "X-Image-Bytes", 400)
	post("unexpected-text", "X-Text-Bytes", 400)
}

// 核对提交给 Windows 的两种格式。只读取待写内存，不占用当前桌面剪贴板。
func TestImageCopy(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", false)
	key := b.deviceKey("fixture")
	b.devices[key] = time.Now().Unix() + 60
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{1, 2, 3, 255})
	var body bytes.Buffer
	if err := png.Encode(&body, img); err != nil {
		t.Fatal(err)
	}
	encoded, dib, err := imageFormats(body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	format, _, _ := regFmt.Call(uintptr(unsafe.Pointer(wide("PNG"))))
	calls := 0
	write := func(parts clipboard) (string, error) {
		defer parts.free()
		calls++
		if len(parts) != 2 || parts[0].format != uint32(format) || parts[1].format != 8 {
			t.Fatal("缺少 PNG 或 CF_DIB")
		}
		for i, data := range [][]byte{encoded, dib} {
			h := parts[i].mem
			n, _, _ := globalSize.Call(uintptr(h))
			if n < uintptr(len(data)) {
				t.Fatal("图片被截断")
			}
			addr := win.GlobalLock(h)
			if addr == nil {
				t.Fatal("无法访问图片")
			}
			defer win.GlobalUnlock(h)
			if !bytes.Equal(data, unsafe.Slice((*byte)(addr), len(data))) {
				t.Fatal("图片数据不一致")
			}
		}
		return "已复制到电脑剪贴板", nil
	}
	for _, mode := range []string{"cancel", "paused", "ready"} {
		r := httptest.NewRequest("POST", b.phoneURL+"api/copyImage", bytes.NewReader(body.Bytes()))
		if mode == "cancel" {
			ctx, cancel := context.WithCancel(r.Context())
			cancel()
			r = r.WithContext(ctx)
		}
		b.paused = mode == "paused"
		w := httptest.NewRecorder()
		b.copyImage(w, r, key, write)
		if mode == "ready" {
			if w.Code != 200 || calls != 1 || b.last != "已复制到电脑剪贴板" {
				t.Fatalf("复制未完成: %d %d", w.Code, calls)
			}
		} else if w.Code != 409 || calls != 0 || b.last != "" {
			t.Fatalf("%s 仍触发复制", mode)
		}
	}
}

func TestDailyPhotoAsFile(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	key := b.deviceKey("phone")
	b.devices[key] = time.Now().Unix() + 60
	calls := 0
	original, err := os.ReadFile("web/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	write := func(parts clipboard) (string, error) {
		defer parts.free()
		calls++
		if len(parts) != 1 || parts[0].format != 15 {
			t.Fatal("missing CF_HDROP")
		}
		h := parts[0].mem
		n, _, _ := globalSize.Call(uintptr(h))
		addr := win.GlobalLock(h)
		if addr == nil || n < 24 {
			t.Fatal("no DROPFILES")
		}
		defer win.GlobalUnlock(h)
		data := unsafe.Slice((*byte)(addr), n)
		if binary.LittleEndian.Uint32(data) != 20 || binary.LittleEndian.Uint32(data[16:]) != 1 {
			t.Fatal("invalid DROPFILES header")
		}
		names := unsafe.Slice((*uint16)(unsafe.Add(addr, 20)), (n-20)/2)
		expected := filepath.Join(b.inbox(), "测试 (1).png")
		want, _ := windows.UTF16FromString(expected)
		if windows.UTF16ToString(names) != expected || len(names) <= len(want) || names[len(want)] != 0 {
			t.Fatal("wrong path or missing terminator")
		}
		return "", nil
	}
	for _, tc := range []struct {
		name   string
		copy   bool
		status int
	}{
		{"测试.png", false, 200}, {"../a.png", true, 400}, {"tool.exe", true, 400}, {"测试.png", true, 200},
	} {
		r := fileRequest(b, bytes.NewReader(original), int64(len(original)))
		r.URL.RawQuery = "name=" + tc.name
		if tc.copy {
			r.Header.Set("X-Copy-Photo", "1")
		}
		w := httptest.NewRecorder()
		b.receiveFile(w, r, key, write)
		if w.Code != tc.status {
			t.Fatalf("%s %d %s", tc.name, w.Code, w.Body.String())
		}
	}
	if calls != 1 {
		t.Fatal("unexpected clipboard write count", calls)
	}
	got, err := os.ReadFile(filepath.Join(b.inbox(), "测试 (1).png"))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatal("original changed")
	}
}

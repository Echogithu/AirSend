package main

import (
	"bytes"
	"context"
	"errors"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// 用 Windows Shell 读取实际提交给剪贴板的内存。这里不打开剪贴板，也不操作前台。
func TestDailyNativeFileDrop(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	key := b.deviceKey("phone")
	b.devices[key] = time.Now().Unix() + 60
	original, err := os.ReadFile("web/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	write := func(parts clipboard) (string, error) {
		defer parts.free()
		calls++
		if len(parts) != 1 || parts[0].format != 15 {
			t.Fatal("missing CF_HDROP")
		}
		query := shellDLL.NewProc("DragQueryFileW")
		drop := uintptr(parts[0].mem)
		n, _, _ := query.Call(drop, 0xffffffff, 0, 0)
		var path [1024]uint16
		size, _, _ := query.Call(drop, 0, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
		if n != 1 || size == 0 || windows.UTF16ToString(path[:]) != filepath.Join(b.inbox(), "实测 图标.png") {
			t.Fatal("invalid Explorer file list")
		}
		return "", errors.New("剪贴板忙")
	}
	r := fileRequest(b, bytes.NewReader(original), int64(len(original)))
	r.URL.RawQuery = "name=实测 图标.png"
	r.Header.Set("X-Copy-Photo", "1")
	w := httptest.NewRecorder()
	b.receiveFile(w, r, key, write)
	if w.Code != 200 || calls != 1 || !bytes.Contains(w.Body.Bytes(), []byte("未复制文件")) {
		t.Fatal(w.Code, w.Body.String())
	}
	got, err := os.ReadFile(filepath.Join(b.inbox(), "实测 图标.png"))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatal("saved original lost after clipboard failure")
	}
}

// 在同一次写入中校验 Windows 应用和资源管理器读取的格式，不触碰用户剪贴板。
func TestDailyUnifiedCopy(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	key := b.deviceKey("phone")
	b.devices[key] = time.Now().Unix() + 60
	frame, err := os.ReadFile("web/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(frame))
	if err != nil {
		t.Fatal(err)
	}
	var jpg bytes.Buffer
	if err = jpeg.Encode(&jpg, img, nil); err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, tc := range []struct {
		name       string
		head, tail []byte
		busy       bool
	}{
		{"图片 + A.png", frame, nil, false},
		{"原件.jpg", jpg.Bytes(), nil, false},
		{"原件.jpg", frame, jpg.Bytes(), false},
		{"原件.jpg", jpg.Bytes(), nil, true},
	} {
		preview, dib, err := imageFormats(tc.head)
		if err != nil {
			t.Fatal(err)
		}
		var saved string
		calls := 0
		write := func(parts clipboard) (string, error) {
			defer parts.free()
			calls++
			if len(parts) != 3 || parts[0].format < 0xc000 || parts[1].format != 8 || parts[2].format != 15 {
				t.Fatal("expected PNG, DIB and CF_HDROP in one write")
			}
			for i, want := range [][]byte{preview, dib} {
				h := parts[i].mem
				n, _, _ := globalSize.Call(uintptr(h))
				addr := win.GlobalLock(h)
				if addr == nil {
					t.Fatal("unreadable image")
				}
				defer win.GlobalUnlock(h)
				if n < uintptr(len(want)) || !bytes.Equal(want, unsafe.Slice((*byte)(addr), len(want))) {
					t.Fatal("incorrect image format", i)
				}
			}
			query := shellDLL.NewProc("DragQueryFileW")
			var path [1024]uint16
			n, _, _ := query.Call(uintptr(parts[2].mem), 0, uintptr(unsafe.Pointer(&path[0])), uintptr(len(path)))
			saved = windows.UTF16ToString(path[:])
			if n == 0 || filepath.Base(saved) != tc.name || filepath.Dir(filepath.Dir(saved)) != filepath.Join(b.dir, "Clipboard") {
				t.Fatal("wrong Explorer path")
			}
			if tc.busy {
				return "", errors.New("busy")
			}
			return "", nil
		}
		r := httptest.NewRequest("POST", b.phoneURL+"api/copyImage", bytes.NewReader(bytes.Join([][]byte{tc.head, tc.tail}, nil)))
		r.Header.Set("X-Photo-Name", url.PathEscape(tc.name))
		r.Header.Set("X-Preview-Bytes", strconv.Itoa(len(tc.head)))
		w := httptest.NewRecorder()
		b.copyImage(w, r, key, write)
		if calls != 1 {
			t.Fatal(calls, w.Code, w.Body.String())
		}
		if tc.busy {
			if _, err := os.Stat(saved); w.Code != 409 || !os.IsNotExist(err) {
				t.Fatal("failed copy retained a file or reported success")
			}
			continue
		}
		if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("Ctrl + V")) {
			t.Fatal(w.Code, w.Body.String())
		}
		want := tc.tail
		if want == nil {
			want = tc.head
		}
		got, err := os.ReadFile(saved)
		if err != nil || !bytes.Equal(want, got) {
			t.Fatal("original changed or missing")
		}
		kept = append(kept, saved)
	}
	if len(b.recent) != 0 || kept[1] == kept[2] {
		t.Fatal("polluted receipts or duplicate temp path")
	}
	if files, _ := os.ReadDir(b.inbox()); len(files) > 0 {
		t.Fatal("unexpected permanent copy")
	}
	cleanPhotoCache(b.dir, time.Now().Add(23*time.Hour))
	for _, path := range kept {
		if _, err := os.Stat(path); err != nil {
			t.Fatal("cleaned too soon", err)
		}
	}
	extra := filepath.Join(filepath.Dir(kept[0]), "unrelated.txt")
	if err := os.WriteFile(extra, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	cleanPhotoCache(b.dir, time.Now().Add(25*time.Hour))
	for _, path := range kept[1:] {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("stale cache not removed", err)
		}
	}
	if _, err := os.Stat(extra); err != nil {
		t.Fatal("removed unrelated file", err)
	}
}

func TestDailyUnifiedCopyGuards(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	key := b.deviceKey("phone")
	b.devices[key] = time.Now().Unix() + 60
	frame, err := os.ReadFile("web/icon.png")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"missing name", "missing size", "invalid size", "oversized", "unsafe", "unsupported", "truncated", "canceled", "paused", "invalid preview"} {
		r := httptest.NewRequest("POST", b.phoneURL+"api/copyImage", bytes.NewReader(frame))
		r.Header.Set("X-Photo-Name", "photo.png")
		r.Header.Set("X-Preview-Bytes", strconv.Itoa(len(frame)))
		b.paused = false
		switch mode {
		case "missing name":
			r.Header.Del("X-Photo-Name")
		case "missing size":
			r.Header.Del("X-Preview-Bytes")
		case "invalid size":
			r.Header.Set("X-Preview-Bytes", "-1")
		case "oversized":
			r.ContentLength += imageLimit + 1
		case "unsafe":
			r.Header.Set("X-Photo-Name", "..%2Fa.png")
		case "unsupported":
			r.Header.Set("X-Photo-Name", "photo.exe")
			r.ContentLength++
		case "truncated":
			r.ContentLength++
		case "canceled":
			ctx, cancel := context.WithCancel(r.Context())
			cancel()
			r = r.WithContext(ctx)
		case "paused":
			b.paused = true
		case "invalid preview":
			r.Header.Set("X-Preview-Bytes", "10")
		}
		w := httptest.NewRecorder()
		b.copyImage(w, r, key, func(parts clipboard) (string, error) {
			defer parts.free()
			t.Fatal(mode, "unexpected write")
			return "", nil
		})
		if tmp, _ := os.ReadDir(filepath.Join(b.dir, "Clipboard")); len(tmp) > 0 {
			t.Fatal(mode, "left a cache file")
		}
		files, err := os.ReadDir(b.inbox())
		if w.Code < 400 || len(b.recent) != 0 || len(files) != 0 || (err != nil && !os.IsNotExist(err)) {
			t.Fatal(mode, w.Code, files, err)
		}
	}
}

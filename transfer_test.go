package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fileRequest(b *bridge, body io.Reader, length int64) *http.Request {
	r := httptest.NewRequest("POST", b.phoneURL+"api/file?name=example.bin", body)
	r.ContentLength = length
	r.Header.Set("Origin", strings.TrimSuffix(b.phoneURL, "/"))
	r.Header.Set("X-VoiceDrop", "1")
	r.Header.Set("X-Request-ID", secret())
	r.AddCookie(&http.Cookie{Name: b.auth.Name, Value: "phone"})
	return r
}

func TestDailyUnfinished(t *testing.T) {
	for _, action := range []string{"pause", "revoke", "stop", "broken", "oversize", "empty"} {
		t.Run(action, func(t *testing.T) {
			b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
			key := b.deviceKey("phone")
			b.devices[key] = time.Now().Unix() + 60
			read, write := io.Pipe()
			defer read.Close()
			defer write.Close()
			n := int64(9)
			if action == "oversize" {
				n = fileLimit + 1
			}
			if action == "empty" {
				n = 0
			}
			r := fileRequest(b, read, n)
			w := httptest.NewRecorder()
			done := make(chan struct{})
			go func() { defer close(done); b.handler(false).ServeHTTP(w, r) }()
			if n == 9 {
				if _, e := write.Write([]byte("first")); e != nil {
					t.Fatal(e)
				}
				b.Lock()
				switch action {
				case "pause":
					b.togglePause()
					b.togglePause()
				case "revoke":
					if err := b.manageDevice(deviceID(key), "", true); err != nil {
						b.Unlock()
						t.Fatal(err)
					}
				case "stop":
					b.receiving.stop()
				}
				b.Unlock()
				if action != "broken" {
					go func() { write.Write([]byte("last")); write.Close() }()
				} else {
					write.Close()
				}
			}
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("transfer blocked")
			}
			if w.Code < 400 || b.receiving != nil || len(b.recent) > 0 || len(b.upload) != 0 {
				t.Fatal(w.Code)
			}
			if n != 9 && w.Code != 413 {
				t.Fatal(w.Code)
			}
			items, e := os.ReadDir(b.inbox())
			if (e != nil && !os.IsNotExist(e)) || len(items) != 0 {
				t.Fatal(items, e)
			}
		})
	}
}

func TestDailyDevices(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	a, c := b.deviceKey("one"), b.deviceKey("two")
	b.devices[a] = time.Now().Unix() + 500
	b.devices[c] = time.Now().Unix() + 800
	if b.save() != nil {
		t.Fatal("fixture")
	}
	if err := b.configure("书房", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if err := b.configure("书房", "../bad"); err == nil {
		t.Fatal("relative path accepted")
	}
	if err := b.manageDevice(deviceID(a), "工作手机", false); err != nil {
		t.Fatal(err)
	}
	if err := b.manageDevice(deviceID(c), "", true); err != nil {
		t.Fatal(err)
	}
	next := newBridge(b.dir, b.local, b.mobile, false)
	devices := next.devicesView(time.Now())
	if next.inbox() != b.inbox() || next.displayName() != "书房" || len(devices) != 1 || devices[0].Name != "工作手机" || next.devices[c] != 0 || !next.canReceive(a) {
		t.Fatal("preferences or authorization mismatch")
	}
	for _, cmd := range []string{"login", "chooseFolder", "configure", "removeDevice", "preferences", "stopFile", "deviceName"} {
		r := fileRequest(next, strings.NewReader("{}"), 2)
		r.URL.Path = "/api/" + cmd
		w := httptest.NewRecorder()
		next.handler(false).ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatal(cmd, w.Code)
		}
		r = fileRequest(next, strings.NewReader("{}"), 2)
		r.Header.Set("Cookie", next.auth.Name+"=one")
		r.URL.Path = "/api/" + cmd
		w = httptest.NewRecorder()
		next.handler(false).ServeHTTP(w, r)
		if w.Code != 404 {
			t.Fatal(cmd, w.Code)
		}
	}
}

// 本项单独运行。使用临时目录和真正的回环 HTTP，逐块校验 1 GiB 文件。
func TestStreamGiB(t *testing.T) {
	if os.Getenv("AIRSEND_LARGE_TEST") != "1" {
		t.Skip("设置 AIRSEND_LARGE_TEST=1 后运行，需要至少 1 GiB 可用空间")
	}
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	b.devices[b.deviceKey("phone")] = time.Now().Unix() + 180
	srv := httptest.NewServer(b.handler(false))
	defer srv.Close()
	block := bytes.Repeat([]byte("AirSend!"), 1<<17)
	blocks := make([]io.Reader, 1024)
	for i := range blocks {
		blocks[i] = bytes.NewReader(block)
	}
	h := sha256.New()
	req, err := http.NewRequest("POST", srv.URL+"/api/file?name=large.bin", io.TeeReader(io.MultiReader(blocks...), h))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = b.mobile
	req.Header = fileRequest(b, nil, 0).Header
	req.ContentLength = fileLimit
	client := srv.Client()
	client.Timeout = 3 * time.Minute
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatal(resp.StatusCode)
	}
	f, err := os.Open(filepath.Join(b.inbox(), "large.bin"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	received := sha256.New()
	n, err := io.Copy(received, f)
	if err != nil || n != fileLimit || !bytes.Equal(h.Sum(nil), received.Sum(nil)) {
		t.Fatal(n, err)
	}
	t.Logf("%d bytes verified", n)
}

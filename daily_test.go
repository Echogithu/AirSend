package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDailyDataDir(t *testing.T) {
	root := t.TempDir()
	if got := defaultDataDir(root); got != filepath.Join(root, "AirSend") {
		t.Fatalf("new install: %q", got)
	}
	legacy := filepath.Join(root, "VoiceDrop")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if got := defaultDataDir(root); got != legacy {
		t.Fatalf("existing install: %q", got)
	}
}

func TestDailyFrames(t *testing.T) {
	raw := []byte("aaabbbbcc")
	for _, v := range []struct {
		len   int64
		sizes string
		valid bool
	}{
		{11, strings.Repeat("1,", 10) + "1", false},
		{10, strings.Repeat("1,", 9) + "1", true},
		{2 * imageLimit, "67108864,67108864", true},
		{imageLimit + 1, "", false},
	} {
		if _, _, err := imagePlan(nil, v.len, "", v.sizes); (err == nil) != v.valid {
			t.Fatal(v, err)
		}
	}
	_, frames, e := imagePlan(nil, int64(len(raw)), "", "3,4,2")
	if e != nil || len(frames) != 3 || frames[0] != 3 || frames[1] != 4 || frames[2] != 2 {
		t.Fatal("图片分段错误")
	}
	for _, s := range []string{"3,5", "-1,10", "0,9", "5,5", "1,,8", "99999999999999999999"} {
		if _, _, e = imagePlan(nil, int64(len(raw)), "", s); e == nil {
			t.Fatal("接受损坏的图片列表", s)
		}
	}
	if _, frames, e = imagePlan(nil, int64(len(raw)), "", ""); e != nil || len(frames) != 1 {
		t.Fatal("旧手机单图不兼容")
	}
}

func TestDailyHosts(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "192.168.1.6:3334", false)
	b.alias = "desk.local:3334"
	b.devices[b.deviceKey("test")] = time.Now().Unix() + 60
	for _, v := range []struct {
		host, origin string
		want         int
	}{
		{b.mobile, b.mobile, 200}, {b.alias, b.alias, 200}, {"evil.local:3334", "evil.local:3334", 403}, {b.alias, b.mobile, 403}, {b.mobile, b.alias, 403},
	} {
		r := httptest.NewRequest("POST", "http://"+v.host+"/api/status", strings.NewReader("{}"))
		r.Header.Set("Origin", "http://"+v.origin)
		r.Header.Set("X-VoiceDrop", "1")
		r.AddCookie(&http.Cookie{Name: b.auth.Name, Value: "test"})
		w := httptest.NewRecorder()
		b.handler(false).ServeHTTP(w, r)
		if w.Code != v.want {
			t.Fatal(v, w.Code)
		}
	}
}

func TestDailyReconnect(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "", false)
	l := mobileService{b: b, port: 0}
	defer l.stop()
	l.update(nil)
	if !b.offline {
		t.Fatal("no network should wait")
	}
	lan := &net.IPNet{IP: net.IPv4(127, 0, 0, 1), Mask: net.CIDRMask(8, 32)}
	l.update(lan)
	if b.offline {
		t.Fatal("listen failed")
	}
	check := func() {
		resp, e := http.Get(b.phoneURL)
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatal(resp.StatusCode)
		}
	}
	check()
	b.paused = true
	b.lockID = "old"
	old := b.phoneURL
	l.update(nil)
	if !b.offline || b.lockID != "" {
		t.Fatal("stale lock or link")
	}
	if resp, e := http.Get(old); e == nil {
		resp.Body.Close()
		t.Fatal("old listener still active")
	}
	l.update(lan)
	check()
	if !b.paused {
		t.Fatal("pause lost")
	}
}

func TestDailyStaleText(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", false)
	b.devices[b.deviceKey("test")] = time.Now().Unix() + 60
	send := func(want string) {
		r := httptest.NewRequest("POST", b.phoneURL+"api/send", strings.NewReader(`{"text":"","window":"stale","id":"stale-window-id"}`))
		r.Header.Set("Origin", "http://"+b.mobile)
		r.Header.Set("X-VoiceDrop", "1")
		r.AddCookie(&http.Cookie{Name: b.auth.Name, Value: "test"})
		w := httptest.NewRecorder()
		b.handler(false).ServeHTTP(w, r)
		if w.Code != 409 || !strings.Contains(w.Body.String(), want) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	b.upload <- true
	send("文件传输中")
	<-b.upload
	send("窗口已切换")
	send("请求重复")
}

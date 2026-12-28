package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInboundGuards(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", true)
	for _, v := range []struct{ host, origin string }{{"127.0.0.1:3333", "https://foreign.test"}, {"other.test", "http://127.0.0.1:3333"}} {
		req := httptest.NewRequest("POST", "http://"+v.host+"/api/pause", strings.NewReader("{}"))
		req.Header.Set("Origin", v.origin)
		req.Header.Set("X-VoiceDrop", "1")
		w := httptest.NewRecorder()
		b.handler(true).ServeHTTP(w, req)
		if w.Code != 403 || b.paused {
			t.Error("admin origin guard")
		}
	}
	if !b.once("1234567890123") || b.once("1234567890123") {
		t.Error("dedupe")
	}
	b.expires = time.Now().Add(-time.Minute)
	r := httptest.NewRequest("POST", "https://"+b.mobile+"/api/pair", strings.NewReader(`{"code":"`+b.code+`"}`))
	r.Header.Set("X-VoiceDrop", "1")
	r.Header.Set("Origin", "https://"+b.mobile)
	w := httptest.NewRecorder()
	b.handler(false).ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("expired code accepted")
	}
}

func TestInbox(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	b.devices[b.deviceKey("phone")] = time.Now().Add(time.Minute).Unix()
	handler := b.handler(false)
	upload := func(name, content string) int {
		r := fileRequest(b, strings.NewReader(content), int64(len(content)))
		r.URL.RawQuery = "name=" + url.QueryEscape(name)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	for _, f := range []string{"", "CON.txt", "..", "../a", "C:/x", "x:stream", "a.", "b\\c"} {
		if upload(f, "abc") != 400 {
			t.Errorf("unsafe %s", f)
		}
	}

	for _, tc := range []struct{ name, saved string }{
		{"a.png", "a.png"},
		{"a.png", "a (1).png"},
		{"abc.EXE", "abc.EXE.blocked"},
	} {
		if code := upload(tc.name, tc.saved); code != 200 {
			t.Fatalf("上传 %q 返回 %d", tc.name, code)
		}
		if len(b.recent) == 0 || b.recent[0].Name != tc.saved {
			t.Fatalf("收件记录与实际文件名不符 %q", tc.saved)
		}
	}
	entries, err := os.ReadDir(b.inbox())
	if err != nil || len(entries) != 3 {
		t.Fatalf("收件夹异常 %v %v", entries, err)
	}
	for _, entry := range entries {
		data, err := os.ReadFile(filepath.Join(b.inbox(), entry.Name()))
		if err != nil || string(data) != entry.Name() {
			t.Fatalf("文件内容不符或被覆盖 %q %v", entry.Name(), err)
		}
	}
}

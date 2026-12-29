package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDailyTrust(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:1", "", false)
	m := mobileService{b: b}
	defer m.stop()
	lan := &net.IPNet{IP: net.IPv4(127, 0, 0, 1), Mask: net.CIDRMask(24, 32)}
	inspect := func(id string, category int32) {
		t.Helper()
		m.inspect(lan, id, category, "Wi-Fi")
		if b.offline || b.networkState != "ready" || m.server == nil {
			t.Fatal("listener blocked", category, b.networkState)
		}
	}
	call := func(cmd string, cookie *http.Cookie, want int) *http.Cookie {
		t.Helper()
		req := httptest.NewRequest("POST", b.phoneURL+"api/"+cmd, strings.NewReader(`{"code":"`+b.code+`"}`))
		req.Header.Set("Origin", "http://"+b.mobile)
		req.Header.Set("X-VoiceDrop", "1")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		b.handler(false).ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s: got %d want %d", cmd, w.Code, want)
		}
		if cmd == "pair" {
			return w.Result().Cookies()[0]
		}
		return nil
	}
	approve := func(id string, temporary bool, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		b.handleAdmin(w, "approve", commandInput{ID: id, Code: b.pin, Temporary: temporary}, true, time.Now())
		if w.Code != want {
			t.Fatalf("approval: got %d want %d", w.Code, want)
		}
	}
	// Beta 3 的历史授权只能在当时确认过的网络上恢复。
	b.prefs.TrustedNetwork = digest("old|127.0.0.0/ffffff00")
	old := &http.Cookie{Name: b.auth.Name, Value: "legacy"}
	b.devices[b.deviceKey(old.Value)] = time.Now().Add(time.Hour).Unix()
	inspect("old", 1)
	call("status", old, 200)
	inspect("A", 0)
	if b.rememberDefault {
		t.Fatal("public profile should default to a session")
	}
	call("status", old, 401)
	call("file", old, 403)
	saved := call("pair", nil, 200)
	call("status", saved, 202)
	call("copy", saved, 401)
	approve("stale", false, 409)
	approve(deviceID(b.pending), false, 200)
	call("status", saved, 200)
	tmp := call("pair", nil, 200)
	approve(deviceID(b.pending), true, 200)
	inspect("A", 0)
	call("status", tmp, 200)
	if err := b.save(); err != nil {
		t.Fatal(err)
	}
	if len(newBridge(b.dir, "", "", false).devices) != 2 {
		t.Fatal("temporary authorization persisted")
	}
	call("pair", nil, 200)
	stale := deviceID(b.pending)
	b.lockID = "old"
	inspect("B", 2)
	if b.pending != "" || len(b.temporary) != 0 || b.lockID != "" {
		t.Fatal("session survived network change")
	}
	for _, d := range b.devicesView(time.Now()) {
		if d.CurrentMode || d.Online {
			t.Fatal("QR hidden by previous network")
		}
	}
	call("status", saved, 401)
	other := call("pair", nil, 200)
	approve(stale, false, 409)
	renamed := *saved
	renamed.Name = other.Name
	call("copy", &renamed, 401)
	call("file", &renamed, 403)
	inspect("", -1)
	if !b.temporaryOnly {
		t.Fatal("unidentified LAN allowed persistent grants")
	}
	temp := call("pair", nil, 200)
	approve(deviceID(b.pending), false, 200)
	call("status", temp, 200)
	if len(b.temporary) != 1 {
		t.Fatal("missing temporary grant")
	}
	inspect("A", 0)
	call("status", saved, 200)
	call("status", tmp, 401)
	inspect("old", 1)
	call("status", old, 200)
	call("status", saved, 401)
}

func TestDailyUpdateTags(t *testing.T) {
	for _, v := range []struct {
		tag, cur string
		want     bool
	}{
		{"v0.3.0", "0.3.0-beta.1", true}, {"v0.3.0", "0.3.0", false}, {"0.10.0", "0.9.0", true},
		{"v0.2.2", "0.3.0-beta.1", false}, {"v0.4.0-rc", "0.3.0", false}, {"bad", "0.3.0", false},
	} {
		if newer(v.tag, v.cur) != v.want {
			t.Fatal(v)
		}
	}
}

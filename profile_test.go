package main

import (
	"net"
	"net/http/httptest"
	"testing"
)

func TestDailyTrust(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:1", "", false)
	b.offline = true
	m := mobileService{b: b}
	lan := &net.IPNet{IP: net.IPv4(192, 168, 50, 20), Mask: net.CIDRMask(24, 32)}
	m.inspect(lan, "A", 1, "home")
	first := b.candidate
	if first == "" || b.networkState != "confirm" || !b.offline {
		t.Fatal("first network not gated")
	}
	m.inspect(lan, "B", 1, "home")
	if b.candidate == first || !b.offline {
		t.Fatal("same CIDR, different network")
	}
	confirm := func(key string) int {
		w := httptest.NewRecorder()
		b.Lock()
		defer b.Unlock()
		b.handleAdmin(w, "trustNetwork", commandInput{ID: key}, false, b.expires)
		return w.Code
	}
	if confirm(first) != 409 {
		t.Fatal("stale approval")
	}
	second := b.candidate
	if confirm(second) != 200 || newBridge(b.dir, "", "", false).prefs.TrustedNetwork != second {
		t.Fatal("trust not persisted")
	}
	for _, v := range []struct {
		id       string
		category int32
		state    string
	}{{"B", 0, "public"}, {"B", 2, "public"}, {"", -1, "unknown"}, {"A", 1, "confirm"}} {
		m.inspect(lan, v.id, v.category, "home")
		if !b.offline || b.networkState != v.state || m.server != nil {
			t.Fatal("unexpected listener", v)
		}
	}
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

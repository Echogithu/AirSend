package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAddressRefreshDoesNotBlockInput(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", true)
	b.devices[digest("fixture")] = time.Now().Unix() + 60
	done := make(chan struct{})
	querying := make(chan struct{})
	release := make(chan struct{})
	b.currentIP = func() bool { close(querying); <-release; return true }
	status := httptest.NewRequest("POST", "http://"+b.local+"/api/status", strings.NewReader("{}"))
	status.Header.Set("Origin", "http://"+b.local)
	status.Header.Set("X-VoiceDrop", "1")
	go func() { defer close(done); b.handler(true).ServeHTTP(httptest.NewRecorder(), status) }()
	defer func() { close(release); <-done }()
	select {
	case <-querying:
	case <-time.After(time.Second):
		t.Fatal("address check did not start")
	}
	req := httptest.NewRequest("POST", "https://"+b.mobile+"/api/send", strings.NewReader(`{"id":"test-request-2","text":""}`))
	req.Header.Set("Origin", "https://"+b.mobile)
	req.Header.Set("X-VoiceDrop", "1")
	req.Header.Set("Cookie", "__Host-voice=fixture")
	w := httptest.NewRecorder()
	b.handler(false).ServeHTTP(w, req)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "非空") {
		t.Fatalf("input did not reach validation: %s", w.Body.String())
	}
}

func TestNoLateDelivery(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", true)
	b.devices[digest("fixture")] = time.Now().Unix() + 60
	for _, busy := range []bool{true, false} {
		req := httptest.NewRequest("POST", "https://"+b.mobile+"/api/send", strings.NewReader(`{"id":"test-request-1","text":""}`))
		req.Header.Set("Origin", "https://"+b.mobile)
		req.Header.Set("X-VoiceDrop", "1")
		req.Header.Set("Cookie", "__Host-voice=fixture")
		if busy {
			b.Lock()
		} else {
			ctx, cancel := context.WithCancel(req.Context())
			cancel()
			req = req.WithContext(ctx)
		}
		w := httptest.NewRecorder()
		done := make(chan struct{})
		go func() { b.handler(false).ServeHTTP(w, req); close(done) }()
		select {
		case <-done:
		case <-time.After(time.Second):
			if busy {
				b.Unlock()
			}
			t.Fatal("request queued")
		}
		if busy {
			b.Unlock()
		}
		if w.Code != 409 || len(b.seen) > 0 {
			t.Fatal("late request accepted")
		}
	}
}

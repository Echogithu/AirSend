package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDailyOutbox(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:20000", "127.0.0.1:20001", false)
	admin, phone := b.handler(true), b.handler(false)
	key := b.deviceKey("selected")
	other := b.deviceKey("other")
	now := time.Now()
	b.devices[key] = now.Unix() + 1000
	b.devices[other] = b.devices[key]
	b.lastSeen[key] = now
	check := func(r *http.Request, h http.Handler, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		if token != "" {
			r.AddCookie(&http.Cookie{Name: b.auth.Name, Value: token})
		}
		if r.Method == "POST" {
			r.Header.Set("Origin", "http://"+r.Host)
			r.Header.Set("X-VoiceDrop", "1")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d, want %d", r.URL.Path, w.Code, want)
		}
		return w
	}
	send := func(want int, names ...string) {
		t.Helper()
		buf := &bytes.Buffer{}
		form := multipart.NewWriter(buf)
		meta, _ := json.Marshal(object{"device": deviceID(key), "text": "hello", "names": names})
		form.WriteField("meta", string(meta))
		for _, name := range names {
			part, err := form.CreateFormFile("file", "attachment")
			if err != nil {
				t.Fatal(err)
			}
			io.WriteString(part, name)
		}
		form.Close()
		r := httptest.NewRequest("POST", "http://"+b.local+"/api/offer", buf)
		r.Header.Set("Content-Type", form.FormDataContentType())
		check(r, admin, "", want)
	}
	action := func(cmd, token, id string, want int) *httptest.ResponseRecorder {
		t.Helper()
		origin, h := b.phoneURL, phone
		if token == "" {
			origin, h = "http://"+b.local+"/", admin
		}
		body, _ := json.Marshal(object{"id": id})
		return check(httptest.NewRequest("POST", origin+"api/"+cmd, bytes.NewReader(body)), h, token, want)
	}
	get := func(id, which, token string, code int) *httptest.ResponseRecorder {
		t.Helper()
		return check(httptest.NewRequest("GET", b.phoneURL+"api/download/"+id+"/"+which, nil), phone, token, code)
	}
	clean := func() {
		t.Helper()
		items, err := os.ReadDir(b.dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			if strings.HasSuffix(item.Name(), ".part") {
				t.Fatal("temporary file leaked")
			}
		}
	}
	send(400, "ok.txt", "../invalid")
	clean()
	send(200, "a.png", "A.png", "b.txt")
	id := b.outgoing.ID
	send(409, "wrong.txt")
	get(id, "0", "selected", 404)
	action("openOffer", "other", id, 410)
	action("openOffer", "selected", id, 200)
	action("finishOffer", "selected", id, 409)
	action("copiedOffer", "selected", id, 409)
	action("withdraw", "", secret(), 409)
	get(id, "0", "", 404)
	get(id, "0", "other", 404)
	get(id, "preview-0", "selected", 404)
	get(id, "-1", "selected", 404)
	get(id, "3", "selected", 404)
	get(id, "0", "selected", 200)
	if b.outgoing == nil || !b.outgoing.files[0].Received {
		t.Fatal("lost remaining attachments")
	}
	w := get(id, "all", "selected", 200)
	z, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if err != nil || len(z.File) != 3 || z.File[1].Name != "A (2).png" {
		t.Fatal("invalid or ambiguous ZIP", err)
	}
	if b.outgoing != nil || b.result.State != "sent" {
		t.Fatal("not complete")
	}
	get(id, "all", "selected", 404)
	clean()
	send(200, "expired")
	o := b.outgoing
	o.expires = now.Add(-time.Minute)
	action("openOffer", "selected", o.ID, 410)
	if b.result.State != "expired" {
		t.Fatal("expiry ignored")
	}
	clean()
	send(200, "unconfirmed")
	b.outgoing.ackBy = now.Add(-time.Minute)
	b.checkOffer(time.Now())
	if b.result.State != "unconfirmed" {
		t.Fatal("unacknowledged share survived")
	}
	clean()
	send(200, "revoked")
	o = b.outgoing
	action("openOffer", "selected", o.ID, 200)
	action("removeDevice", "", deviceID(key), 200)
	get(o.ID, "0", "selected", 404)
	clean()
	b.devices[key] = now.Unix() + 1000
	b.lastSeen[key] = now.Add(-time.Minute)
	send(409, "offline")
	clean()
	b.lastSeen[key] = now
	send(200, "cancelled")
	o = b.outgoing
	action("withdraw", "", o.ID, 200)
	if b.outgoing != nil || b.result.State != "withdrawn" {
		t.Fatal("withdrawal ignored")
	}
	clean()
	send(200, "network")
	o = b.outgoing
	(&mobileService{b: b}).stop()
	if b.outgoing != nil || o.text != "" {
		t.Fatal("outbox survived network switch")
	}
	clean()
}

// Exercise a real HTTP disconnect, retry the same batch, and compare original bytes.
func TestOutboxGiB(t *testing.T) {
	if os.Getenv("AIRSEND_LARGE_TEST") != "1" {
		t.Skip("set AIRSEND_LARGE_TEST=1 for 1 GiB round trip")
	}
	b := newBridge(t.TempDir(), "127.0.0.1:3000", "127.0.0.1:3001", false)
	key := b.deviceKey("phone")
	b.devices[key] = time.Now().Unix() + 180
	b.lastSeen[key] = time.Now()
	admin := httptest.NewServer(b.handler(true))
	defer admin.Close()
	mobile := httptest.NewServer(b.handler(false))
	defer mobile.Close()
	client := admin.Client()
	client.Timeout = 2 * time.Minute
	block := bytes.Repeat([]byte("AirSend!"), 1<<17)
	var chunks []io.Reader
	var header bytes.Buffer
	mw := multipart.NewWriter(&header)
	mw.WriteField("meta", fmt.Sprintf(`{"Device":"%s","Names":["large.bin"]}`, deviceID(key)))
	if _, err := mw.CreateFormFile("file", "attachment"); err != nil {
		t.Fatal(err)
	}
	start := header.Len()
	mw.Close()
	chunks = append(chunks, bytes.NewReader(header.Bytes()[:start]))
	h := sha256.New()
	for i := 0; i < 1024; i++ {
		chunks = append(chunks, io.TeeReader(bytes.NewReader(block), h))
	}
	chunks = append(chunks, bytes.NewReader(header.Bytes()[start:]))
	req, err := http.NewRequest("POST", admin.URL+"/api/offer", io.MultiReader(chunks...))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = b.local
	req.Header.Set("Origin", "http://"+b.local)
	req.Header.Set("X-VoiceDrop", "1")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.ContentLength = int64(header.Len() + fileLimit)
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	b.Lock()
	id := b.outgoing.ID
	b.respondOffer(httptest.NewRecorder(), key, "openOffer", id, time.Now())
	b.Unlock()
	download := func() *http.Response {
		req, err := http.NewRequest("GET", mobile.URL+"/api/download/"+id+"/0", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = b.mobile
		req.AddCookie(&http.Cookie{Name: b.auth.Name, Value: "phone"})
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != 200 {
			res.Body.Close()
			t.Fatal(res.StatusCode)
		}
		return res
	}
	partial := download()
	if _, err := io.CopyN(io.Discard, partial.Body, 65536); err != nil {
		t.Fatal(err)
	}
	partial.Body.Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		b.Lock()
		retry := b.outgoing != nil && b.outgoing.State == "interrupted"
		b.Unlock()
		if retry {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("download interruption not detected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	retry := download()
	defer retry.Body.Close()
	got := sha256.New()
	n, err := io.Copy(got, retry.Body)
	if err != nil || n != fileLimit || !bytes.Equal(h.Sum(nil), got.Sum(nil)) {
		t.Fatal(n, err)
	}
	t.Logf("retried and verified %d bytes", n)
}

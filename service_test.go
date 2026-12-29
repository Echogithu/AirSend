package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPair(t *testing.T) {
	t.Run("HTTP", func(t *testing.T) { checkPair(t, false) })
	t.Run("HTTPS", func(t *testing.T) { checkPair(t, true) })
}
func checkPair(t *testing.T, secure bool) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", secure)
	var token *http.Cookie
	call := func(admin bool, cmd, body string, want int) map[string]any {
		t.Helper()
		origin := strings.TrimSuffix(b.phoneURL, "/")
		if admin {
			origin = "http://" + b.local
		}
		req := httptest.NewRequest("POST", origin+"/api/"+cmd, strings.NewReader(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("X-VoiceDrop", "1")
		if token != nil {
			req.AddCookie(token)
		}
		w := httptest.NewRecorder()
		b.handler(admin).ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s got %d want %d %s", cmd, w.Code, want, w.Body.String())
		}
		for _, v := range w.Result().Cookies() {
			token = v
		}
		var data map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatalf("%s 响应格式错误 %v", cmd, err)
		}
		return data
	}
	call(false, "send", "{}", 401)
	call(false, "approve", "{}", 401)
	call(false, "pair", "{}", 403)
	status := call(true, "status", "{}", 200)
	b.receipt("已请求粘贴图片和文字")
	receipt := call(true, "status", "{}", 200)
	if receipt["last"] != "已请求粘贴图片和文字" || receipt["lastUntil"] == nil {
		t.Fatal("缺少电脑端回执或过期时间")
	}
	if call(true, "status", "{}", 200)["lastUntil"] != receipt["lastUntil"] {
		t.Fatal("轮询延长了回执显示时间")
	}
	b.lastUntil = time.Now().Add(-time.Second)
	expired := call(true, "status", "{}", 200)
	if expired["last"] != "" || expired["lastUntil"] != nil || b.last != "" {
		t.Fatal("管理页仍能读到过期的回执")
	}
	pair := call(false, "pair", `{"code":"`+status["code"].(string)+`"}`, 200)
	if token == nil || token.Secure != secure || !token.HttpOnly || token.SameSite != http.SameSiteStrictMode {
		t.Fatal("pairing cookie mode")
	}
	call(false, "status", "{}", 202)
	call(true, "approve", `{"id":"`+deviceID(b.pending)+`","code":"`+pair["pending"].(string)+`"}`, 200)
	phone := call(false, "status", "{}", 200)
	for _, field := range []string{"devices", "inbox", "code", "recent", "pendingName", "fingerprint"} {
		if _, ok := status[field]; !ok {
			t.Errorf("管理页缺少字段 %s", field)
		}
		if _, ok := phone[field]; ok {
			t.Errorf("手机状态包含管理字段 %s", field)
		}
	}
	original := token.Name
	b = newBridge(b.dir, b.local, b.mobile, !secure)
	call(false, "status", "{}", 401)
	token.Name = b.auth.Name
	call(false, "status", "{}", 401)
	token.Name = original
	b = newBridge(b.dir, b.local, b.mobile, secure)
	call(false, "status", "{}", 200)
	call(true, "pause", "{}", 200)
	call(false, "send", "{}", 409)
	call(true, "revoke", "{}", 200)
	call(false, "status", "{}", 401)
}

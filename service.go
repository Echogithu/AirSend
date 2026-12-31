package main

import (
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/lxn/win"
)

//go:embed LICENSE web/desk.html web/phone.html web/outbox.js web/inbox.js web/share.css web/app.js web/desktop.js web/attachments.js web/theme.js web/i18n.js web/en.js web/clipboard.js web/style.css web/manifest.webmanifest web/icon.png
var pages embed.FS

type object map[string]any

type commandInput struct {
	Code, Text, ID, Lock, Window, Folder string
	Temporary, Enable                    bool
	Fixed                                bool
}

type bridge struct {
	outgoing, result               *offer
	preparing                      bool
	resultUntil                    time.Time
	customLaunch                   bool
	networkName                    string
	scope                          string
	generation                     uint64
	temporaryOnly, rememberDefault bool
	temporary                      map[string]string
	networkState                   string
	prefs                          preferences
	lastSeen                       map[string]time.Time
	homeNetwork, pendingName       string
	settingsError, allowLogin      bool
	fingerprint                    string
	name, alias, notice            string
	offline                        bool
	currentIP                      func() bool
	sync.Mutex
	dir, local, mobile, phoneURL string
	auth                         http.Cookie
	devices                      map[string]int64
	pending, pin, code           string
	expires, until, blocked      time.Time
	attempts                     int
	paused, stopping             bool
	target                       *Target
	lockID                       string
	seen                         map[string]time.Time
	last                         string
	lastUntil                    time.Time
	upload                       chan bool
	receiving                    *fileTransfer
	recent                       []fileReceipt
	exit                         func()
}

// 管理页只短暂显示新回执。轮询和重新打开页面都不能延长显示时间。
// 调用方持有 bridge 锁。
func (b *bridge) receipt(message string) {
	b.last = message
	b.lastUntil = time.Now().Add(3500 * time.Millisecond)
}

func number() string {
	n, e := rand.Int(rand.Reader, big.NewInt(100000000))
	if e != nil {
		panic(e)
	}
	return fmt.Sprintf("%08d", n)
}
func secret() string         { var v [32]byte; rand.Read(v[:]); return hex.EncodeToString(v[:]) }
func digest(v string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(v))) }
func newBridge(dir, local, mobile string, https bool) *bridge {
	scheme := "http://"
	auth := http.Cookie{Name: "voicedrop-lan", Path: "/api/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 90 * 86400}
	if https {
		scheme = "https://"
		auth.Name, auth.Path, auth.Secure = "__Host-voice", "/", true
	}
	b := &bridge{rememberDefault: true, dir: dir, local: local, mobile: mobile, phoneURL: scheme + mobile + "/", auth: auth, devices: map[string]int64{}, temporary: map[string]string{}, seen: map[string]time.Time{}, upload: make(chan bool, 1)}
	if raw, e := os.ReadFile(filepath.Join(dir, "devices.json")); e == nil {
		var devices map[string]int64
		if json.Unmarshal(raw, &devices) == nil {
			for k, exp := range devices {
				if exp > time.Now().Unix() {
					b.devices[k] = exp
				}
			}
		}
	}
	b.loadPreferences()
	b.renew()
	return b
}
func (b *bridge) renew() { b.code = number(); b.expires = time.Now().Add(5 * time.Minute) }
func (b *bridge) save() error {
	p := filepath.Join(b.dir, "devices.json")
	saved := maps.Clone(b.devices)
	for k := range b.temporary {
		delete(saved, k)
	}
	data, _ := json.Marshal(saved)
	if e := os.WriteFile(p+".new", data, 0600); e != nil {
		return e
	}
	return os.Rename(p+".new", p)
}
func reply(w http.ResponseWriter, status int, data object) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
func fail(w http.ResponseWriter, status int, msg string) { reply(w, status, object{"error": msg}) }

// 保留旧版 HTTPS 的授权摘要。局域网明文凭据即使改名也不能在 HTTPS 下使用。
func (b *bridge) deviceKey(token string) string {
	if b.auth.Secure {
		return digest(token)
	}
	return "lan:" + digest(token)
}

// 旧授权只在原先确认的网络使用。新授权按网络隔离，包括同一 .local 地址的浏览器 Cookie。
func (b *bridge) onNetwork(key string) bool {
	_, scope, _ := strings.Cut(key, "@")
	return scope == b.scope
}

func (b *bridge) handler(admin bool) http.Handler {
	auth, generation := b.auth, b.generation
	suffix := ""
	if b.scope != "" {
		auth.Name += "-" + b.scope[:16]
		suffix = "@" + b.scope
	}
	host, origin, alias := b.mobile, strings.TrimSuffix(b.phoneURL, "/"), b.alias
	if admin {
		host, origin = b.local, "http://"+b.local
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		expected := origin
		if !admin && alias != "" && strings.EqualFold(r.Host, alias) {
			expected = "http://" + alias
		} else if r.Host != host || host == "" {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" && r.URL.Path != "/" {
			http.Error(w, "Forbidden", 403)
			return
		}
		cookie, _ := r.Cookie(auth.Name)
		key := ""
		if cookie != nil {
			key = b.deviceKey(cookie.Value) + suffix
		}
		if !admin && r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/api/download/") {
			b.download(w, r, key, generation)
			return
		}
		if r.Method == "GET" || r.Method == "HEAD" {
			name := r.URL.Path
			switch name {
			case "/":
				name = "/phone.html"
				if admin {
					name = "/desk.html"
				}
			case "/LICENSE":
				if !admin {
					http.NotFound(w, r)
					return
				}
				data, _ := pages.ReadFile("LICENSE")
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.Write(data)
				return
			case "/limits.js":
				w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
				fmt.Fprintf(w, "const limits=Object.freeze({text:%d,image:%d,file:%d,paste:%d,originals:%d,files:%d,pixels:%d})", textLimit, imageLimit, fileLimit, pasteCount, originalCount, fileCount, pixelLimit)
				return
			case "/outbox.js", "/inbox.js", "/share.css", "/i18n.js", "/en.js", "/clipboard.js", "/desktop.js", "/attachments.js", "/app.js", "/theme.js", "/style.css", "/icon.png", "/manifest.webmanifest":
			default:
				http.NotFound(w, r)
				return
			}
			data, e := pages.ReadFile("web" + name)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", map[string]string{".html": "text/html; charset=utf-8", ".css": "text/css", ".js": "text/javascript", ".png": "image/png", ".webmanifest": "application/manifest+json"}[filepath.Ext(name)])
			w.Write(data)
			return
		}
		if r.Method != "POST" || r.Header.Get("X-VoiceDrop") != "1" || r.Header.Get("Origin") != expected || !strings.HasPrefix(r.URL.Path, "/api/") {
			fail(w, 403, "请从原页面操作")
			return
		}
		cmd := strings.TrimPrefix(r.URL.Path, "/api/")
		if admin && cmd == "offer" {
			b.createOffer(w, r)
			return
		}
		if (cmd == "file" || cmd == "image" || cmd == "copyImage") && !admin {
			b.receive(w, r, key, cmd)
			return
		}
		start := time.Now()
		var input commandInput
		raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if e != nil || json.Unmarshal(raw, &input) != nil {
			fail(w, 400, "请求格式有误")
			return
		}
		if admin && cmd == "diagnose" {
			b.diagnose(w, r)
			return
		}
		if admin && cmd == "update" {
			checkUpdate(w)
			return
		}
		if admin && cmd == "inbox" {
			b.showInbox(w, input.Text)
			return
		}
		if admin && cmd == "chooseFolder" {
			chooseFolder(w)
			return
		}
		// 枚举网卡可能耗时，不能让控制台轮询占用粘贴和锁定所需的互斥锁。
		valid := true
		if admin && cmd == "status" && b.currentIP != nil {
			valid = b.currentIP()
		}
		instant := cmd == "send" || cmd == "copy" || cmd == "lock"
		if instant {
			if !b.TryLock() {
				fail(w, 409, "电脑正在处理其他请求，请稍后再试")
				return
			}
		} else {
			b.Lock()
		}
		defer b.Unlock()
		now := time.Now()
		if b.stopping {
			fail(w, 409, "轻送正在更新，请稍后再试")
			return
		}
		if instant && len(b.upload) > 0 {
			fail(w, 409, "文件传输中，请稍后再试")
			return
		}
		if instant && (r.Context().Err() != nil || now.Sub(start) > 2*time.Second) {
			fail(w, 409, "操作已过期，请重新确认")
			return
		}
		if now.After(b.until) {
			b.pending = ""
			b.pin = ""
		}
		if admin {
			b.handleAdmin(w, cmd, input, valid, now)
			return
		}
		if generation != b.generation || b.offline {
			fail(w, 409, "网络已改变，请重新确认")
			return
		}
		if cmd == "pair" {
			if now.Before(b.blocked) {
				fail(w, 429, "尝试过多，请稍后再试")
				return
			}
			if input.Code != b.code || now.After(b.expires) {
				b.attempts++
				if b.attempts >= 6 {
					b.blocked = now.Add(time.Minute)
					b.attempts = 0
					b.renew()
				}
				fail(w, 403, "配对码有误或已失效，请查看电脑")
				return
			}
			b.attempts = 0
			b.renew()
			token := secret()
			b.pending = b.deviceKey(token) + suffix
			b.pendingName = platformName(r.UserAgent())
			b.pin = number()[:4]
			b.until = now.Add(2 * time.Minute)
			session := auth
			session.Value = token
			http.SetCookie(w, &session)
			reply(w, 200, object{"pending": b.pin})
			return
		}
		if key != "" && key == b.pending && cmd == "status" {
			reply(w, 202, object{"pending": b.pin})
			return
		}
		if !b.onNetwork(key) || b.devices[key] <= now.Unix() {
			fail(w, 401, "请先配对")
			return
		}
		if cmd == "status" {
			o := b.offerStatus(key, now)
			b.lastSeen[key] = now
			if o != nil && o == b.outgoing && o.State == "sending" && input.ID == o.ID {
				o.State = "waiting"
			}
			f := foreground()
			reply(w, 200, object{"offer": o, "name": b.displayName(), "paused": b.paused, "app": f.Name, "window": f.stamp(), "target": b.target, "lock": b.lockID, "away": b.target != nil && *b.target != f})
			return
		}
		switch cmd {
		case "openOffer", "declineOffer", "copiedOffer", "finishOffer":
			b.respondOffer(w, key, cmd, input.ID, now)
			return
		}
		if b.paused {
			fail(w, 409, "电脑已暂停接收")
			return
		}
		switch cmd {
		case "lock":
			t := foreground()
			if _, e := ready(t); e != nil {
				fail(w, 409, e.Error())
				return
			}
			b.target = &t
			b.lockID = secret()
		case "follow":
			b.target = nil
			b.lockID = ""
		case "copy", "send":
			if cmd == "send" && input.Lock != b.lockID {
				fail(w, 409, "窗口设置已变化，请核对后再发")
				return
			}
			if !b.once(input.ID) {
				fail(w, 409, "请求重复或无效，请先核对电脑")
				return
			}
			if r.Context().Err() != nil {
				fail(w, 409, "请求已取消")
				return
			}
			dest := b.target
			if cmd == "send" && input.Window != "" {
				t := foreground()
				if input.Window != t.stamp() || (dest != nil && *dest != t) {
					fail(w, 409, "目标窗口已切换或不在前台，请核对后再贴")
					return
				}
				dest = &t
			}
			msg, e := deliver(input.Text, dest, cmd == "copy")
			if e != nil {
				code := 409
				if errors.Is(e, errUncertain) {
					code = 502
				}
				fail(w, code, e.Error())
				return
			}
			b.receipt(msg)
			reply(w, 200, object{"msg": msg})
			return
		default:
			fail(w, 404, "无此操作")
			return
		}
		reply(w, 200, object{"ok": true, "lock": b.lockID})
	})
}
func (b *bridge) once(id string) bool {
	now := time.Now()
	for k, t := range b.seen {
		if now.After(t) {
			delete(b.seen, k)
		}
	}
	if len(id) < 12 || len(id) > 80 || len(b.seen) > 4096 || !b.seen[id].IsZero() {
		return false
	}
	b.seen[id] = now.Add(10 * time.Minute)
	return true
}
func (b *bridge) receive(w http.ResponseWriter, r *http.Request, key, cmd string) {
	b.Lock()
	allowed := b.canReceive(key) && b.once(r.Header.Get("X-Request-ID"))
	locked, lockID := b.target, b.lockID
	if !allowed {
		b.Unlock()
		fail(w, 403, "接收已暂停、请求重复或授权失效")
		return
	}
	select {
	case b.upload <- true:
		b.Unlock()
		defer func() { <-b.upload }()
	default:
		b.Unlock()
		fail(w, 409, "正在接收其他文件")
		return
	}
	if cmd == "copyImage" {
		b.copyImage(w, r, key, copyToPC)
		return
	}
	paste := cmd == "image"
	var target Target
	var focus win.HWND
	if paste {
		target = foreground()
		if r.Header.Get("X-Window") == "" || r.Header.Get("X-Window") != target.stamp() || r.Header.Get("X-Lock") != lockID || locked != nil && *locked != target {
			fail(w, 409, "窗口已切换，请回到目标应用再粘贴")
			return
		}
		var err error
		focus, err = ready(target)
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		if class(focus) == "edit" {
			fail(w, 409, "当前是纯文本框，请切换到支持图片的应用")
			return
		}
	}
	if paste {
		text, frames, e := imagePlan(r.Body, r.ContentLength, r.Header.Get("X-Text-Bytes"), r.Header.Get("X-Image-Bytes"))
		if e != nil {
			fail(w, 400, e.Error())
			return
		}
		var msg string
		for i, length := range frames {
			frame := make([]byte, length)
			if _, err := io.ReadFull(r.Body, frame); err != nil {
				fail(w, 502, fmt.Sprintf("传输中断，已请求粘贴 %d 张，请核对电脑", i))
				return
			}
			caption := ""
			if i == len(frames)-1 {
				caption = text
			}
			parts, e := prepareImage(frame)
			code := 400
			if e == nil {
				b.Lock()
				code = 409
				if !b.canReceive(key) || b.lockID != lockID || r.Context().Err() != nil {
					parts.free()
					e = errors.New("连接或窗口设置已变化，未继续粘贴")
				} else {
					msg, e = deliverImage(r.Context(), parts, target, focus, caption)
					if e == nil && len(frames) > 1 {
						msg = fmt.Sprintf("已请求粘贴 %d/%d 张到 %s，请核对电脑", i+1, len(frames), target.Name)
						if caption != "" {
							msg = fmt.Sprintf("已请求粘贴 %d 张图片和文字到 %s，请核对电脑", len(frames), target.Name)
						}
					}
					if e == nil && i == len(frames)-1 {
						b.receipt(msg)
					}
				}
				b.Unlock()
			}
			if e != nil {
				if i > 0 || errors.Is(e, errUncertain) {
					code = 502
				}
				if len(frames) > 1 {
					if i == 0 {
						e = fmt.Errorf("第 1/%d 张遇到问题。%w", len(frames), e)
					} else {
						e = fmt.Errorf("第 %d/%d 张遇到问题，前 %d 张已请求粘贴。%w", i+1, len(frames), i, e)
					}
				}
				fail(w, code, e.Error())
				return
			}
		}
		reply(w, 200, object{"msg": msg})
		return
	}
	b.receiveFile(w, r, key, copyToPC)
}

func safeName(name string) (string, error) {
	base, _, _ := strings.Cut(name, ".")
	if !filepath.IsLocal(strings.TrimSpace(base)) || !filepath.IsLocal(name) || filepath.Base(name) != name || strings.ContainsAny(name, "\\/<>:\"|?*\x00") || len(name) > 200 || strings.Trim(name, " .") != name || name == "" {
		return "", errors.New("无效名称")
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".msi", ".bat", ".com", ".cmd", ".scr", ".vbs", ".js", ".ps1", ".lnk", ".url", ".hta", ".reg", ".scf", ".pif", ".cpl", ".dll", ".chm", ".inf", ".wsf", ".msp", ".gadget", ".application", ".library-ms", ".search-ms", ".vbe", ".jse", ".wsh":
		name += ".blocked"
	}
	return name, nil
}

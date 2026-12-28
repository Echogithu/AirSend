package main

import (
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"syscall"
)

// 一个监视循环负责手机监听器的生命周期。控制台和配对数据不随网卡重建。
type mobileService struct {
	b      *bridge
	port   int
	active string
	server *http.Server
	ended  chan struct{}
}

func (m *mobileService) stop() {
	if m.server != nil {
		m.server.Close()
		<-m.ended
		m.server = nil
	}
	m.active = ""
	b := m.b
	b.Lock()
	defer b.Unlock()
	if b.mobile != "" {
		b.pending, b.pin, b.lockID = "", "", ""
		b.target = nil
		b.renew()
	}
	b.offline = true
	if b.receiving != nil {
		b.receiving.stop()
	}
	b.mobile, b.phoneURL, b.alias, b.fingerprint = "", "", "", ""
	b.notice = "等待家庭网络，连接后自动恢复"
}

func (m *mobileService) update(lan *net.IPNet) {
	if m.server != nil && lan != nil && m.active == lan.String() {
		select {
		case <-m.ended:
		default:
			return
		}
	}
	m.stop()
	if lan == nil {
		return
	}
	b := m.b
	addr := fmt.Sprintf("%s:%d", lan.IP, m.port)
	var ln net.Listener
	var err error
	scheme, fingerprint := "http://", ""
	if b.auth.Secure {
		scheme = "https://"
		pair, e := certificate(b.dir, lan.IP)
		if e == nil {
			ln, err = listenMobile(addr, &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}})
			fingerprint = fmt.Sprintf("%X", sha256.Sum256(pair.Certificate[0]))
		} else {
			err = e
		}
	} else {
		ln, err = net.Listen("tcp4", addr)
	}
	if err != nil {
		b.Lock()
		b.networkState = "failed"
		b.notice = "手机连接服务启动失败，正在重试。请检查端口或证书。"
		if errors.Is(err, syscall.Errno(10048)) || errors.Is(err, syscall.Errno(10013)) {
			b.networkState = "port"
			b.notice = "接收端口被占用或受限。请关闭其他接收程序，轻送会自动重试。"
		}
		b.Unlock()
		return
	}
	addr = ln.Addr().String()
	phoneURL := scheme + addr + "/"
	alias := ""
	if !b.auth.Secure && !lan.IP.IsLoopback() && validLabel(b.name) {
		alias = fmt.Sprintf("%s.local:%d", strings.ToLower(b.name), ln.Addr().(*net.TCPAddr).Port)
	}
	b.Lock()
	b.homeNetwork = (&net.IPNet{IP: lan.IP.Mask(lan.Mask), Mask: lan.Mask}).String()
	b.mobile, b.phoneURL, b.alias, b.fingerprint = addr, phoneURL, alias, fingerprint
	b.offline, b.notice = false, ""
	b.Unlock()
	phone := b.handler(false)
	srv := server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !lan.Contains(net.ParseIP(host)) || (r.Host != addr && (alias == "" || !strings.EqualFold(r.Host, alias))) {
			http.Error(w, "LAN only", 403)
			return
		}
		if b.auth.Secure && r.TLS == nil {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Connection", "close")
			if (r.Method == "GET" || r.Method == "HEAD") && r.URL.Path == "/" {
				w.Header().Set("Location", phoneURL)
				w.WriteHeader(http.StatusFound)
			} else {
				http.Error(w, "HTTPS required", 403)
			}
			return
		}
		phone.ServeHTTP(w, r)
	}))
	ended := make(chan struct{})
	m.active, m.server, m.ended = lan.String(), srv, ended
	go func() { defer close(ended); srv.Serve(ln) }()
}

func validLabel(s string) bool {
	if len(s) == 0 || len(s) > 63 || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	for _, c := range strings.ToLower(s) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// 仅在管理页确认过的专用网络上开放端口。回环用于本机测试。
func (m *mobileService) inspect(lan *net.IPNet, id string, category int32, name string) {
	b := m.b
	state, description, candidate := "ready", "", ""
	b.Lock()
	previous := b.prefs.TrustedNetwork
	b.Unlock()
	switch {
	case lan == nil:
		state, description = "offline", "未连到可用的局域网。请检查电脑网络和启动时指定的家庭网段。"
	case lan.IP.IsLoopback():
	case id == "":
		state, description = "unknown", "无法识别当前网络。请检查 Windows 网络连接，轻送会自动重试。"
	case category != 1:
		state, description = "public", "仅在专用网络接收。请连回家庭网络，勿在公共 Wi-Fi 上启用。"
	default:
		key := digest(id + "|" + lan.IP.Mask(lan.Mask).String() + "/" + lan.Mask.String())
		if previous != key {
			state, description, candidate = "confirm", "仅在自己的家庭网络中允许。", key
			if !b.auth.Secure {
				description += "连接未加密。"
			}
		}
	}
	if state != "ready" {
		m.update(nil)
		b.Lock()
		b.candidate, b.networkState, b.notice, b.networkName = candidate, state, description, name
		b.Unlock()
		return
	}
	b.Lock()
	b.candidate, b.networkState, b.networkName = "", "ready", name
	b.Unlock()
	m.update(lan)
}

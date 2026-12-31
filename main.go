package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"
)

func openLocal(url string) bool {
	return win.ShellExecute(0, wide("open"), wide(url), nil, nil, win.SW_SHOWNORMAL)
}
func warn(s string) { win.MessageBox(0, wide(s), wide("轻送 AirSend"), win.MB_ICONWARNING) }
func certificate(dir string, ip net.IP) (tls.Certificate, error) {
	file := filepath.Join(dir, "receiver.pem")
	if pair, e := tls.LoadX509KeyPair(file, file); e == nil && pair.Leaf != nil && pair.Leaf.VerifyHostname(ip.String()) == nil && time.Until(pair.Leaf.NotAfter) > 24*time.Hour {
		return pair, nil
	}
	priv, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return tls.Certificate{}, e
	}
	sn, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if e != nil {
		return tls.Certificate{}, e
	}
	cert := &x509.Certificate{SerialNumber: sn, Subject: pkix.Name{CommonName: "AirSend"}, IPAddresses: []net.IP{ip}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &priv.PublicKey, priv)
	if e != nil {
		return tls.Certificate{}, e
	}
	key, e := x509.MarshalECPrivateKey(priv)
	if e != nil {
		return tls.Certificate{}, e
	}
	buf := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	buf = append(buf, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: key})...)
	if e = os.WriteFile(file, buf, 0600); e != nil {
		return tls.Certificate{}, e
	}
	return tls.X509KeyPair(buf, buf)
}
func network(addr string, home *net.IPNet) (*net.IPNet, int) {
	list, e := net.Interfaces()
	if e != nil {
		return nil, 0
	}
	var best uint32
	windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetBestInterface").Call(0x01010101, uintptr(unsafe.Pointer(&best)))
	var candidate *net.IPNet
	var index int
	for _, it := range list {
		if it.Flags&net.FlagUp == 0 || strings.Contains(strings.ToLower(it.Name), "vethernet") && addr == "" {
			continue
		}
		addrs, _ := it.Addrs()
		for _, v := range addrs {
			n, ok := v.(*net.IPNet)
			if !ok || n.IP.To4() == nil || !n.IP.IsPrivate() && !(addr == "127.0.0.1" && n.IP.IsLoopback()) {
				continue
			}
			if home != nil && !home.Contains(n.IP) {
				continue
			}
			if addr != "" {
				if n.IP.String() == addr {
					return n, it.Index
				}
				continue
			}
			if uint32(it.Index) == best {
				return n, it.Index
			}
			if candidate == nil {
				candidate = n
				index = it.Index
			}
		}
	}
	return candidate, index
}
func server(handler http.Handler) *http.Server {
	return &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 90 * time.Second, WriteTimeout: 95 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
}

// 老用户沿用原目录，避免升级后丢失配对、收件夹和证书。
func defaultDataDir(root string) string {
	legacy := filepath.Join(root, "VoiceDrop")
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		return legacy
	}
	return filepath.Join(root, "AirSend")
}

func start() error {
	ip := flag.String("ip", "", "本机局域网 IPv4")
	port := flag.Int("port", 18765, "手机端口")
	localPort := flag.Int("local", 18766, "管理端口")
	data := flag.String("data", defaultDataDir(os.Getenv("LOCALAPPDATA")), "数据目录")
	quiet := flag.Bool("quiet", false, "不打开浏览器")
	https := flag.Bool("https", false, "启用自签名 HTTPS，默认使用可信局域网 HTTP")
	homeArg := flag.String("home", "", "仅在指定家庭 IPv4 网段接收")
	maint := flag.String("maintenance", "", "安装器操作")
	target := flag.String("target", "", "安装目标")
	login := flag.Bool("login", false, "登录启动")
	flag.Parse()
	if *maint != "" {
		os.Exit(maintenance(*maint, *target, *localPort))
	}
	if *login {
		*quiet = true
	}
	var home *net.IPNet
	if *homeArg != "" {
		_, n, err := net.ParseCIDR(*homeArg)
		if err != nil || n.IP.To4() == nil || !n.IP.IsPrivate() {
			return errors.New("请指定家庭 IPv4 网段")
		}
		home = n
	}
	if *ip != "" && net.ParseIP(*ip).To4() == nil {
		return errors.New("手机端地址需要 IPv4")
	}
	if *port < 1 || *port > 65535 || *localPort < 1 || *localPort > 65535 {
		return errors.New("端口无效")
	}
	local := fmt.Sprintf("127.0.0.1:%d", *localPort)
	dashboard := "http://" + local + "/"
	control, e := net.Listen("tcp4", local)
	if e != nil {
		c := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		if resp, err := c.Get(dashboard); err == nil {
			resp.Body.Close()
			if resp.Header.Get("X-VoiceDrop") == "local" {
				if !*quiet {
					openLocal(dashboard)
				}
				return nil
			}
		}
		return fmt.Errorf("本机管理端口被占用：%w", e)
	}
	defer control.Close()
	if e = os.MkdirAll(*data, 0700); e != nil {
		return e
	}
	b := newBridge(*data, local, "", *https)
	b.offline = true
	b.customLaunch = *https || *homeArg != "" || (*localPort == 18766 && (*ip != "" || *port != 18765 || *data != defaultDataDir(os.Getenv("LOCALAPPDATA"))))
	b.name, _ = os.Hostname()
	b.allowLogin = *data == defaultDataDir(os.Getenv("LOCALAPPDATA")) && *ip == "" && *port == 18765 && *localPort == 18766
	mobile := &mobileService{b: b, port: *port}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	refreshLAN := func() {
		lan, index := network(*ip, home)
		if lan != nil && lan.IP.IsLoopback() {
			mobile.update(lan)
			return
		}
		if lan == nil {
			mobile.inspect(lan, "", -1, "")
			return
		}
		id, category, name := readProfile(index)
		mobile.inspect(lan, id, category, name)
	}
	admin := b.handler(true)

	pc := server(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-VoiceDrop", "local")
		admin.ServeHTTP(w, r)
	}))
	if *login && b.prefs.OpenAtLogin {
		*quiet = false
	}
	return tray(dashboard, *quiet, b, func() {
		refreshLAN()
		go func() {
			tick := time.NewTicker(time.Hour)
			defer tick.Stop()
			for {
				cleanPhotoCache(*data, time.Now())
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
				}
			}
		}()
		go func() {
			if err := pc.Serve(control); err != nil && err != http.ErrServerClosed {
				warn("电脑管理页已中断")
				b.exit()
			}
		}()
		go func() {
			defer close(done)
			defer mobile.stop()
			tick := time.NewTicker(time.Second)
			defer tick.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
					b.Lock()
					b.checkOffer(time.Now())
					b.Unlock()
					refreshLAN()
				}
			}
		}()
	}, func() {
		cancel()
		shutdown, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		pc.Shutdown(shutdown)
		select {
		case <-done:
		case <-shutdown.Done():
		}
	})
}
func main() {
	if e := start(); e != nil {
		warn(e.Error())
	}
}
func tray(url string, quiet bool, b *bridge, serve, stop func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	taskbar := win.RegisterWindowMessage(wide("TaskbarCreated"))
	var icon win.NOTIFYICONDATA
	const event = win.WM_APP + 7
	app := win.GetModuleHandle(nil)
	proc := func(h win.HWND, msg uint32, w, l uintptr) uintptr {
		switch msg {
		case taskbar:
			win.Shell_NotifyIcon(0, &icon)
		case event:
			if l == win.WM_LBUTTONUP {
				openLocal(url)
			}
			if l == win.WM_RBUTTONUP {
				menu := win.CreatePopupMenu()
				defer win.DestroyMenu(menu)
				b.Lock()
				paused := b.paused
				b.Unlock()
				toggle := "暂停接收"
				if paused {
					toggle = "恢复接收"
				}
				for i, v := range []string{"打开轻送", "显示二维码", "打开收件夹", "", toggle, "", "设置", "检查更新", "退出轻送"} {
					flags := uintptr(0)
					if v == "" {
						flags = 0x800
					}
					user.NewProc("AppendMenuW").Call(uintptr(menu), flags, uintptr(i+1), uintptr(unsafe.Pointer(wide(v))))
				}
				var p win.POINT
				win.GetCursorPos(&p)
				win.SetForegroundWindow(h)
				switch win.TrackPopupMenu(menu, 0x102, p.X, p.Y, 0, h, nil) {
				case 1:
					openLocal(url)
				case 5:
					b.Lock()
					b.togglePause()
					b.Unlock()
				case 3:
					b.Lock()
					folder := b.inbox()
					b.Unlock()
					if _, err := revealInbox(folder, ""); err != nil {
						warn("无法打开收件夹")
					}
				case 2:
					openLocal(url + "#pair")
				case 7:
					openLocal(url + "#settings")
				case 8:
					openLocal(url + "#update")
				case 9:
					win.PostQuitMessage(0)
				}
			}
			return 0
		case win.WM_CLOSE:
			win.PostQuitMessage(0)
			return 0
		}
		return win.DefWindowProc(h, msg, w, l)
	}
	var wc win.WNDCLASSEX
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	wc.HInstance = app
	wc.LpfnWndProc = windows.NewCallback(proc)
	wc.LpszClassName = wide("AirSendTray")
	if win.RegisterClassEx(&wc) == 0 {
		return errors.New("无法创建托盘")
	}
	h := win.CreateWindowEx(0, wc.LpszClassName, wide("轻送"), 0, 0, 0, 0, 0, 0, 0, app, nil)
	if h == 0 {
		return errors.New("无法创建控制窗口")
	}
	defer win.DestroyWindow(h)
	icon.CbSize = uint32(unsafe.Sizeof(icon))
	icon.HWnd = h
	icon.UID = 1
	icon.UFlags = 7
	icon.UCallbackMessage = event
	png, _ := pages.ReadFile("web/icon.png")
	if len(png) > 0 {
		v, _, _ := user.NewProc("CreateIconFromResourceEx").Call(uintptr(unsafe.Pointer(&png[0])), uintptr(len(png)), 1, 0x30000, 32, 32, 0)
		icon.HIcon = win.HICON(v)
	}
	if icon.HIcon == 0 {
		v, _, _ := user.NewProc("LoadIconW").Call(0, 32512)
		icon.HIcon = win.HICON(v)
	}
	title, _ := windows.UTF16FromString("轻送 AirSend · 打开配对和收件夹")
	copy(icon.SzTip[:], title)
	if !win.Shell_NotifyIcon(0, &icon) {
		return errors.New("无法添加托盘图标")
	}
	defer win.Shell_NotifyIcon(2, &icon)
	b.exit = func() { win.PostMessage(h, win.WM_CLOSE, 0, 0) }
	serve()
	defer stop()
	if !quiet {
		openLocal(url)
	}
	var m win.MSG
	for win.GetMessage(&m, 0, 0, 0) > 0 {
		win.TranslateMessage(&m)
		win.DispatchMessage(&m)
	}
	return nil
}

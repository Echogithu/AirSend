package main

import (
	"encoding/json"
	"errors"
	"github.com/lxn/win"
	"golang.org/x/sys/windows"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/sys/windows/registry"
)

const version = "0.5.0-beta.2"

type preferences struct {
	OpenAtLogin    bool
	TrustedNetwork string // 仅用于匹配旧版配对
	Computer       string
	Folder         string
	Labels         map[string]string
}

func (b *bridge) loadPreferences() {
	b.lastSeen = make(map[string]time.Time)
	raw, err := os.ReadFile(filepath.Join(b.dir, "settings.json"))
	if os.IsNotExist(err) {
		return
	}
	if err != nil || json.Unmarshal(raw, &b.prefs) != nil {
		b.prefs = preferences{}
		b.settingsError = true
	}
}
func (b *bridge) displayName() string {
	if b.prefs.Computer != "" {
		return b.prefs.Computer
	}
	return b.name
}
func (b *bridge) inbox() string {
	if b.prefs.Folder != "" {
		return filepath.Join(b.prefs.Folder, "AirSend 收件夹")
	}
	return filepath.Join(b.dir, "Inbox")
}
func (b *bridge) updateSettings(p preferences) error {
	if b.settingsError {
		return errors.New("设置文件无法读取，已保留原文件")
	}
	file := filepath.Join(b.dir, "settings.json")
	data, e := json.Marshal(p)
	if e != nil || os.WriteFile(file+".new", data, 0600) != nil || os.Rename(file+".new", file) != nil {
		return errors.New("设置未保存，请检查数据目录")
	}
	if b.prefs.Folder != p.Folder {
		b.recent = nil
	}
	b.prefs = p
	return nil
}
func validLabelText(s string) bool {
	return utf8.RuneCountInString(s) <= 32 && strings.IndexFunc(s, unicode.IsControl) < 0
}
func (b *bridge) configure(computer, folder string) error {
	p := b.prefs
	p.Computer = strings.TrimSpace(computer)
	if !validLabelText(p.Computer) {
		return errors.New("电脑名称最多 32 个字")
	}
	folder = strings.TrimSpace(folder)
	if folder != p.Folder {
		if len(b.upload) > 0 {
			return errors.New("传输结束后再更换收件夹")
		}
		if folder != "" {
			folder = filepath.Clean(folder)
			if !filepath.IsAbs(folder) || len(filepath.VolumeName(folder)) != 2 || strings.ContainsAny(folder[2:], ":*?<>\"|") {
				return errors.New("请输入电脑上的本地文件夹路径")
			}
			info, err := os.Stat(folder)
			if err != nil || !info.IsDir() {
				return errors.New("找不到该文件夹，请先在电脑上创建")
			}
			dest := filepath.Join(folder, "AirSend 收件夹")
			if err = os.MkdirAll(dest, 0700); err != nil {
				return errors.New("无法创建收件夹，请选择可写目录")
			}
		}
		p.Folder = folder
	}
	return b.updateSettings(p)
}

// 浏览器仅见用于管理的 ID，不返回凭据及其授权摘要。
func deviceID(key string) string { return digest("device:" + key)[:16] }

type pairedDevice struct {
	ID, Name            string
	Online, CurrentMode bool
	Expires             int64
}

func (b *bridge) devicesView(now time.Time) []pairedDevice {
	list := []pairedDevice{}
	for key, expiry := range b.devices {
		if expiry <= now.Unix() {
			continue
		}
		id := deviceID(key)
		name := b.prefs.Labels[id]
		if temp, ok := b.temporary[key]; ok {
			name = temp
		}
		if name == "" {
			name = "设备 " + strings.ToUpper(id[:4])
		}
		online := now.Sub(b.lastSeen[key]) < 8*time.Second && !b.offline || b.receiving != nil && b.receiving.owner == key
		list = append(list, pairedDevice{id, name, online, b.onNetwork(key) && strings.HasPrefix(key, "lan:") != b.auth.Secure, expiry})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Expires != list[j].Expires {
			return list[i].Expires > list[j].Expires
		}
		return list[i].ID < list[j].ID
	})
	return list
}
func (b *bridge) manageDevice(id, name string, remove bool) error {
	name = strings.TrimSpace(name)
	for k, exp := range b.devices {
		if deviceID(k) != id || exp <= time.Now().Unix() {
			continue
		}
		_, temporary := b.temporary[k]
		if remove {
			delete(b.devices, k)
			if !temporary {
				if err := b.save(); err != nil {
					b.devices[k] = exp
					return errors.New("未能保存撤销操作")
				}
			}
			if b.receiving != nil && b.receiving.owner == k {
				b.receiving.stop()
			}
			if b.outgoing != nil && b.outgoing.key == k {
				b.endOffer("removed")
			}
			delete(b.lastSeen, k)
			b.renew()
		} else if !validLabelText(name) {
			return errors.New("设备名称最多 32 个字")
		}
		if temporary {
			if remove {
				delete(b.temporary, k)
			} else {
				b.temporary[k] = name
			}
			return nil
		}
		p := b.prefs
		p.Labels = maps.Clone(p.Labels)
		if p.Labels == nil {
			p.Labels = make(map[string]string)
		}
		if name == "" || remove {
			delete(p.Labels, id)
		} else {
			p.Labels[id] = name
		}
		if err := b.updateSettings(p); err != nil {
			if remove {
				return errors.New("已解除配对，但本地备注清理失败")
			}
			return err
		}
		return nil
	}
	return errors.New("该设备已不在配对列表中")
}

func platformName(ua string) string {
	for _, name := range []string{"iPhone", "iPad", "Android", "Windows", "Macintosh"} {
		if strings.Contains(ua, name) {
			return name
		}
	}
	return "新设备"
}

const loginKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const loginName = "AirSend"

func loginState() string {
	link := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "轻送 AirSend.lnk")
	if _, e := os.Stat(link); e == nil {
		return "shortcut"
	}
	k, e := registry.OpenKey(registry.CURRENT_USER, loginKey, registry.QUERY_VALUE)
	if errors.Is(e, registry.ErrNotExist) {
		return "off"
	}
	if e != nil {
		return "unavailable"
	}
	defer k.Close()
	value, _, e := k.GetStringValue(loginName)
	if errors.Is(e, registry.ErrNotExist) {
		return "off"
	}
	exe, err := os.Executable()
	if err != nil || e != nil {
		return "other"
	}
	if strings.HasPrefix(value, "\""+exe+"\" -quiet -home ") {
		return "legacy"
	}
	if value != "\""+exe+"\" -login" && value != "\""+exe+"\" -login -https" {
		return "other"
	}
	return "on"
}
func (b *bridge) changeLogin(enable bool) error {
	if !b.allowLogin {
		return errors.New("自定义启动参数下请自行管理登录启动")
	}
	state := loginState()
	if state != "off" && state != "on" && state != "legacy" {
		return errors.New("请在 Windows 启动应用中管理已有启动项")
	}
	if enable == (state == "on" || state == "legacy") {
		return nil
	}
	if enable && (b.homeNetwork == "" || b.offline) {
		return errors.New("请先连接家庭网络")
	}
	k, _, e := registry.CreateKey(registry.CURRENT_USER, loginKey, registry.SET_VALUE)
	if e != nil {
		return errors.New("无法访问启动设置")
	}
	defer k.Close()
	if !enable {
		e = k.DeleteValue(loginName)
	} else {
		exe, err := os.Executable()
		if err != nil {
			return errors.New("找不到当前程序")
		}
		command := "\"" + exe + "\" -login"
		if b.auth.Secure {
			command += " -https"
		}
		e = k.SetStringValue(loginName, command)
	}
	if e != nil {
		return errors.New("Windows 未能保存启动设置")
	}
	return nil
}

// Windows 的文件夹选择器需要独立的单线程 COM 单元。
// 等待用户选择时不占用接收端锁，手机仍能查询状态、传文件。
var folderDialog sync.Mutex

func chooseFolder(w http.ResponseWriter) {
	if !folderDialog.TryLock() {
		fail(w, 409, "请先关闭已打开的文件夹窗口")
		return
	}
	defer folderDialog.Unlock()
	http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Minute))
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED)) < 0 {
		fail(w, 500, "无法打开选择器，可粘贴文件夹路径")
		return
	}
	defer win.CoUninitialize()
	var display, path [windows.MAX_PATH]uint16
	const fileSystemFolders = 1
	const newDialog = 0x40
	pidl := win.SHBrowseForFolder(&win.BROWSEINFO{LpszTitle: wide("选择保存位置，轻送将在其中新建收件夹"), PszDisplayName: &display[0], UlFlags: fileSystemFolders | newDialog})
	if pidl == 0 {
		reply(w, 200, object{"folder": ""})
		return
	}
	defer win.CoTaskMemFree(pidl)
	if !win.SHGetPathFromIDList(pidl, &path[0]) {
		fail(w, 400, "请选择本地文件夹")
		return
	}
	reply(w, 200, object{"folder": windows.UTF16ToString(path[:])})
}

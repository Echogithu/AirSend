package main

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

// 仅供本机管理页使用。二维码、配对码和收件路径不能出现在手机状态中。
// 调用方持有 bridge 锁，直至响应编码完成。
func (b *bridge) adminStatus(valid bool, now time.Time) object {
	if now.After(b.expires) {
		b.renew()
	}
	devices := b.devicesView(now)
	status := object{
		"version": version, "valid": valid && !b.offline, "paused": b.paused,
		"networkName": b.networkName, "networkState": b.networkState, "candidate": b.candidate,
		"name": b.displayName(), "target": b.target, "notice": b.notice,
		"url": b.phoneURL, "alias": b.alias, "fingerprint": b.fingerprint,
		"code": b.code, "pending": b.pin, "pendingName": b.pendingName,
		"devices": devices, "count": len(devices),
		"inbox": b.inbox(), "recent": b.recent, "last": "",
	}
	if b.receiving != nil {
		status["transfer"] = b.receiving
	}
	if now.Before(b.lastUntil) {
		status["last"] = b.last
		status["lastUntil"] = b.lastUntil.UnixMilli()
	} else {
		b.last = ""
	}
	return status
}

// 请求来源和格式由 handler 校验。仅在持有 bridge 锁时调用。
func (b *bridge) handleAdmin(w http.ResponseWriter, cmd string, input commandInput, valid bool, now time.Time) {
	switch cmd {
	case "upgrade", "health":
		b.maintain(w, cmd, input.Text)
		return
	case "trustNetwork":
		if b.candidate == "" || input.ID != b.candidate {
			fail(w, 409, "网络已改变，请重新确认")
			return
		}
		p := b.prefs
		p.TrustedNetwork = b.candidate
		if err := b.updateSettings(p); err != nil {
			fail(w, 409, err.Error())
			return
		}
		b.candidate = ""
	case "status":
		reply(w, 200, b.adminStatus(valid, now))
		return
	case "qr":
		if b.offline {
			fail(w, 409, "等待家庭网络")
			return
		}
		base := b.phoneURL
		if input.Fixed && b.alias != "" {
			base = "http://" + b.alias + "/"
		}
		png, e := qrcode.Encode(base+"#"+b.code, qrcode.Medium, -6)
		if e != nil {
			fail(w, 500, "请手动输入配对码")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
		return
	case "approve":
		if b.pending == "" || input.Code != b.pin {
			fail(w, 409, "配对请求已变化")
			return
		}
		lifetime := 90 * 24 * time.Hour
		if input.Temporary {
			lifetime = 8 * time.Hour
		}
		b.devices[b.pending] = now.Add(lifetime).Unix()
		if b.save() != nil {
			delete(b.devices, b.pending)
			fail(w, 500, "授权保存失败")
			return
		}
		if err := b.manageDevice(deviceID(b.pending), b.pendingName+" · "+strings.ToUpper(deviceID(b.pending)[:4]), false); err != nil {
			b.receipt("已配对，但未保存设备备注")
		}
		b.pending = ""
		b.pin = ""
	case "deny":
		b.pending = ""
		b.pin = ""
		b.renew()
	case "revoke":
		old := b.devices
		b.devices = map[string]int64{}
		if b.save() != nil {
			b.devices = old
			fail(w, 500, "撤销未保存，请退出程序")
			return
		}
		b.pending = ""
		b.pin = ""
		b.renew()
		b.target = nil
		b.lockID = ""
		if b.receiving != nil {
			b.receiving.stop()
		}
		if len(b.prefs.Labels) > 0 {
			p := b.prefs
			p.Labels = nil
			if err := b.updateSettings(p); err != nil {
				b.receipt("已解除配对，但未清除设备备注")
			}
		}
	case "deviceName", "removeDevice":
		if e := b.manageDevice(input.ID, input.Text, cmd == "removeDevice"); e != nil {
			fail(w, 409, e.Error())
			return
		}
	case "preferences":
		login := "custom"
		if b.allowLogin {
			login = loginState()
		}
		reply(w, 200, object{
			"supportsLoginPage": login == "on", "openAtLogin": b.prefs.OpenAtLogin, "computer": b.prefs.Computer, "defaultName": b.name,
			"folder": b.prefs.Folder, "inbox": b.inbox(),
			"login": login, "network": b.homeNetwork,
			"version": version, "settingsError": b.settingsError,
		})
		return
	case "configure":
		if e := b.configure(input.Text, input.Folder); e != nil {
			fail(w, 400, e.Error())
			return
		}
	case "openAtLogin":
		p := b.prefs
		p.OpenAtLogin = input.Enable
		if e := b.updateSettings(p); e != nil {
			fail(w, 409, e.Error())
			return
		}
	case "login":
		if e := b.changeLogin(input.Enable); e != nil {
			fail(w, 409, e.Error())
			return
		}
	case "startupApps":
		if !openLocal("ms-settings:startupapps") {
			fail(w, 500, "请打开 Windows 设置中的启动应用")
			return
		}
	case "stopFile":
		if b.receiving == nil || b.receiving.ID != input.ID {
			fail(w, 409, "文件已结束，请查看收件夹")
			return
		}
		b.receiving.stop()
	case "pause":
		b.togglePause()
	case "inbox":
		if e := os.MkdirAll(b.inbox(), 0700); e != nil || !openLocal(b.inbox()) {
			fail(w, 500, "收件夹打不开")
			return
		}
	case "exit":
		if b.exit != nil {
			time.AfterFunc(200*time.Millisecond, b.exit)
		}
	default:
		fail(w, 404, "无此操作")
		return
	}
	reply(w, 200, object{"ok": true})
}

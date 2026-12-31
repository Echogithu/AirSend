package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 安装器从临时目录调用，始终只连接回环管理端。无法核实实例身份时不请求退出。
func maintenance(action, target string, port int) int {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	base := "http://" + addr
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := func(cmd string) bool {
		data, _ := json.Marshal(commandInput{Text: target})
		req, err := http.NewRequest("POST", base+"/api/"+cmd, bytes.NewReader(data))
		if err != nil {
			return false
		}
		req.Header.Set("Origin", base)
		req.Header.Set("X-VoiceDrop", "1")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		var result struct {
			OK      bool
			Version string
		}
		return resp.StatusCode == 200 && resp.Header.Get("X-VoiceDrop") == "local" && json.NewDecoder(io.LimitReader(resp.Body, 1024)).Decode(&result) == nil && result.OK && (cmd != "health" || result.Version == version)
	}
	free := func() bool {
		ln, err := net.Listen("tcp4", addr)
		if err != nil {
			return false
		}
		ln.Close()
		return true
	}
	switch action {
	case "prepare":
		if free() {
			return 0
		}
		if !call("upgrade") {
			return 2
		}
		for i := 0; i < 50; i++ {
			time.Sleep(100 * time.Millisecond)
			if free() {
				return 0
			}
		}
	case "health":
		for i := 0; i < 60; i++ {
			if call("health") {
				return 0
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	return 1
}

func (b *bridge) maintain(w http.ResponseWriter, cmd, target string) {
	exe, err := os.Executable()
	if err != nil || !strings.EqualFold(filepath.Clean(exe), target) {
		fail(w, 409, "运行中的轻送在其他位置，请先退出")
		return
	}
	if cmd == "upgrade" {
		// 安装器不了解自定义网段、HTTPS 或数据目录，不能用默认参数替用户重启。
		if b.customLaunch {
			fail(w, 409, "请自行退出并保留原启动参数")
			return
		}
		if b.preparing || b.outgoing != nil || b.receiving != nil || len(b.upload) != 0 || b.pending != "" || b.exit == nil || b.stopping {
			fail(w, 409, "请等传输或配对结束")
			return
		}
		b.stopping = true
		time.AfterFunc(200*time.Millisecond, b.exit)
	}
	reply(w, 200, object{"ok": true, "version": version})
}

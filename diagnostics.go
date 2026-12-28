package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// 诊断按需运行。磁盘、解析器和外部请求均不得占用输入锁。
func (b *bridge) diagnose(w http.ResponseWriter, r *http.Request) {
	b.Lock()
	dir, addr, alias, paused, notice := b.inbox(), b.mobile, b.alias, b.paused, b.notice
	if b.prefs.Folder == "" {
		dir = b.dir
	}
	b.Unlock()
	result := object{"network": notice, "service": "未开放", "storage": "无法读取保存位置，请在设置中重新选择。", "alias": "当前使用数字地址"}
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		var free uint64
		if windows.GetDiskFreeSpaceEx(wide(filepath.Clean(dir)), &free, nil, nil) == nil {
			result["storage"] = fmt.Sprintf("可用 %.1f GB", float64(free)/(1<<30))
			if free < fileLimit {
				result["storage"] = "可用空间不足 1 GB，发送前请核对文件大小。"
			}
		}
	}
	if addr != "" {
		result["network"] = "已连接"
		if alias != "" {
			host, _, _ := net.SplitHostPort(alias)
			ip, _, _ := net.SplitHostPort(addr)
			ctx, cancel := context.WithTimeout(r.Context(), time.Second)
			defer cancel()
			resolved, _ := net.DefaultResolver.LookupHost(ctx, host)
			result["alias"] = "电脑未解析到当前地址，请试备用二维码。"
			if slices.Contains(resolved, ip) {
				result["alias"] = "本机可解析。手机打不开时可试备用二维码。"
			}
		}
		conn, err := net.DialTimeout("tcp4", addr, time.Second)
		if err != nil {
			result["service"] = "本机连接失败，请重新打开轻送。"
		} else {
			conn.Close()
			result["service"] = "本机连接正常"
			if paused {
				result["service"] = "已暂停，请回首页点「恢复接收」。"
			}
		}
	}
	reply(w, 200, result)
}

var stableTag = regexp.MustCompile("^v?([0-9]{1,6})[.]([0-9]{1,6})[.]([0-9]{1,6})$")

func newer(tag, current string) bool {
	parse := func(s string) []int {
		match := stableTag.FindStringSubmatch(s)
		if match == nil {
			return nil
		}
		numbers := make([]int, 3)
		for i, v := range match[1:] {
			numbers[i], _ = strconv.Atoi(v)
		}
		return numbers
	}
	base, _, beta := strings.Cut(current, "-")
	a, b := parse(tag), parse(base)
	if a == nil || b == nil {
		return false
	}
	cmp := slices.Compare(a, b)
	return cmp > 0 || cmp == 0 && beta
}

func checkUpdate(w http.ResponseWriter) {
	c := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get("https://api.github.com/repos/Echogithu/AirSend/releases/latest")
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == 404 {
			reply(w, 200, object{"message": "暂时没有可公开下载的正式版。"})
			return
		}
		var release struct {
			Tag string `json:"tag_name"`
		}
		if resp.StatusCode == 200 && json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release) == nil && stableTag.MatchString(release.Tag) {
			available := newer(release.Tag, version)
			message := "没有更新的正式版。"
			if available {
				message = "发现新版本 " + release.Tag
			}
			reply(w, 200, object{"message": message, "available": available})
			return
		}
	}
	fail(w, 502, "暂时无法检查更新，请稍后再试。")
}

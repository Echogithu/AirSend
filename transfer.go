package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

type fileReceipt struct {
	Name     string
	Size, At int64
}

type fileTransfer struct {
	ID, Name   string
	Size, Done int64
	owner      string
	stopped    bool
	controller *http.ResponseController
}

// 调用方持有 bridge 锁。取消时即使对端停止发送，也要让阻塞的读取返回。
func (t *fileTransfer) stop() {
	t.stopped = true
	t.controller.SetReadDeadline(time.Now())
}

func (b *bridge) togglePause() {
	b.paused = !b.paused
	if b.paused && b.receiving != nil {
		b.receiving.stop()
	}
}

func publishFile(tmp, dir, name string) (string, error) {
	ext := filepath.Ext(name)
	for i := 0; i < 1000; i++ {
		dst := name
		if i != 0 {
			dst = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext)
		}
		// MoveFile 不覆盖已存在的目标。临时文件与成品始终在同一目录。
		err := windows.MoveFile(wide(tmp), wide(filepath.Join(dir, dst)))
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		return dst, nil
	}
	return "", errors.New("重名过多")
}

// CF_HDROP 指向刚保存的本地文件，资源管理器按 Ctrl+V 时复制它。手机不能指定本机路径。
func fileDrop(path string) []byte {
	// DROPFILES: 20 字节头，后跟以两个 NUL 结尾的 UTF-16 文件列表。
	names, _ := windows.UTF16FromString(path)
	buf := make([]byte, 20+2*(len(names)+1))
	binary.LittleEndian.PutUint32(buf, 20)
	binary.LittleEndian.PutUint32(buf[16:], 1)
	for i, c := range names {
		binary.LittleEndian.PutUint16(buf[20+2*i:], c)
	}
	return buf
}

func photoExtension(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".avif", ".heic", ".heif", ".bmp":
		return true
	}
	return false
}

func (b *bridge) receiveFile(w http.ResponseWriter, r *http.Request, key string, write func(clipboard) (string, error)) {
	name, err := safeName(r.URL.Query().Get("name"))
	if err != nil {
		fail(w, 400, "请换一个有效的文件名")
		return
	}
	if r.ContentLength <= 0 || r.ContentLength > fileLimit {
		fail(w, 413, "请选择非空文件，每个最多 1 GB")
		return
	}
	// 兼容旧版单独的「复制为文件」，新版复制不走收件夹。
	copyFile := r.Header.Get("X-Copy-Photo") == "1"
	var previous uintptr
	if copyFile {
		previous = seq()
		if !photoExtension(name) {
			fail(w, 400, "请从照片中选择一张图片")
			return
		}
		if r.ContentLength > imageLimit {
			fail(w, 413, "一次只能复制一张不超过 64 MB 的图片")
			return
		}
	}
	t := &fileTransfer{ID: secret(), Name: name, Size: r.ContentLength, owner: key, controller: http.NewResponseController(w)}
	b.Lock()
	dir := b.inbox()
	b.receiving = t
	b.Unlock()
	defer func() { b.Lock(); b.receiving = nil; b.Unlock() }()
	if err = os.MkdirAll(dir, 0700); err != nil {
		fail(w, 500, "无法打开收件夹，请检查电脑设置")
		return
	}
	var free uint64
	if windows.GetDiskFreeSpaceEx(wide(dir), &free, nil, nil) == nil && free < uint64(t.Size) {
		fail(w, 507, "电脑可用空间不足，请先腾出空间")
		return
	}
	f, err := os.CreateTemp(dir, ".airsend-*.part")
	if err != nil {
		fail(w, 500, "收件夹不可写，请在电脑上更换目录")
		return
	}
	staged := true
	defer func() {
		if staged {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	// 大文件可持续传输。仅在有进度时续期，空闲 45 秒后释放接收通道。
	var deadline time.Time
	buf := make([]byte, 128<<10)
	var done int64
	for done < t.Size {
		b.Lock()
		t.Done = done
		valid := !t.stopped && b.canReceive(key) && r.Context().Err() == nil
		if valid && time.Now().After(deadline) {
			deadline = time.Now().Add(5 * time.Second)
			t.controller.SetReadDeadline(time.Now().Add(45 * time.Second))
			t.controller.SetWriteDeadline(time.Now().Add(60 * time.Second))
		}
		b.Unlock()
		if !valid {
			fail(w, 409, "已停止接收，未保存当前文件")
			return
		}
		n, e := r.Body.Read(buf[:min(int64(len(buf)), t.Size-done)])
		if n > 0 {
			if _, err = f.Write(buf[:n]); err != nil {
				fail(w, 507, "电脑写入失败，请检查可用空间")
				return
			}
			done += int64(n)
		}
		if e != nil && !(e == io.EOF && done == t.Size) {
			fail(w, 409, "传输已停止，未保存当前文件")
			return
		}
	}
	if f.Close() != nil {
		fail(w, 500, "保存失败，请检查收件夹")
		return
	}
	b.Lock()
	defer b.Unlock()
	if !b.canReceive(key) || t.stopped || r.Context().Err() != nil || dir != b.inbox() {
		fail(w, 409, "接收设置已变化，未保存当前文件")
		return
	}
	dst, err := publishFile(f.Name(), dir, name)
	if err != nil {
		fail(w, 500, "保存失败，请检查文件名和收件夹")
		return
	}
	staged = false
	b.recent = append([]fileReceipt{{dst, done, time.Now().UnixMilli()}}, b.recent[:min(len(b.recent), recentLimit-1)]...)
	b.receipt("已收到 " + dst)
	if copyFile {
		// 上传期间用户复制了其他内容时，保留新剪贴板。原件已落盘，不引导重新上传。
		if previous == seq() {
			const cfHDrop = 15
			if mem := alloc(fileDrop(filepath.Join(dir, dst))); mem != 0 {
				if _, err := write(clipboard{{cfHDrop, mem}}); err == nil {
					reply(w, 200, object{"msg": "文件已复制，请在电脑文件夹按 Ctrl + V"})
					return
				}
			}
		}
		reply(w, 200, object{"msg": "原图已保存到收件夹，未复制文件", "copyFailed": true})
		return
	}
	reply(w, 200, object{"msg": "已保存到电脑收件夹 · " + dst})
}

func (b *bridge) canReceive(key string) bool {
	return !b.stopping && !b.paused && !b.offline && b.onNetwork(key) && b.devices[key] > time.Now().Unix()
}

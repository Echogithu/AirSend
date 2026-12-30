package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type photoSource struct {
	name string
	body io.Reader
	size int64
}

// CF_HDROP 需要一个真实文件。每次复制单独建目录，防止同名原件相互覆盖。
// 缓存不参与收件、历史记录或用户的保存路径设置。
func (b *bridge) copyPhoto(w http.ResponseWriter, r *http.Request, key string, src photoSource, parts clipboard, previous uintptr, write func(clipboard) (string, error)) {
	defer func() { parts.free() }()
	name, err := safeName(src.name)
	if err != nil || !photoExtension(name) {
		fail(w, 400, "请从照片中选择一张图片")
		return
	}
	b.Lock()
	allowed := b.canReceive(key) && r.Context().Err() == nil
	b.Unlock()
	if !allowed {
		fail(w, 409, "连接已变化，未复制图片")
		return
	}
	root := filepath.Join(b.dir, "Clipboard")
	dir := filepath.Join(root, secret()[:16]+"-"+digest(name)[:16])
	path := filepath.Join(dir, name)
	const storageError = "无法暂存图片，请检查电脑可用空间"
	if os.MkdirAll(root, 0700) != nil || os.Mkdir(dir, 0700) != nil {
		fail(w, 507, storageError)
		return
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(path)
			os.Remove(dir)
		}
	}()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		fail(w, 507, storageError)
		return
	}
	_, err = io.CopyN(f, src.body, src.size)
	closed := f.Close()
	if err != nil || closed != nil {
		if _, ok := err.(*os.PathError); ok || closed != nil {
			fail(w, 507, storageError)
		} else {
			fail(w, 400, "图片未收完整，请重试")
		}
		return
	}
	b.Lock()
	defer b.Unlock()
	if !b.canReceive(key) || r.Context().Err() != nil {
		fail(w, 409, "连接已变化，未复制图片")
		return
	}
	if previous != seq() {
		fail(w, 409, "电脑剪贴板已变化，未复制图片")
		return
	}
	mem := alloc(fileDrop(path))
	if mem == 0 {
		fail(w, 500, "图片过大，无法放入剪贴板")
		return
	}
	const cfHDrop = 15
	output := append(parts, clipPart{cfHDrop, mem})
	parts = nil // write 接管内存。
	if _, err = write(output); err != nil {
		fail(w, 409, err.Error())
		return
	}
	keep = true
	msg := "已复制到电脑，可在应用或文件夹按 Ctrl + V"
	b.receipt(msg)
	reply(w, 200, object{"msg": msg})
}

// 只回收由本程序命名、只含对应图片的旧缓存，跳过链接及额外文件。
func cleanPhotoCache(data string, now time.Time) {
	base := filepath.Join(data, "Clipboard")
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return
	}
	defer root.Close()
	for _, entry := range entries {
		dir := entry.Name()
		if !entry.IsDir() || len(dir) != 33 || dir[16] != '-' || strings.Trim(dir[:16], "0123456789abcdef") != "" {
			continue
		}
		info, err := entry.Info()
		if err != nil || now.Sub(info.ModTime()) < 24*time.Hour {
			continue
		}
		sub, err := root.OpenRoot(dir)
		if err != nil {
			continue
		}
		files, err := sub.Open(".")
		if err == nil {
			list, readErr := files.ReadDir(2)
			files.Close()
			if readErr == nil && len(list) == 1 {
				file := list[0]
				if file.Type().IsRegular() && photoExtension(file.Name()) && dir[17:] == digest(file.Name())[:16] {
					sub.Remove(file.Name())
				}
			}
		}
		sub.Close()
		root.Remove(dir) // 仅空目录可移除。被其他应用占用时留待下一轮。
	}
}

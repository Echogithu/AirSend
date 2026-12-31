package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"golang.org/x/sys/windows"
)

// One offer per computer. Only the selected device can open it. All mutable
// state is under bridge.Mutex; disk and network copies never hold that lock.
type offer struct {
	ID, Device, State string
	Count             int
	Done, Size        int64
	key, text         string
	files             []*outFile
	ackBy, expires    time.Time
	streaming         bool
}

type outFile struct {
	Name     string
	Size     int64
	Preview  string
	Received bool
	file     *os.File
}

func (o *offer) close() {
	for _, f := range o.files {
		f.file.Close()
	}
	o.files = nil
	o.text = ""
}

func (b *bridge) endOffer(state string) {
	if o := b.outgoing; o != nil {
		o.State = state
		o.close()
		b.outgoing = nil
		b.result = o
		b.resultUntil = time.Now().Add(2 * time.Minute)
	}
}

func (b *bridge) checkOffer(now time.Time) {
	o := b.outgoing
	if o == nil {
		return
	}
	switch {
	case b.offline || b.stopping || !b.onNetwork(o.key) || b.devices[o.key] <= now.Unix():
		b.endOffer("removed")
	case o.State == "sending" && !now.Before(o.ackBy):
		b.endOffer("unconfirmed")
	case !o.streaming && !now.Before(o.expires):
		b.endOffer("expired")
	case !o.streaming && now.Sub(b.lastSeen[o.key]) > 15*time.Second:
		b.endOffer("offline")
	}
}

func (b *bridge) offerStatus(key string, now time.Time) *offer {
	b.checkOffer(now)
	if o := b.outgoing; o != nil && (key == "" || o.key == key) {
		return o
	}
	if o := b.result; o != nil && now.Before(b.resultUntil) && (key == "" || o.key == key) {
		return o
	}
	return nil
}

func (b *bridge) recipient(id string, now time.Time) string {
	if b.stopping || b.offline {
		return ""
	}
	for k, expiry := range b.devices {
		if deviceID(k) == id && b.onNetwork(k) && expiry > now.Unix() && now.Sub(b.lastSeen[k]) < 8*time.Second {
			return k
		}
	}
	return ""
}

// Exclusive, unnamed to the recipient and deleted by Windows even on crash.
func outgoingTemp(dir string) (*os.File, error) {
	path := filepath.Join(dir, secret()+".part")
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE|windows.DELETE, 0, nil, windows.CREATE_NEW,
		windows.FILE_ATTRIBUTE_TEMPORARY|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func readOffer(r *http.Request, dir string) (*offer, error) {
	bad := errors.New("请检查文字和附件后重试")
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, bad
	}
	part, err := reader.NextRawPart()
	if err != nil || part.FormName() != "meta" {
		return nil, bad
	}
	raw, err := io.ReadAll(io.LimitReader(part, 1<<20))
	var meta struct {
		Device, Text string
		Names        []string
	}
	if err != nil || len(raw) >= 1<<20 || json.Unmarshal(raw, &meta) != nil || len(meta.Device) != 16 || len(meta.Text) > textLimit || len(meta.Names) > fileCount || (len(meta.Names) == 0 && strings.TrimSpace(meta.Text) == "") {
		return nil, bad
	}
	o := &offer{ID: secret(), Device: meta.Device, text: meta.Text, State: "sending", Count: len(meta.Names)}
	complete := false
	defer func() {
		if !complete {
			o.close()
		}
	}()
	for _, n := range meta.Names {
		name, err := safeName(n)
		if err != nil || strings.IndexFunc(n, unicode.IsControl) >= 0 {
			return nil, errors.New("请检查文件名")
		}
		item, err := reader.NextRawPart()
		if err != nil || item.FormName() != "file" {
			return nil, bad
		}
		tmp, err := outgoingTemp(dir)
		if err != nil {
			return nil, errors.New("无法暂存文件，请检查电脑可用空间")
		}
		f := &outFile{Name: name, file: tmp}
		o.files = append(o.files, f)
		f.Size, err = io.Copy(tmp, io.LimitReader(item, fileLimit+1))
		if err != nil {
			return nil, errors.New("无法暂存文件，请检查电脑可用空间")
		}
		if f.Size > fileLimit || o.Size+f.Size > fileLimit {
			return nil, errors.New("每次发送总计最多 1 GB")
		}
		o.Size += f.Size
		if f.Size <= imageLimit {
			var buf [512]byte
			count, _ := tmp.ReadAt(buf[:], 0)
			switch typ := http.DetectContentType(buf[:count]); typ {
			case "image/jpeg", "image/png", "image/webp", "image/gif":
				f.Preview = typ
			}
		}
	}
	if _, err = reader.NextRawPart(); err != io.EOF {
		return nil, bad
	}
	complete = true
	return o, nil
}

func (b *bridge) createOffer(w http.ResponseWriter, r *http.Request) {
	b.Lock()
	b.checkOffer(time.Now())
	if b.preparing || b.outgoing != nil || b.stopping {
		b.Unlock()
		fail(w, 409, "请先结束上一次发送")
		return
	}
	b.preparing = true
	generation := b.generation
	b.Unlock()
	r.Body = http.MaxBytesReader(w, r.Body, fileLimit+(2<<20))
	o, err := readOffer(r, b.dir)
	b.Lock()
	defer b.Unlock()
	b.preparing = false
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	now := time.Now()
	o.key = b.recipient(o.Device, now)
	if o.key == "" || generation != b.generation || r.Context().Err() != nil {
		o.close()
		fail(w, 409, "手机离线，请在手机上打开轻送")
		return
	}
	o.ackBy = now.Add(15 * time.Second)
	o.expires = now.Add(10 * time.Minute)
	b.outgoing = o
	reply(w, 200, object{"offer": o})
}

// The ID binds every action to the displayed batch, including delayed retries.
func (b *bridge) respondOffer(w http.ResponseWriter, key, action, id string, now time.Time) {
	b.checkOffer(now)
	o := b.outgoing
	if o == nil || o.key != key || o.ID != id {
		fail(w, 410, "分享已结束")
		return
	}
	switch action {
	case "openOffer":
		if !o.streaming {
			o.State = "opened"
		}
		reply(w, 200, object{"text": o.text, "files": o.files})
		return
	case "declineOffer":
		b.endOffer("declined")
	case "copiedOffer", "finishOffer":
		// A phone can save a preview directly using the system image menu.
		// A manual acknowledgement only means viewed, never downloaded.
		canFinish := o.State == "opened"
		for _, f := range o.files {
			if action != "finishOffer" || f.Preview == "" {
				canFinish = false
				break
			}
		}
		if !canFinish {
			fail(w, 409, "请先查看内容")
			return
		}
		if action == "copiedOffer" {
			b.endOffer("copied")
		} else {
			b.endOffer("viewed")
		}
	}
	reply(w, 200, object{"ok": true})
}

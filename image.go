package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/lxn/win"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

// 手机显示的窗口标识仅用于校验。接收端不会根据传入的标识切换或操纵窗口。
func (t Target) stamp() string {
	if t.window == 0 || t.Name == "" {
		return ""
	}
	return digest(fmt.Sprintf("%d/%d", t.pid, t.window))
}

func imageFormats(data []byte) ([]byte, []byte, error) {
	cfg, e := png.DecodeConfig(bytes.NewReader(data))
	if e != nil {
		return nil, nil, errors.New("图片格式无效，请改用保存原图")
	}
	w, h := cfg.Width, cfg.Height
	if w > 4096 || h > 4096 || w*h > 12000000 {
		return nil, nil, errors.New("图片尺寸过大，请改用保存原图")
	}
	img, e := png.Decode(bytes.NewReader(data))
	if e != nil {
		return nil, nil, errors.New("图片无法解码，请改用保存原图")
	}
	// 重新编码，不把上传数据中未经校验的附加内容交给其他应用。
	var encoded bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if e = enc.Encode(&encoded, img); e != nil {
		return nil, nil, errors.New("无法转换图片")
	}

	// 注册的 PNG 格式保留透明通道；传统软件使用白底、从下到上且行宽对齐的 CF_DIB。
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Over)
	stride := (w*3 + 3) &^ 3
	dib := make([]byte, 40+stride*h)
	for i, v := range []uint32{40, uint32(w), uint32(h), 1 | 24<<16, 0, uint32(stride * h)} {
		binary.LittleEndian.PutUint32(dib[4*i:], v)
	}
	for y := 0; y < h; y++ {
		src := rgba.Pix[y*rgba.Stride:]
		dst := dib[40+(h-1-y)*stride:]
		for x := 0; x < w; x++ {
			dst[3*x], dst[3*x+1], dst[3*x+2] = src[4*x+2], src[4*x+1], src[4*x]
		}
	}
	return encoded.Bytes(), dib, nil
}

// 在首张粘贴前核对完整长度表和说明文字。随后一次只读取、解码一张。
func imagePlan(body io.Reader, total int64, textBytes, sizes string) (string, []int, error) {
	invalid := errors.New("每次最多粘贴 10 张，每张转换后不超过 64 MB")
	var caption string
	if textBytes != "" {
		n, err := strconv.Atoi(textBytes)
		if err != nil || n <= 0 || n > textLimit || int64(n) >= total {
			return "", nil, errors.New("文字长度无效，最多 128 KB")
		}
		data := make([]byte, n)
		if _, err = io.ReadFull(body, data); err != nil || !validText(string(data)) {
			return "", nil, errors.New("请检查图片说明")
		}
		caption = string(data)
		total -= int64(n)
	}
	if sizes == "" {
		sizes = strconv.FormatInt(total, 10)
	}
	fields := strings.SplitN(sizes, ",", pasteCount+1)
	if len(fields) > pasteCount {
		return "", nil, invalid
	}
	lengths := make([]int, len(fields))
	for i, s := range fields {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 || n > imageLimit {
			return "", nil, invalid
		}
		total -= int64(n)
		lengths[i] = n
	}
	if total != 0 {
		return "", nil, invalid
	}
	return caption, lengths, nil
}

func deliverImage(ctx context.Context, parts clipboard, t Target, focus win.HWND, text string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if f, e := ready(t); e != nil || f != focus {
		parts.free()
		return "", errors.New("上传期间窗口或焦点已变化，未粘贴")
	}
	msg, e := pasteClipboard(parts, t, focus, false, 850*time.Millisecond)
	if e != nil {
		return "", e
	}
	if text == "" {
		return msg + "图片是否出现", nil
	}
	// 某些应用收到图片会打开新窗口。第二次粘贴仍须匹配第一次的窗口和焦点。
	if f, err := ready(t); ctx.Err() != nil || err != nil || f != focus {
		return "", fmt.Errorf("已请求粘贴图片，连接或焦点已变化，文字未贴。%w", errUncertain)
	}
	if _, err := pasteText(text, t, focus, false); err != nil {
		return "", fmt.Errorf("已请求粘贴图片，文字粘贴遇到问题（%v）。%w", err, errUncertain)
	}
	return msg + "图片和文字", nil
}

func prepareImage(data []byte) (clipboard, error) {
	encoded, dib, e := imageFormats(data)
	if e != nil {
		return nil, e
	}
	f, _, _ := regFmt.Call(uintptr(unsafe.Pointer(wide("PNG"))))
	if f == 0 {
		return nil, errors.New("无法注册 PNG 格式")
	}
	parts := clipboard{{uint32(f), alloc(encoded)}, {8, alloc(dib)}}
	if parts[0].mem == 0 || parts[1].mem == 0 {
		parts.free()
		return nil, errors.New("图片过大，无法放入剪贴板")
	}
	return parts, nil
}

// 复制只接受单张 PNG，不要求当前光标，也不向应用发送按键。
func copyToPC(parts clipboard) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	return pasteClipboard(parts, Target{}, 0, true, 0)
}

func (b *bridge) copyImage(w http.ResponseWriter, r *http.Request, key string, write func(clipboard) (string, error)) {
	if r.ContentLength <= 0 || r.ContentLength > imageLimit || r.Header.Get("X-Image-Bytes") != "" || r.Header.Get("X-Text-Bytes") != "" {
		fail(w, 400, "一次只能复制一张不超过 64 MB 的图片")
		return
	}
	frame := make([]byte, r.ContentLength)
	if _, err := io.ReadFull(r.Body, frame); err != nil {
		fail(w, 400, "图片未收完整，请重试")
		return
	}
	parts, err := prepareImage(frame)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	b.Lock()
	defer b.Unlock()
	if !b.canReceive(key) || r.Context().Err() != nil {
		parts.free()
		fail(w, 409, "连接已变化，未复制图片")
		return
	}
	msg, err := write(parts)
	if err != nil {
		fail(w, 502, err.Error())
		return
	}
	b.receipt(msg)
	reply(w, 200, object{"msg": msg})
}

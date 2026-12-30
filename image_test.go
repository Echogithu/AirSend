package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestImageFormats(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{255, 0, 0, 255})
	img.SetNRGBA(1, 0, color.NRGBA{0, 255, 0, 255})
	img.SetNRGBA(0, 1, color.NRGBA{0, 0, 255, 255})
	var buf bytes.Buffer
	if e := png.Encode(&buf, img); e != nil {
		t.Fatal(e)
	}
	encoded, dib, e := imageFormats(buf.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	if len(dib) != 56 || dib[0] != 40 || dib[4] != 2 || dib[8] != 2 || dib[14] != 24 || !bytes.Equal(dib[40:], []byte{255, 0, 0, 255, 255, 255, 0, 0, 0, 0, 255, 0, 255, 0, 0, 0}) {
		t.Fatal("DIB 行序、颜色、透明底或对齐错误")
	}
	decoded, e := png.Decode(bytes.NewReader(encoded))
	if e != nil {
		t.Fatal(e)
	}
	if _, _, _, a := decoded.At(1, 1).RGBA(); a != 0 {
		t.Fatal("PNG 透明度丢失")
	}
	for _, data := range [][]byte{nil, []byte("not a png"), buf.Bytes()[:35]} {
		if _, _, e = imageFormats(data); e == nil {
			t.Fatal("损坏图片已接受")
		}
	}
}

func TestImageCaption(t *testing.T) {
	text := "图中是什么？\n说明 🌿"
	payload := append([]byte(text), []byte("png")...)
	body := bytes.NewReader(payload)
	got, data, err := imagePlan(body, int64(len(payload)), strconv.Itoa(len(text)), "")
	if err != nil || got != text || data[0] != 3 || body.Len() != 3 {
		t.Fatal("图文没有按 UTF-8 字节数分离")
	}
	got, data, err = imagePlan(nil, int64(len(payload)), "", "")
	if err != nil || got != "" || data[0] != len(payload) {
		t.Fatal("纯图传输不兼容")
	}
	for _, n := range []string{"-1", "0", "1", "abc", strconv.Itoa(len(payload)), "999999999"} {
		if _, _, err := imagePlan(bytes.NewReader(payload), int64(len(payload)), n, ""); err == nil {
			t.Fatal("无效文字长度", n)
		}
	}
	for _, s := range []string{" ", "a\x00", strings.Repeat("b", (128<<10)+1)} {
		if _, _, err := imagePlan(strings.NewReader(s+"png"), int64(len(s)+3), strconv.Itoa(len(s)), ""); err == nil {
			t.Fatal("接受了无效图文")
		}
	}
}

func TestImagePermissions(t *testing.T) {
	b := newBridge(t.TempDir(), "127.0.0.1:3333", "127.0.0.1:3334", false)
	request := func(id string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", b.phoneURL+"api/image", strings.NewReader("invalid"))
		r.Header.Set("Origin", strings.TrimSuffix(b.phoneURL, "/"))
		r.Header.Set("X-VoiceDrop", "1")
		r.Header.Set("X-Request-ID", id)
		r.Header.Set("Cookie", "voicedrop-lan=fixture")
		w := httptest.NewRecorder()
		b.handler(false).ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d want %d: %s", id, w.Code, want, w.Body.String())
		}
	}
	request("unpaired-image", 403)
	b.devices[b.deviceKey("fixture")] = time.Now().Unix() + 60
	b.paused = true
	request("paused-image", 403)
	b.paused = false
	request("stale-window", 409)
	request("stale-window", 403)
}

// 与未旋转的解码结果逐像素对照，包含 EXIF 镜像和竖拍方向。
func TestImageJPEGOrientation(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3, 2))
	for i := 0; i < 6; i++ {
		src.SetRGBA(i%3, i/3, color.RGBA{R: uint8(i * 40), G: 50, B: 70, A: 255})
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, src, nil); err != nil {
		t.Fatal(err)
	}
	raw := encoded.Bytes()
	original, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	for i, order := range []string{"012345", "210543", "543210", "345012", "031425", "304152", "524130", "251403"} {
		app := []byte("\xff\xe1\x00\x22Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00")
		app[28] = byte(i + 1)
		data := bytes.Join([][]byte{raw[:2], app, raw[2:]}, nil)
		if jpegOrientation(data) != i+1 {
			t.Fatal("bad orientation", i+1)
		}
		img, dib, err := imageFormats(data)
		if err != nil {
			t.Fatal(err)
		}
		out, err := png.Decode(bytes.NewReader(img))
		if err != nil {
			t.Fatal(err)
		}
		w := 3
		if i >= 4 {
			w = 2
		}
		if out.Bounds().Dx() != w || out.Bounds().Dy() != 6/w || binary.LittleEndian.Uint32(dib[4:]) != uint32(w) {
			t.Fatal("bad geometry", i)
		}
		for k, c := range order {
			j := int(c - '0')
			want := color.RGBAModel.Convert(original.At(j%3, j/3))
			if color.RGBAModel.Convert(out.At(k%w, k/w)) != want {
				t.Fatal("bad pixels", i+1, k)
			}
		}
		for a := 0; a < len(app); a++ {
			if jpegOrientation(data[:a+2]) != 1 {
				t.Fatal("short EXIF")
			}
		}
	}
}

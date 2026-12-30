package main

import (
	"bytes"
	"encoding/binary"
	"image"
)

// 浏览器按 EXIF 方向显示照片，Go 的 JPEG 解码器只返回存储方向。
// 仅解析 APP1 中的 IFD0 Orientation，所有偏移都限制在当前段内。
func jpegOrientation(src []byte) int {
	if !bytes.HasPrefix(src, []byte{0xff, 0xd8}) {
		return 1
	}
	for s := src[2:]; len(s) >= 4 && s[0] == 0xff; {
		marker := s[1]
		if marker == 0xda || marker == 0xd9 {
			break
		}
		if marker == 0xff {
			s = s[1:]
			continue
		}
		n := int(binary.BigEndian.Uint16(s[2:]))
		if n < 2 || n+2 > len(s) {
			break
		}
		segment := s[4 : 2+n]
		s = s[2+n:]
		if marker != 0xe1 || len(segment) < 16 || !bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			continue
		}
		t := segment[6:]
		var order binary.ByteOrder
		switch string(t[:4]) {
		case "II*\x00":
			order = binary.LittleEndian
		case "MM\x00*":
			order = binary.BigEndian
		default:
			continue
		}
		offset := int(order.Uint32(t[4:8]))
		if offset < 8 || offset > len(t)-2 {
			continue
		}
		entries := int(order.Uint16(t[offset:]))
		table := t[offset+2:]
		for i := 0; i < entries && len(table) >= 12; i++ {
			if order.Uint16(table) == 0x112 && order.Uint16(table[2:]) == 3 && order.Uint32(table[4:]) == 1 {
				value := int(order.Uint16(table[8:]))
				if value >= 1 && value <= 8 {
					return value
				}
			}
			table = table[12:]
		}
	}
	return 1
}

func orientPhoto(src *image.RGBA, orientation int) *image.RGBA {
	if orientation <= 1 || orientation > 8 {
		return src
	}
	w, h := src.Rect.Dx(), src.Rect.Dy()
	bounds := src.Rect
	if orientation >= 5 {
		bounds = image.Rect(0, 0, h, w)
	}
	dst := image.NewRGBA(bounds)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u, v := x, y
			if orientation == 2 || orientation == 3 || orientation == 7 || orientation == 8 {
				u = w - 1 - x
			}
			if orientation == 3 || orientation == 4 || orientation == 6 || orientation == 7 {
				v = h - 1 - y
			}
			if orientation >= 5 {
				u, v = v, u
			}
			dst.SetRGBA(u, v, src.RGBAAt(x, y))
		}
	}
	return dst
}

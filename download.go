package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type offerStream struct {
	b       *bridge
	offer   *offer
	dst     io.Writer
	preview bool
}

func (s offerStream) Write(p []byte) (int, error) {
	s.b.Lock()
	s.b.checkOffer(time.Now())
	valid := s.b.outgoing == s.offer
	s.b.Unlock()
	if !valid {
		return 0, errors.New("分享已结束")
	}
	n, err := s.dst.Write(p)
	if !s.preview {
		s.b.Lock()
		if s.b.outgoing == s.offer {
			s.offer.Done += int64(n)
		}
		s.b.Unlock()
	}
	return n, err
}

func copyAttachment(dst io.Writer, f *outFile) error {
	_, err := io.CopyN(dst, io.NewSectionReader(f.file, 0, f.Size), f.Size)
	return err
}

func writeBundle(w io.Writer, files []*outFile, stream offerStream) error {
	z := zip.NewWriter(w)
	used := map[string]bool{}
	for _, f := range files {
		name := f.Name
		ext := filepath.Ext(name)
		for n := 2; used[strings.ToLower(name)]; n++ {
			name = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(f.Name, ext), n, ext)
		}
		used[strings.ToLower(name)] = true
		dst, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			return err
		}
		stream.dst = dst
		if err = copyAttachment(stream, f); err != nil {
			return err
		}
	}
	return z.Close()
}

// Native browser downloads need GET. Require the paired cookie and a random
// batch ID, never a path or a phone-supplied filename.
func (b *bridge) download(w http.ResponseWriter, r *http.Request, key string, generation uint64) {
	id, which, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/api/download/"), "/")
	preview := strings.HasPrefix(which, "preview-")
	index, err := strconv.Atoi(strings.TrimPrefix(which, "preview-"))
	bundle := which == "all"
	b.Lock()
	b.checkOffer(time.Now())
	o := b.outgoing
	if !ok || o == nil || generation != b.generation || key == "" || key != o.key || id != o.ID || o.Count == 0 ||
		(o.State != "opened" && o.State != "downloading" && o.State != "interrupted") ||
		(!bundle && (err != nil || index < 0 || index >= o.Count || preview && o.files[index].Preview == "")) {
		b.Unlock()
		http.NotFound(w, r)
		return
	}
	if !preview && o.streaming {
		b.Unlock()
		fail(w, 409, "请等待当前下载完成")
		return
	}
	files := o.files
	if !preview {
		o.streaming = true
		o.State = "downloading"
		o.Done = 0
		o.Size = 0
		for i, f := range files {
			if bundle || i == index {
				o.Size += f.Size
			}
		}
	}
	b.Unlock()
	rc := http.NewResponseController(w)
	// Streaming a large file on Wi-Fi may take longer than the normal response.
	rc.SetWriteDeadline(time.Now().Add(30 * time.Minute))
	stream := offerStream{b: b, offer: o, dst: w, preview: preview}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if bundle {
		w.Header().Set("Content-Disposition", "attachment; filename=AirSend.zip")
		w.Header().Set("Content-Type", "application/zip")
		err = writeBundle(w, files, stream)
	} else {
		f := files[index]
		w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
		if preview {
			w.Header().Set("Content-Type", f.Preview)
		} else {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
		}
		err = copyAttachment(stream, f)
	}
	if err == nil {
		err = rc.Flush()
	}
	if !preview {
		b.Lock()
		if b.outgoing == o {
			o.streaming = false
			o.State = "opened"
			if err == nil && r.Context().Err() == nil {
				complete := true
				for i, f := range files {
					if bundle || i == index {
						f.Received = true
					}
					complete = complete && f.Received
				}
				if complete {
					b.endOffer("sent")
				}
			} else {
				o.State = "interrupted"
			}
		}
		b.Unlock()
	}
	// Never finish a truncated archive as a successful HTTP response.
	if err != nil {
		panic(http.ErrAbortHandler)
	}
}

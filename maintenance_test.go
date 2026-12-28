package main

import (
	"net/http/httptest"
	"os"
	"testing"
)

func TestDailyUpgradeGuard(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b := newBridge(t.TempDir(), "", "", false)
	b.exit = func() {}
	for _, kind := range []string{"different", "file", "image", "pair"} {
		target := exe
		switch kind {
		case "different":
			target += ".old"
		case "file":
			b.receiving = &fileTransfer{}
		case "image":
			b.upload <- true
		case "pair":
			b.pending = "device"
		}
		w := httptest.NewRecorder()
		b.maintain(w, "upgrade", target)
		if w.Code != 409 || b.stopping {
			t.Fatal(kind, w.Code)
		}
		b.receiving = nil
		if len(b.upload) > 0 {
			<-b.upload
		}
	}
}

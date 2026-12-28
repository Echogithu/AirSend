package main

import (
	"github.com/lxn/win"
	"os"
	"strconv"
	"testing"
)

func TestDesktop(t *testing.T) {
	if os.Getenv("LIGHT_HWND") == "" {
		t.Skip("由 desktop_test.py 创建真实输入窗口")
	}
	n, _ := strconv.ParseUint(os.Getenv("LIGHT_HWND"), 10, 64)
	target := foreground()
	if target.window != win.HWND(n) {
		t.Fatal("窗口未获得前台焦点")
	}
	if _, err := deliver("不能进入", &Target{window: 1}, false); err == nil {
		t.Fatal("未拦截切窗")
	}
	if _, err := deliver("语音输入 Voice 42\n第二行 🐾", &target, false); err != nil {
		t.Fatal(err)
	}
}

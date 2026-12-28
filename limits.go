package main

// 接收端按请求验证字节数与图片帧数。原图与文件逐个传输，批量选择上限由手机执行。
const (
	textLimit     = 128 << 10
	imageLimit    = 64 << 20
	fileLimit     = 1 << 30
	pasteCount    = 10
	originalCount = 20
	fileCount     = 10
)

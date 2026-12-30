package main

// 接收端按请求验证字节数与图片帧数。原图与文件逐个传输，批量选择上限由手机执行。
const (
	textLimit     = 128 << 10
	imageLimit    = 64 << 20
	pixelLimit    = 4096 * 3072 // 常见 4032×3024 照片无需缩小。
	recentLimit   = 3
	fileLimit     = 1 << 30
	pasteCount    = 10
	originalCount = 20
	fileCount     = 10
)

package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"
)

// trayIcon draws a folder, as ICO for Windows and PNG for other systems.
func trayIcon() []byte {
	const size = 32
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	fill := func(x0, y0, x1, y1 int, c color.NRGBA) {
		draw.Draw(img, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Src)
	}
	back, front := color.NRGBA{R: 0x30, G: 0x3f, B: 0x9f, A: 0xff}, color.NRGBA{R: 0x79, G: 0x86, B: 0xcb, A: 0xff}
	fill(3, 5, 14, 10, back)
	fill(2, 8, 30, 27, back)
	fill(2, 12, 30, 27, front)
	for _, p := range []image.Point{{2, 26}, {29, 26}, {2, 8}, {29, 8}} { // soften the corners
		img.SetNRGBA(p.X, p.Y, color.NRGBA{})
	}
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	for i := range 5 { // an arrow pointing up: files going out
		fill(15-i, 14+i, 17+i, 15+i, white)
	}
	fill(14, 18, 18, 24, white)

	var out bytes.Buffer
	png.Encode(&out, img)
	if runtime.GOOS != "windows" {
		return out.Bytes()
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, []uint16{0, 1, 1}) // reserved, icon, one image
	ico.Write([]byte{size, size, 0, 0})                        // width, height, palette, reserved
	binary.Write(&ico, binary.LittleEndian, []uint16{1, 32})   // planes, bits per pixel
	binary.Write(&ico, binary.LittleEndian, uint32(out.Len())) // image size
	binary.Write(&ico, binary.LittleEndian, uint32(6+16))      // image offset
	ico.Write(out.Bytes())
	return ico.Bytes()
}

//go:build js

// Command wasmsmoke tests the wasm bindings of raylib and raygui in a browser:
// one check for every way to pass data between Go and C. It prints the failed
// checks and then draws a scene with controls to try the input.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"time"

	"gamemath/rect2"
	"gamemath/vector2"
	"goex/image/colorex"

	gui "github.com/Mishka-Squat/raylib-go/raygui"
	rl "github.com/Mishka-Squat/raylib-go/raylib"
)

var failed, passed int

func check(name string, got, want any) {
	if fmt.Sprint(got) == fmt.Sprint(want) {
		passed++
		return
	}
	failed++
	fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
}

var (
	red  = colorex.RGBA{R: 255, A: 255}
	blue = colorex.RGBA{B: 255, A: 255}
	mix  = colorex.RGBA{R: 1, G: 2, B: 3, A: 4}
)

func values() {
	check("GetColor", rl.GetColor(0x01020304), mix)
	check("ColorToInt", rl.ColorToInt(mix), 0x01020304)

	camera := rl.Camera2D{Offset: vector2.Make[float32](10, 20), Target: vector2.Make[float32](1, 2), Zoom: 2}
	check("GetWorldToScreen2D", rl.GetWorldToScreen2D(vector2.Make[float32](5, 6), camera), vector2.Make[float32](18, 28))
	m := rl.GetCameraMatrix2D(camera)
	check("GetCameraMatrix2D", []float32{m.M0, m.M5, m.M12, m.M13}, []float32{2, 2, 8, 16})
}

func pngOf(c colorex.RGBA, w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		copy(img.Pix[i*4:], []byte{c.R, c.G, c.B, c.A})
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func images() {
	img := rl.GenImageColor(4, 3, red)
	rl.ImageDrawPixel(&img, 1, 2, blue)
	check("ImageDrawPixel", rl.GetImageColor(&img, 1, 2), blue)
	colors := rl.LoadImageColors(img)
	check("LoadImageColors", []any{len(colors), colors[0], colors[9]}, []any{12, red, blue})
	check("ToImage", img.ToImage().Bounds(), image.Rect(0, 0, 4, 3))

	file := rl.ExportImageToMemory(img, ".png")
	back := rl.LoadImageFromMemory(".png", file, int32(len(file)))
	check("ExportImageToMemory", rl.GetImageColor(&back, 1, 2), blue)

	// larger than the scratch memory of a call
	big := pngOf(mix, 700, 500)
	big = append(big, make([]byte, 1<<20)...)
	bigImage := rl.LoadImageFromMemory(".png", big, int32(len(big)))
	check("a large argument", []any{bigImage.Width, bigImage.Height}, []any{700, 500})

	tex := rl.LoadTextureFromImage(img)
	rl.UpdateTextureRGBA(&tex, colorsOf(12, mix))
	got := rl.LoadImageFromTexture(tex)
	check("UpdateTexture", rl.GetImageColor(&got, 3, 2).R, mix.R)
	rl.UpdateTextureFromImage(tex, img)
	got = rl.LoadImageFromTexture(tex)
	check("UpdateTextureFromImage", rl.GetImageColor(&got, 1, 2), blue)
	rl.UpdateTextureRec(tex, rect2.MakeXYWH[float32](0, 0, 2, 1), colorsOf(2, blue))
	got = rl.LoadImageFromTexture(tex)
	check("UpdateTextureRec", []any{rl.GetImageColor(&got, 1, 0), rl.GetImageColor(&got, 2, 0)}, []any{blue, red})

	rects, err := rl.PackRects(64, 64, rl.NewRect(0, 40, 40), rl.NewRect(1, 20, 20), rl.NewRect(2, 24, 64))
	check("PackRects", err, nil)
	for _, r := range rects {
		check("PackRects size", r.X()+r.W() <= 64 && r.Y()+r.H() <= 64, true)
	}
	_, err = rl.PackRects(8, 8, rl.NewRect(0, 40, 40))
	check("PackRects of a large one", err != nil, true)
}

func colorsOf(n int, c colorex.RGBA) []colorex.RGBA {
	s := make([]colorex.RGBA, n)
	for i := range s {
		s[i] = c
	}
	return s
}

// drawn is the pixel in the middle of a texture that draw fills.
func drawn(draw func()) colorex.RGBA {
	target := rl.LoadRenderTexture(32, 32)
	defer rl.UnloadRenderTexture(target)
	rl.BeginTextureMode(target)
	rl.ClearBackground(rl.Black)
	draw()
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(target.Texture)
	defer rl.UnloadImage(img)
	return rl.GetImageColor(&img, 16, 16)
}

const (
	vs = `#version 300 es
in vec3 vertexPosition;
uniform mat4 mvp;
void main() { gl_Position = mvp*vec4(vertexPosition, 1.0); }`
	fs = `#version 300 es
precision highp float;
uniform vec4 tint;
uniform vec2 parts[2];
out vec4 color;
void main() { color = vec4(tint.r, parts[0].x, parts[1].y, 1.0); }`
	instancedVS = `#version 300 es
layout(location = 0) in vec2 corner;
layout(location = 1) in vec2 offset;
void main() { gl_Position = vec4(corner + offset, 0.0, 1.0); }`
	instancedFS = `#version 300 es
precision highp float;
out vec4 color;
void main() { color = vec4(0.0, 0.0, 1.0, 1.0); }`
)

func drawing() {
	check("DrawRectangle", drawn(func() { rl.DrawRectangle(0, 0, 32, 32, red) }), red)
	check("points", drawn(func() {
		rl.DrawTriangleFan([]vector2.Float32{vector2.Make[float32](0, 0), vector2.Make[float32](0, 32), vector2.Make[float32](32, 32), vector2.Make[float32](32, 0)}, blue)
	}), blue)

	s := rl.LoadShaderFromMemory(vs, fs)
	check("IsShaderValid", rl.IsShaderValid(s), true)
	check("Shader.Locs", s.GetLocation(rl.ShaderLocMatrixMvp), rl.GetShaderLocation(s, "mvp"))
	s.UpdateLocation(3, 7)
	check("Shader.UpdateLocation", s.GetLocation(3), 7)
	rl.SetShaderValue(s, rl.GetShaderLocation(s, "tint"), [4]float32{1, 0, 0, 0}, rl.ShaderUniformVec4)
	rl.SetShaderValueV(s, rl.GetShaderLocation(s, "parts"), []float32{1, 0, 0, 0}, rl.ShaderUniformVec2, 2)
	check("uniforms", drawn(func() {
		rl.BeginShaderMode(s)
		rl.DrawRectangle(0, 0, 32, 32, rl.White)
		rl.EndShaderMode()
	}), colorex.RGBA{R: 255, G: 255, A: 255})

	i := rl.LoadShaderFromMemory(instancedVS, instancedFS)
	vao := rl.LoadVertexArray()
	rl.EnableVertexArray(vao)
	corners := []float32{-0.5, -0.5, 0.5, -0.5, 0, 0.5}
	rl.LoadVertexBuffer(corners, false)
	rl.SetVertexAttribute(0, 2, rl.Float, false, 0, 0)
	rl.EnableVertexAttribute(0)
	offsets := []float32{5, 5, 0, 0}
	rl.LoadVertexBuffer(offsets, true)
	rl.SetVertexAttribute(1, 2, rl.Float, false, 0, 0)
	rl.EnableVertexAttribute(1)
	rl.SetVertexAttributeDivisor(1, 1)
	rl.DisableVertexArray()
	check("instances", drawn(func() {
		rl.DrawRenderBatchActive()
		rl.EnableShader(i.ID)
		rl.EnableVertexArray(vao)
		rl.DrawVertexArrayInstanced(0, 3, 2)
		rl.DisableVertexArray()
		rl.DisableShader()
	}), blue)
}

func text() {
	font := rl.GetFontDefault()
	check("Font.GetRecs", len(font.GetRecs()), font.GlyphCount)
	check("Font.GetRecs size", font.GetRecs()[33].Height() > 0, true)
	width := rl.MeasureText("raylib", 20)
	check("MeasureText", width > 40 && width < 90, true)
	check("MeasureTextEx", rl.MeasureTextEx(font, "raylib", 20, 2).X, float32(width))
}

func files() {
	asked := ""
	rl.SetLoadFileDataCallback(func(name string) []byte {
		asked += name + ";"
		// a call of raylib and a wait inside of a callback, and a larger stack
		rl.GetColor(1)
		time.Sleep(0)
		grow(1000)
		if name != "a.png" {
			return nil
		}
		return pngOf(blue, 5, 6)
	})
	img := rl.LoadImage("a.png")
	check("LoadFileData", []any{img.Width, img.Height, rl.GetImageColor(&img, 0, 0)}, []any{5, 6, blue})
	img = rl.LoadImage("none.png")
	check("LoadFileData of no file", []any{img.IsValid(), asked}, []any{false, "a.png;none.png;"})

	rl.SetLoadFileTextCallback(func(name string) string {
		return map[string]string{"vs": vs, "fs": fs}[name]
	})
	check("LoadFileText", rl.IsShaderValid(rl.LoadShader("vs", "fs")), true)
}

func grow(n int) int {
	var a [64]int
	a[n%64] = n
	if n > 0 {
		return grow(n-1) + a[n%64]
	}
	return 0
}

func events() {
	list := rl.NewAutomationEventList()
	check("NewAutomationEventList", len(list), 0)
	rl.SetAutomationEventList([]rl.AutomationEvent{{Frame: 1, Type: 2, Params: [4]int32{3, 4, 5, 6}}})
	check("CurrentAutomationEventList", rl.CurrentAutomationEventList(), "[{1 2 [3 4 5 6]}]")
	rl.ReleaseAutomationEventList()
	check("ReleaseAutomationEventList", len(rl.CurrentAutomationEventList()), 0)
}

func audio() {
	const rate = 8000
	var b bytes.Buffer
	samples := make([]int16, rate/10)
	for i := range samples {
		samples[i] = int16(3000 * math.Sin(float64(i)*2*math.Pi*440/rate))
	}
	size := uint32(len(samples) * 2)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, 36+size)
	b.WriteString("WAVEfmt ")
	binary.Write(&b, binary.LittleEndian, struct {
		Size           uint32
		Format, Chans  uint16
		Rate, ByteRate uint32
		Align, Bits    uint16
	}{16, 1, 1, rate, rate * 2, 2, 16})
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, size)
	binary.Write(&b, binary.LittleEndian, samples)

	w := rl.LoadWaveFromMemory(".wav", b.Bytes(), int32(b.Len()))
	check("LoadWaveFromMemory", []any{w.FrameCount, w.SampleRate, w.IsValid()}, []any{len(samples), rate, true})
	rl.InitAudioDevice()
	check("IsAudioDeviceReady", rl.IsAudioDeviceReady(), true)
	check("LoadSoundFromWave", rl.IsSoundValid(rl.LoadSoundFromWave(w)), true)
}

func style() {
	gui.SetStyle(gui.Control_DEFAULT, gui.DefaultProperty_TEXT_SIZE, 14)
	check("GetStyle", gui.GetStyle[int32](gui.Control_DEFAULT, gui.DefaultProperty_TEXT_SIZE), 14)
	check("IconText", gui.IconText(5, "x"), "#005#x")
}

func speed() {
	const n = 200000
	measure := func(name string, f func()) {
		start := time.Now()
		for range n {
			f()
		}
		fmt.Printf("%-16s %4.0f ns\n", name, float64(time.Since(start).Nanoseconds())/n)
	}
	measure("IsKeyDown", func() { rl.IsKeyDown(rl.KeyA) })
	measure("MeasureText", func() { rl.MeasureText("raylib", 20) })
	rl.BeginDrawing()
	measure("DrawRectangle", func() { rl.DrawRectangle(1, 2, 3, 4, red) })
	rl.EndDrawing()
}

func main() {
	rl.InitWindow(640, 360, "raylib-go")
	rl.SetTargetFPS(60)
	values()
	images()
	drawing()
	text()
	files()
	events()
	audio()
	style()
	fmt.Printf("checks: %d passed, %d failed\n", passed, failed)
	speed()

	var (
		clicks, frames int
		name           = "text"
		checked        bool
		scroll, item   int32
	)
	for !rl.WindowShouldClose() {
		frames++
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
		rl.DrawText(fmt.Sprintf("%d passed, %d failed", passed, failed), 20, 20, 20, rl.DarkGray)
		rl.DrawText(fmt.Sprintf("frame %d, clicks %d", frames, clicks), 20, 50, 20, rl.DarkGray)
		if gui.Button(rect2.MakeXYWH[float32](20, 90, 120, 30), "button") {
			clicks++
			fmt.Println("clicked", clicks)
		}
		checked = gui.CheckBox(rect2.MakeXYWH[float32](20, 135, 20, 20), "check", checked)
		gui.TextBox(rect2.MakeXYWH[float32](20, 170, 200, 30), &name, 32, checked)
		item = gui.ListViewEx(rect2.MakeXYWH[float32](260, 90, 160, 120), []string{"one", "two", "three"}, nil, &scroll, item)
		rl.DrawText(fmt.Sprintf("%q %d", name, item), 20, 220, 20, rl.Maroon)
		rl.DrawCircleV(rl.GetMousePosition(), 6, rl.Red)
		rl.EndDrawing()
	}
}

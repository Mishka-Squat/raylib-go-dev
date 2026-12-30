package rl

// The part of the binding that is not generated for wasm: here the functions
// whose work differs in a browser, or that hand C memory to Go.

import (
	"image"
	"syscall/js"
	"time"
	"unsafe"

	"github.com/Mishka-Squat/raylib-go/raylib/cmem"
	"goex/image/colorex"
	"golang.org/x/exp/constraints"
)

// frame gets a value when the browser is ready to draw the next frame.
var (
	frame        = make(chan struct{}, 1)
	requestFrame = js.Global().Get("requestAnimationFrame")
	onFrame      = js.FuncOf(func(js.Value, []js.Value) any {
		select {
		case frame <- struct{}{}:
		default:
		}
		return nil
	})
)

// EndDrawing - End canvas drawing and wait for the browser to show the frame.
// The browser runs only while no goroutine does, so a loop that draws has to
// wait here; its events come in the meantime.
func EndDrawing() {
	c_EndDrawing()
	requestFrame.Invoke(onFrame)
	<-frame
}

// WindowShouldClose is always false, the page is closed without asking.
func WindowShouldClose() bool {
	return false
}

// SetTargetFPS does nothing: EndDrawing waits for the display.
func SetTargetFPS[T constraints.Integer](fps T) {
}

// WaitTime - Wait for some time (halt program execution)
func WaitTime(seconds float64) {
	time.Sleep(time.Duration(seconds * float64(time.Second)))
}

// textAlloc is a C string for the arguments of one call.
func textAlloc(text string) *c_char {
	return c_CString(text)
}

// uniformSize is the size of count uniforms of a ShaderUniformDataType.
func uniformSize(typ, count int32) int {
	n := int32(1) // a sampler
	if typ < int32(ShaderUniformSampler2d) {
		n = typ%4 + 1 // vectors of float, int and uint, 1 to 4 each
	}
	return int(n*count) * 4
}

func pixelsSize(width, height, format int32) int {
	return int(c_GetPixelDataSize(width, height, format))
}

// UpdateTextureFromImage - Update GPU texture with the pixels of an image
func UpdateTextureFromImage(texture Texture2D, image Image) {
	w := (*[5]uint32)(unsafe.Pointer(&texture))
	w_UpdateTexture(w[0], w[1], w[2], w[3], w[4], uint32(image.Data))
}

func ReloadImageFromTexture(texture Texture2D, image Image) Image {
	image.Unload()
	return LoadImageFromTexture(texture)
}

// LoadImageColors - Get pixel data from image as a Color slice
func LoadImageColors(img Image) []colorex.RGBA {
	p := c_LoadImageColors(*img.cptr())
	defer cmem.Free(p)
	return cmem.Slice(cmem.Ptr[colorex.RGBA](p), int(img.Width*img.Height))
}

// UnloadImageColors - Unload color data loaded with LoadImageColors()
func UnloadImageColors(cols []colorex.RGBA) {
}

// ToImage converts a Image to Go image.Image
func (i *Image) ToImage() image.Image {
	p := c_LoadImageColors(*i.cptr())
	defer cmem.Free(p)
	img := image.NewRGBA(image.Rect(0, 0, int(i.Width), int(i.Height)))
	img.Pix = cmem.Bytes(p, len(img.Pix))
	return img
}

// ExportImageToMemory - Export image to memory buffer
func ExportImageToMemory(image Image, fileType string) []byte {
	var size c_int
	p := c_ExportImageToMemory(*image.cptr(), textAlloc(fileType), &size)
	if p == 0 {
		return nil
	}
	defer cmem.Free(p)
	return cmem.Bytes(p, int(size))
}

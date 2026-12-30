package rl

import (
	"fmt"
	"unsafe"

	"gamemath/rect2"
	"github.com/Mishka-Squat/raylib-go/raylib/cmem"
)

// PackRect is stbrp_rect.
type PackRect struct {
	id, w, h, x, y, wasPacked int32
}

//go:wasmimport raylib w_packRects
func w_packRects(width, height, n int32, rects uint32) int32

func (r PackRect) Id() int { return int(r.id) }

func (r PackRect) Rect() rect2.Float32 {
	return MakeRectangle(int(r.x), int(r.y), int(r.w), int(r.h))
}

func (r PackRect) X() int { return int(r.x) }

func (r PackRect) Y() int { return int(r.y) }

func (r PackRect) W() int { return int(r.w) }

func (r PackRect) H() int { return int(r.h) }

func NewRect(id int, w, h int) PackRect {
	return PackRect{id: int32(id), w: int32(w), h: int32(h)}
}

func PackRects(width, height int, rects ...PackRect) ([]PackRect, error) {
	if len(rects) == 0 {
		return rects, nil
	}
	defer cmem.Release(cmem.Mark())
	size := len(rects) * int(unsafe.Sizeof(rects[0]))
	p := cmem.In(unsafe.Pointer(&rects[0]), size)
	if w_packRects(int32(width), int32(height), int32(len(rects)), p) == 0 {
		return nil, fmt.Errorf("failed to pack rects")
	}
	cmem.Out(unsafe.Pointer(&rects[0]), p, size)
	return rects, nil
}

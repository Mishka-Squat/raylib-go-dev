// Package cmem copies memory between Go and the wasm module of raylib, which
// has a memory of its own, on GOOS=js. The C code is not reentrant, so all of it
// is for the one goroutine that draws.
package cmem

import "unsafe"

// Ptr is a pointer in a C struct: an address in the memory of C, 32 bits wide.
type Ptr[T any] uint32

//go:wasmimport raylib malloc
func malloc(n uint32) uint32

//go:wasmimport raylib free
func free(p uint32)

//go:wasmimport raylib strlen
func strlen(p uint32) uint32

//go:wasmimport raylib.mem in
func copyIn(dst uint32, src unsafe.Pointer, n uint32)

//go:wasmimport raylib.mem out
func copyOut(dst unsafe.Pointer, src uint32, n uint32)

// Scratch memory for the pointer arguments of a call is a stack. What does not
// fit is allocated and freed when the stack is released.
const scratchSize = 1 << 18

var (
	scratch uint32
	top     uint32
	large   []uint32
)

// State is a position in the scratch memory.
type State struct {
	top   uint32
	large int
}

// Mark is the position to Release after a call.
func Mark() State {
	return State{top, len(large)}
}

func Release(s State) {
	for _, p := range large[s.large:] {
		free(p)
	}
	large = large[:s.large]
	top = s.top
}

// Alloc is scratch memory of n bytes.
func Alloc(n int) uint32 {
	if scratch == 0 {
		scratch = malloc(scratchSize)
	}
	if n > scratchSize-int(top) {
		p := malloc(uint32(n))
		if p == 0 {
			panic("cmem: out of C memory")
		}
		large = append(large, p)
		return p
	}
	p := scratch + top
	top += uint32(n+7) &^ 7
	return p
}

// In copies n bytes to scratch memory. A nil pointer stays nil.
func In(src unsafe.Pointer, n int) uint32 {
	if src == nil || n <= 0 {
		return 0
	}
	p := Alloc(n)
	copyIn(p, src, uint32(n))
	return p
}

// Out copies n bytes from C memory.
func Out(dst unsafe.Pointer, src uint32, n int) {
	if dst != nil && src != 0 && n > 0 {
		copyOut(dst, src, uint32(n))
	}
}

// Malloc copies data to C memory that C may free.
func Malloc(data []byte) uint32 {
	p := malloc(uint32(max(len(data), 1)))
	if p == 0 {
		panic("cmem: out of C memory")
	}
	if len(data) > 0 {
		copyIn(p, unsafe.Pointer(&data[0]), uint32(len(data)))
	}
	return p
}

// Bytes is a copy of n bytes of C memory.
func Bytes(p uint32, n int) []byte {
	b := make([]byte, n)
	if n > 0 {
		copyOut(unsafe.Pointer(&b[0]), p, uint32(n))
	}
	return b
}

func Free(p uint32) { free(p) }

// Slice is a copy of an array of C memory.
func Slice[T any](p Ptr[T], n int) []T {
	s := make([]T, n)
	if n > 0 && p != 0 {
		copyOut(unsafe.Pointer(&s[0]), uint32(p), uint32(n)*uint32(unsafe.Sizeof(s[0])))
	}
	return s
}

// Load reads one element of an array of C memory.
func Load[T any](p Ptr[T], i int) T {
	var v T
	copyOut(unsafe.Pointer(&v), uint32(p)+uint32(i)*uint32(unsafe.Sizeof(v)), uint32(unsafe.Sizeof(v)))
	return v
}

// Store writes one element of an array of C memory.
func Store[T any](p Ptr[T], i int, v T) {
	copyIn(uint32(p)+uint32(i)*uint32(unsafe.Sizeof(v)), unsafe.Pointer(&v), uint32(unsafe.Sizeof(v)))
}

// Strings copies an array of n C strings in Go memory to scratch memory.
func Strings(p unsafe.Pointer, n int) uint32 {
	if p == nil || n <= 0 {
		return 0
	}
	a := make([]uint32, n)
	for i, s := range unsafe.Slice((**byte)(p), n) {
		if s == nil {
			continue
		}
		l := 1
		for *(*byte)(unsafe.Add(unsafe.Pointer(s), l-1)) != 0 {
			l++
		}
		a[i] = In(unsafe.Pointer(s), l)
	}
	return In(unsafe.Pointer(&a[0]), n*4)
}

// String is a copy of a C string in Go memory, with its zero.
func String(p uint32) unsafe.Pointer {
	if p == 0 {
		return nil
	}
	return unsafe.Pointer(&Bytes(p, int(strlen(p))+1)[0])
}

func Bool(b bool) uint32 {
	if b {
		return 1
	}
	return 0
}

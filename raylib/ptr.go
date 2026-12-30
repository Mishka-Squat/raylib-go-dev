//go:build !wasm

package rl

import "unsafe"

// Ptr and Pointer are the pointers in the structs that C and Go share. C has the
// memory of Go here; on wasm it has its own, see ptr_wasm.go.
type (
	Ptr[T any] = *T
	Pointer    = unsafe.Pointer
)

// bytesPointer is data for a struct of C, which does not free it.
func bytesPointer(data []byte) Pointer {
	return unsafe.Pointer(&data[0])
}

func ptrLoad[T any](p Ptr[T], i int32) T {
	return *(*T)(unsafe.Add(unsafe.Pointer(p), uintptr(i)*unsafe.Sizeof(*p)))
}

func ptrStore[T any](p Ptr[T], i int32, v T) {
	*(*T)(unsafe.Add(unsafe.Pointer(p), uintptr(i)*unsafe.Sizeof(*p))) = v
}

// ptrSlice is the array of n elements at p.
func ptrSlice[T any](p Ptr[T], n int32) []T {
	return unsafe.Slice(p, n)
}

package rl

import "github.com/Mishka-Squat/raylib-go/raylib/cmem"

// Ptr and Pointer are the pointers in the structs that C and Go share: addresses
// in the memory of C, as wide as there. Go cannot dereference them.
type (
	Ptr[T any] = cmem.Ptr[T]
	Pointer    = cmem.Ptr[byte]
)

// bytesPointer is a copy of data in C memory, UnloadImage and UnloadWave free it.
func bytesPointer(data []byte) Pointer {
	return Pointer(cmem.Malloc(data))
}

func ptrLoad[T any](p Ptr[T], i int32) T {
	return cmem.Load(p, int(i))
}

func ptrStore[T any](p Ptr[T], i int32, v T) {
	cmem.Store(p, int(i), v)
}

// ptrSlice is a copy of the array of n elements at p.
func ptrSlice[T any](p Ptr[T], n int32) []T {
	return cmem.Slice(p, int(n))
}

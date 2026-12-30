//go:build !wasm

package cmem

import (
	_ "embed"
	"strings"
)

//go:embed cmem_wasm.go
var source string

// Source is the source of this package for another wasm module.
func Source(module string) string {
	return strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "raylib", module)
}

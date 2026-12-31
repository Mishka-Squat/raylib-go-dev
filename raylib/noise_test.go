package rl

import (
	"testing"

	"gamemath/vector2"
)

func TestBlocksOfOtherSizes(t *testing.T) {
	makers := map[string]blockMaker{"plasma": NewPlasmaBlock, "perlin": NewPerlinBlock}
	source_size := vector2.MakeInt(6, 5)
	for name, newBlock := range makers {
		for _, size := range []int{3, 5, 9, 17} {
			block := newBlock(vector2.MakeInt(3, 2), size)
			if block.Size() != size {
				t.Fatalf("%s %d: Size() = %d", name, size, block.Size())
			}
			mn, mx := block.At(0, 0), block.At(0, 0)
			for y := range size {
				for x := range size {
					mn = min(mn, block.At(x, y))
					mx = max(mx, block.At(x, y))
				}
			}
			if mn != 0 || mx != 1 {
				t.Errorf("%s %d: values are in [%v, %v], want [0, 1]", name, size, mn, mx)
			}

			seen := map[vector2.Int]bool{}
			newBlock.upscale(source_size, size, func(tile_xy, source_xy vector2.Int) {
				seen[tile_xy] = true
				if want := newBlock.zoomSource(tile_xy, source_size, size); source_xy != want {
					t.Errorf("%s %d: the source of %v is %v, zoomSource gives %v", name, size, tile_xy, source_xy, want)
				}
			})
			if want := source_size.X * source_size.Y * size * size; len(seen) != want {
				t.Errorf("%s %d: visited %d cells, want %d", name, size, len(seen), want)
			}

			for y := range source_size.Y {
				for x := range source_size.X {
					xy := vector2.MakeInt(x, y)
					if got := newBlock.zoomSource(PlasmaBlockCell(xy, size), source_size, size); got != xy {
						t.Errorf("%s %d: the center of block %v takes cell %v", name, size, xy, got)
					}
				}
			}
		}
	}
}

func TestNewPlasmaBlockRejectsSizes(t *testing.T) {
	for _, size := range []int{-1, 0, 1, 2, 4, 6, 7, 8} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("size %d: no panic", size)
				}
			}()
			NewPlasmaBlock(vector2.Int{}, size)
		}()
	}
}

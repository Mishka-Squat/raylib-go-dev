package rl

import (
	"slices"
	"testing"

	"github.com/Mishka-Squat/gamemath/rect2"
	"github.com/Mishka-Squat/gamemath/vector2"
)

func atlasTestSet(n int, w, h float32) []TextureAtlasItem {
	return slices.Repeat([]TextureAtlasItem{{Rect: rect2.MakeSize(vector2.Make(w, h))}}, n)
}

func TestAtlasGridsStartEverySetOnANewRow(t *testing.T) {
	a := AtlasGrids{Width: 64}
	for _, set := range [][]TextureAtlasItem{
		atlasTestSet(3, 16, 16), // one row of 4
		atlasTestSet(9, 8, 8),   // 8 per row - two rows
		atlasTestSet(5, 32, 16), // 2 per row - three rows
	} {
		if _, err := a.Add(set); err != nil {
			t.Fatal(err)
		}
	}

	want := []AtlasGrid{
		{Origin: vector2.MakeInt(0, 0), Cell: vector2.MakeInt(16, 16), Columns: 4, Count: 3},
		{Origin: vector2.MakeInt(0, 16), Cell: vector2.MakeInt(8, 8), Columns: 8, Count: 9},
		{Origin: vector2.MakeInt(0, 32), Cell: vector2.MakeInt(32, 16), Columns: 2, Count: 5},
	}
	for i, g := range want {
		if a.Grids[i] != g {
			t.Errorf("grid %d: %+v, want %+v", i, a.Grids[i], g)
		}
	}
	if size := a.Size(); size != vector2.MakeInt(64, 32+3*16) {
		t.Errorf("size %v", size)
	}
	if r := a.Grids[1].Rect(8); r != rect2.MakeFloat32(vector2.MakeFloat32(0, 24), vector2.MakeFloat32(8, 8)) {
		t.Errorf("rect of the 9th 8 px tile %v", r)
	}
}

func TestAtlasGridsRejectABrokenSet(t *testing.T) {
	a := AtlasGrids{Width: 16}
	if _, err := a.Add(nil); err == nil {
		t.Error("an empty set is placed")
	}
	if _, err := a.Add(atlasTestSet(1, 32, 16)); err == nil {
		t.Error("a set wider than the atlas is placed")
	}
}

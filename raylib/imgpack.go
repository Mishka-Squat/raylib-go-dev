package rl

/*
#cgo CFLAGS: -I${SRCDIR}/../external/raylib/src -std=gnu99 -Wno-missing-braces -Wno-unused-result -Wno-implicit-function-declaration

#include "external/stb_rect_pack.h"
*/
import "C"
import (
	"fmt"
	"iter"
	"runtime"
	"slices"
	"unsafe"

	"github.com/Mishka-Squat/gamemath/rect2"
	"github.com/Mishka-Squat/gamemath/vector2"
	"github.com/Mishka-Squat/goex/image/colorex"
)

type PackContext struct {
	context C.stbrp_context
	nodes   []C.stbrp_node
}

type PackRect C.stbrp_rect

func (r PackRect) Id() int {
	return int(r.id)
}

func (r PackRect) Rect() rect2.Float32 {
	return MakeRectangle(int(r.x), int(r.y), int(r.w), int(r.h))
}

func (r PackRect) X() int {
	return int(r.x)
}

func (r PackRect) Y() int {
	return int(r.y)
}

func (r PackRect) W() int {
	return int(r.w)
}

func (r PackRect) H() int {
	return int(r.h)
}

func PackRects(width, height int, rects ...PackRect) ([]PackRect, error) {
	ctx := NewPackContext(width, height, len(rects))
	return ctx.PackRects(rects...)
}

func NewPackContext(width, height, size int) *PackContext {
	ctx := &PackContext{
		nodes: make([]C.stbrp_node, size),
	}
	C.stbrp_init_target(&ctx.context, C.int(width), C.int(height), unsafe.SliceData(ctx.nodes), C.int(len(ctx.nodes)))
	return ctx
}

func NewRect(id int, w, h int) PackRect {
	return PackRect{
		id: C.int(id),
		w:  C.stbrp_coord(w),
		h:  C.stbrp_coord(h),
	}
}

func (ctx *PackContext) PackRects(rects ...PackRect) ([]PackRect, error) {
	p := runtime.Pinner{}
	defer p.Unpin()

	crects := unsafe.SliceData(rects)
	p.Pin(ctx.context.active_head)
	p.Pin(ctx.context.free_head)
	res := C.stbrp_pack_rects(&ctx.context, (*C.stbrp_rect)(crects), C.int(len(rects)))

	if res == 0 {
		return nil, fmt.Errorf("failed to pack rects")
	}
	return rects, nil
}

type ImageAtlas struct {
	Image Image
	Atlas []rect2.Float32
}

func LoadImageAtlas(width, height int, fileNames ...string) (ImageAtlas, error) {
	images := make([]Image, len(fileNames))
	defer func() {
		for _, i := range images {
			i.Unload()
		}
	}()
	for i := range images {
		images[i] = LoadImage(fileNames[i])
	}

	rect := make([]PackRect, len(images))
	for i, img := range images {
		img_size := img.GetSize().AddXY(2, 2)
		rect[i].w = C.int(img_size.X)
		rect[i].h = C.int(img_size.Y)
	}
	icons, err := PackRects(width, height, rect...)
	if err != nil {
		return ImageAtlas{}, err
	}

	atlasImage := GenImageColor(width, height, Blank)
	atlasAtlas := make([]rect2.Float32, len(icons))
	for i, icon := range icons {
		rect := icon.Rect().ShrinkXYWH(1, 1, 1, 1)
		atlasAtlas[i] = rect
		images[i].DrawDef(&atlasImage, rect)
	}

	return ImageAtlas{
		Image: atlasImage,
		Atlas: atlasAtlas,
	}, nil
}

func LoadImageAtlasEx(width, height int, imgFn func(path string) Image, fileNames ...string) (ImageAtlas, error) {
	images := make([]Image, len(fileNames))
	defer func() {
		for _, i := range images {
			i.Unload()
		}
	}()
	for i := range images {
		images[i] = imgFn(fileNames[i])
	}

	rect := make([]PackRect, len(images))
	for i, img := range images {
		img_size := img.GetSize().AddXY(2, 2)
		rect[i].w = C.int(img_size.X)
		rect[i].h = C.int(img_size.Y)
	}
	icons, err := PackRects(width, height, rect...)
	if err != nil {
		return ImageAtlas{}, err
	}

	atlasImage := GenImageColor(width, height, Blank)
	atlasAtlas := make([]rect2.Float32, len(icons))
	for i, icon := range icons {
		rect := icon.Rect().ShrinkXYWH(1, 1, 1, 1)
		atlasAtlas[i] = rect
		images[i].DrawDef(&atlasImage, rect)
	}

	return ImageAtlas{
		Image: atlasImage,
		Atlas: atlasAtlas,
	}, nil
}

func (i *ImageAtlas) Unload() {
	li := i.Image
	i.Image = Image{}
	li.Unload()
}

type TextureAtlasItem struct {
	Texture *Texture2D
	Rect    rect2.Float32
}

func (t TextureAtlasItem) DrawExDef(position vector2.Float32) {
	DrawTexturePro(*t.Texture, t.Rect, rect2.MakeFloat32(position, t.Rect.Size), vector2.Zero[float32](), 0, White)
}

func (t TextureAtlasItem) DrawProDef(destRec rect2.Float32) {
	DrawTexturePro(*t.Texture, t.Rect, destRec, vector2.Zero[float32](), 0, White)
}

func (t TextureAtlasItem) DrawProTintedDef(destRec rect2.Float32, tint colorex.RGBA) {
	DrawTexturePro(*t.Texture, t.Rect, destRec, vector2.Zero[float32](), 0, tint)
}

type TextureAtlas struct {
	Texture Texture2D
	Atlas   []rect2.Float32
}

func LoadTextureAtlas(width, height int, fileNames ...string) (TextureAtlas, error) {
	ia, err := LoadImageAtlas(width, height, fileNames...)
	if err != nil {
		return TextureAtlas{}, err
	}
	defer ia.Unload()

	iaImage := ia.Image
	return TextureAtlas{
		Texture: LoadTextureFromImage(iaImage),
		Atlas:   ia.Atlas,
	}, nil
}

func LoadTextureAtlasSeq(width, height int, fileNames iter.Seq[string]) (TextureAtlas, error) {
	return LoadTextureAtlas(width, height, slices.Collect(fileNames)...)
}

func LoadTextureAtlasEx(width, height int, imgFn func(path string) Image, fileNames ...string) (TextureAtlas, error) {
	ia, err := LoadImageAtlasEx(width, height, imgFn, fileNames...)
	if err != nil {
		return TextureAtlas{}, err
	}
	defer ia.Unload()

	iaImage := ia.Image
	return TextureAtlas{
		Texture: LoadTextureFromImage(iaImage),
		Atlas:   ia.Atlas,
	}, nil
}

func LoadTextureAtlasExSeq(width, height int, imgFn func(path string) Image, fileNames iter.Seq[string]) (TextureAtlas, error) {
	return LoadTextureAtlasEx(width, height, imgFn, slices.Collect(fileNames)...)
}

func (t *TextureAtlas) Unload() {
	lt := t.Texture
	t.Texture = Texture2D{}
	lt.Unload()
}

// Export writes the atlas texture to an image file, for debugging. The atlas
// is a plain texture (not a render target), so it is not flipped.
func (t *TextureAtlas) Export(path string) error {
	if !t.Texture.IsValid() {
		return fmt.Errorf("texture atlas: no texture to export to %s", path)
	}
	img := LoadImageFromTexture(t.Texture)
	defer UnloadImage(img)
	if !ExportImage(img, path) {
		return fmt.Errorf("texture atlas: failed to export to %s", path)
	}
	return nil
}

func (t *TextureAtlas) GetItem(id int) TextureAtlasItem {
	return TextureAtlasItem{
		Texture: &t.Texture,
		Rect:    t.Atlas[id],
	}
}

func (t *TextureAtlas) GetItemSet(ids ...int) []TextureAtlasItem {
	itemSet := make([]TextureAtlasItem, len(ids))
	for i, id := range ids {
		itemSet[i] = t.GetItem(id)
	}
	return itemSet
}

func (t *TextureAtlas) GetItemSetIter(ids iter.Seq[int]) iter.Seq[TextureAtlasItem] {
	return func(yield func(TextureAtlasItem) bool) {
		for id := range ids {
			if !yield(t.GetItem(id)) {
				return
			}
		}
	}
}

func (t *TextureAtlas) ToItemSet() []TextureAtlasItem {
	itemSet := make([]TextureAtlasItem, len(t.Atlas))
	for i, item := range t.Atlas {
		itemSet[i] = TextureAtlasItem{
			Texture: &t.Texture,
			Rect:    item,
		}
	}
	return itemSet
}

// LoadImageAtlasGrid places source image i at row-major cell
// (i % columns, i / columns), i.e. pixel position (i%columns*tileSize.X,
// i/columns*tileSize.Y), with zero padding and no stb_rect_pack call.
// Every source image must be exactly tileSize; a mismatch is a load error.
// Atlas[i] == {Position: cell*tileSize, Size: tileSize} always, so index i
// and grid cell are identical by construction.
func LoadImageAtlasGrid(width, height int, tileSize vector2.Int, fileNames ...string) (ImageAtlas, error) {
	images := make([]Image, len(fileNames))
	defer func() {
		for _, i := range images {
			i.Unload()
		}
	}()
	for i := range images {
		images[i] = LoadImage(fileNames[i])
	}

	grid := AtlasGrid{Cell: tileSize, Columns: width / tileSize.X, Count: len(images)}
	atlasImage := GenImageColor(width, height, Blank)
	atlasAtlas := make([]rect2.Float32, len(images))
	for i, img := range images {
		if img.Width != int32(tileSize.X) || img.Height != int32(tileSize.Y) {
			return ImageAtlas{}, fmt.Errorf(
				"LoadImageAtlasGrid: %s is %dx%d, expected uniform tile %v",
				fileNames[i], img.Width, img.Height, tileSize)
		}
		rect := grid.Rect(i)
		atlasAtlas[i] = rect
		img.DrawDef(&atlasImage, rect)
	}
	return ImageAtlas{Image: atlasImage, Atlas: atlasAtlas}, nil
}

func LoadTextureAtlasGrid(width, height int, tileSize vector2.Int, fileNames ...string) (TextureAtlas, error) {
	ia, err := LoadImageAtlasGrid(width, height, tileSize, fileNames...)
	if err != nil {
		return TextureAtlas{}, err
	}
	defer ia.Unload()

	return TextureAtlas{
		Texture: LoadTextureFromImage(ia.Image),
		Atlas:   ia.Atlas,
	}, nil
}

func LoadTextureAtlasGridSeq(width, height int, tileSize vector2.Int, fileNames iter.Seq[string]) (TextureAtlas, error) {
	return LoadTextureAtlasGrid(width, height, tileSize, slices.Collect(fileNames)...)
}

// AtlasGrid is a grid of Count cells of Cell size in an atlas, Columns in a
// row, from Origin on: cell i is at Origin + (i%Columns, i/Columns) * Cell.
type AtlasGrid struct {
	Origin  vector2.Int
	Cell    vector2.Int
	Columns int
	Count   int
}

// Rect is the rect of cell i.
func (g AtlasGrid) Rect(i int) rect2.Float32 {
	xy := g.Origin.Add(vector2.MakeIndex(i, g.Columns).MulByVector(g.Cell))
	return rect2.MakeFloat32(xy, g.Cell)
}

// AtlasGrids lays out tile sets of loaded textures in an atlas Width pixels
// wide, a grid per set: the cell of a set is the size of its largest tile,
// every grid starts on a new row of its own cell size, the rest of its last
// row stays empty. The layout needs no GL; LoadImage/LoadTexture copy the
// tiles, each centered in its cell.
type AtlasGrids struct {
	Width  int
	Grids  []AtlasGrid
	sets   [][]TextureAtlasItem
	height int
}

// Add places the grid of set below the previous ones.
func (a *AtlasGrids) Add(set []TextureAtlasItem) (AtlasGrid, error) {
	var cell vector2.Int
	for _, t := range set {
		cell = vector2.Max(cell, t.Rect.Size.ToInt())
	}
	if cell.X <= 0 || cell.Y <= 0 {
		return AtlasGrid{}, fmt.Errorf("atlas grid: the set is empty (%d tiles of %v)", len(set), cell)
	}
	if cell.X > a.Width {
		return AtlasGrid{}, fmt.Errorf("atlas grid: the set is wider (%d) than the atlas (%d)", cell.X, a.Width)
	}
	cols := a.Width / cell.X
	g := AtlasGrid{Origin: vector2.MakeInt(0, a.height), Cell: cell, Columns: cols, Count: len(set)}
	a.height += (len(set) + cols - 1) / cols * cell.Y
	a.Grids = append(a.Grids, g)
	a.sets = append(a.sets, set)
	return g, nil
}

// Size is the pixel size of the atlas.
func (a *AtlasGrids) Size() vector2.Int {
	return vector2.MakeInt(a.Width, max(a.height, 1))
}

// LoadImage draws the tiles into an atlas image; Atlas are the rects of the
// tiles in set order.
func (a *AtlasGrids) LoadImage() ImageAtlas {
	size := a.Size()
	img := GenImageColor(size.X, size.Y, Blank)
	var rects []rect2.Float32

	// the textures the tiles are cut from, read back once each
	images := map[*Texture2D]Image{}
	defer func() {
		for _, src := range images {
			UnloadImage(src)
		}
	}()

	for gi, set := range a.sets {
		g := a.Grids[gi]
		for i, tile := range set {
			src, ok := images[tile.Texture]
			if !ok {
				src = LoadImageFromTexture(*tile.Texture)
				images[tile.Texture] = src
			}
			rect := tile.Rect.Pivot(AnchorCenter, g.Rect(i).Center()).Floor()
			ImageDrawImagePro(&img, src, tile.Rect, rect, vector2.Zero[float32](), 0, White)
			rects = append(rects, rect)
		}
	}
	return ImageAtlas{Image: img, Atlas: rects}
}

// LoadTexture is LoadImage uploaded to a texture.
func (a *AtlasGrids) LoadTexture() TextureAtlas {
	ia := a.LoadImage()
	defer ia.Unload()
	return TextureAtlas{Texture: LoadTextureFromImage(ia.Image), Atlas: ia.Atlas}
}

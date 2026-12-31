package rl

import (
	"fmt"

	"gamemath/vector2"
	"gamemath/vector3"
)

// PlasmaBlock is the square noise field of one block: one zoomed map cell
// occupies a Size by Size block of fine cells. NewPlasmaBlock and
// NewPerlinBlock normalize its values to [0, 1].
type PlasmaBlock struct {
	size   int
	values []float32
}

func makePlasmaBlock(size int) PlasmaBlock {
	return PlasmaBlock{size: size, values: make([]float32, size*size)}
}

// Size is the side of the block in fine cells.
func (b PlasmaBlock) Size() int { return b.size }

// At is the noise value of the subcell (x, y).
func (b PlasmaBlock) At(x, y int) float32 { return b.values[y*b.size+x] }

func (b PlasmaBlock) set(x, y int, v float32) { b.values[y*b.size+x] = v }

// normalize stretches the values to [0, 1]. A constant field becomes zero.
func (b PlasmaBlock) normalize() {
	mn, mx := b.values[0], b.values[0]
	for _, v := range b.values {
		mn = min(mn, v)
		mx = max(mx, v)
	}
	span := mx - mn
	if span <= 0 {
		clear(b.values)
		return
	}
	for i, v := range b.values {
		b.values[i] = (v - mn) / span
	}
}

// plasmaBaseSeed is the fixed seed of the plasma fill. The world does not
// store a seed, so a block's seed mixes this constant with the block
// coordinates: the same save gives the same map on every load.
const plasmaBaseSeed uint64 = 0x9E3779B97F4A7C15

// plasmaRandom is a small splitmix64 generator, enough for a deterministic
// plasma block without any state shared between blocks.
type plasmaRandom uint64

func (r *plasmaRandom) next() float32 {
	*r += 0x9E3779B97F4A7C15
	z := uint64(*r)
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	z ^= z >> 31
	return float32(z>>40) / float32(1<<24)
}

// plasmaSeedAt is the seed of the plasma block of block_xy.
func plasmaSeedAt(block_xy vector2.Int) uint64 {
	return plasmaBaseSeed ^
		uint64(uint32(block_xy.X))*0x9E3779B97F4A7C15 ^
		uint64(uint32(block_xy.Y))*0xBF58476D1CE4E5B9
}

// NewPlasmaBlock builds the random diamond-square field of one block: the
// corners are random, then every midpoint is the average of its known
// neighbours plus a random displacement that halves every subdivision step.
// The subdivision needs a block_size of 2^n+1: 3, 5, 9, 17...; it panics on
// any other.
func NewPlasmaBlock(block_xy vector2.Int, block_size int) PlasmaBlock {
	last := block_size - 1
	if last < 2 || last&(last-1) != 0 {
		panic(fmt.Sprintf("rl: plasma block size %d is not 2^n+1 with n >= 1", block_size))
	}

	b := makePlasmaBlock(block_size)
	r := plasmaRandom(plasmaSeedAt(block_xy))
	b.set(0, 0, r.next())
	b.set(last, 0, r.next())
	b.set(0, last, r.next())
	b.set(last, last, r.next())

	for step := last; step >= 2; step /= 2 {
		half := step / 2
		amp := float32(step) / float32(last)

		// Square step: the center of every square is the average of its
		// four corners plus a random displacement.
		for y := 0; y < last; y += step {
			for x := 0; x < last; x += step {
				sum := b.At(x, y) + b.At(x+step, y) + b.At(x, y+step) + b.At(x+step, y+step)
				b.set(x+half, y+half, sum*0.25+(r.next()-0.5)*amp)
			}
		}

		// Diamond step: the midpoint of every edge is the average of its
		// already known neighbours plus a random displacement. Border
		// midpoints average only the neighbours inside the block.
		for y := range block_size {
			for x := range block_size {
				if !((x%step == half && y%step == 0) || (y%step == half && x%step == 0)) {
					continue
				}
				sum, n := float32(0), 0
				if x >= half {
					sum += b.At(x-half, y)
					n++
				}
				if x+half < block_size {
					sum += b.At(x+half, y)
					n++
				}
				if y >= half {
					sum += b.At(x, y-half)
					n++
				}
				if y+half < block_size {
					sum += b.At(x, y+half)
					n++
				}
				b.set(x, y, sum/float32(n)+(r.next()-0.5)*amp)
			}
		}
	}

	b.normalize()
	return b
}

// plasmaNoiseScale is the Perlin noise frequency in fine map cells, the same
// scale the old zoom noise used.
const plasmaNoiseScale float32 = 0.13

// plasmaNoisePlane is the z coordinate of the Perlin noise plane sampled for
// the field.
const plasmaNoisePlane float32 = 1

// NewPerlinBlock builds the Perlin noise field of one block. This is the
// separate alternative to the random diamond-square NewPlasmaBlock; it takes
// any positive block_size.
func NewPerlinBlock(block_xy vector2.Int, block_size int) PlasmaBlock {
	b := makePlasmaBlock(block_size)
	origin := block_xy.ScaleI(block_size)
	for y := range block_size {
		for x := range block_size {
			b.set(x, y, GenPerlinNoise3(vector3.Make(
				float32(origin.X+x)*plasmaNoiseScale,
				float32(origin.Y+y)*plasmaNoiseScale,
				plasmaNoisePlane,
			))/PerlinNoizeMagnitude)
		}
	}
	b.normalize()
	return b
}

// PlasmaFraction is the position of subcell i in [0, 1] inside a block of
// block_size: the center of the subcell, so the first and the last one never sit on an edge.
func PlasmaFraction(i, block_size int) float32 {
	return (float32(i) + 0.5) / float32(block_size)
}

// PlasmaCenteredFraction is the subcell position relative to the center of
// its source block, in source-cell units: negative - left/up of the center,
// positive - right/down. The source tile occupies the whole block, so its
// center lies in the middle of the block.
func PlasmaCenteredFraction(i, block_size int) float32 {
	return PlasmaFraction(i, block_size) - 0.5
}

// PlasmaPickCorner picks one of the four neighbouring source cells of a
// plasma block: (0,0) the block's own cell, (1,0) right, (0,1) down and
// (1,1) the diagonal. The bilinear mixing weights set the size of each
// candidate's interval; the plasma coefficient p chooses the interval.
func PlasmaPickCorner(p, fx, fy float32) (dx, dy int) {
	p = min(p, 0.999999)
	w00 := (1 - fx) * (1 - fy)
	w10 := fx * (1 - fy)
	w01 := (1 - fx) * fy
	switch {
	case p < w00:
		return 0, 0
	case p < w00+w10:
		return 1, 0
	case p < w00+w10+w01:
		return 0, 1
	default:
		return 1, 1
	}
}

func clampCell(v, size int) int {
	return min(max(v, 0), size-1)
}

// PlasmaBlockSource is the source cell of subcell sub of the block block_xy.
func PlasmaBlockSource(block PlasmaBlock, block_xy, sub, source_size vector2.Int) vector2.Int {
	fx := PlasmaCenteredFraction(sub.X, block.Size())
	fy := PlasmaCenteredFraction(sub.Y, block.Size())
	x0, y0 := block_xy.X, block_xy.Y
	if fx < 0 {
		x0--
		fx += 1
	}
	if fy < 0 {
		y0--
		fy += 1
	}
	dx, dy := PlasmaPickCorner(block.At(sub.X, sub.Y), fx, fy)
	return vector2.MakeInt(
		clampCell(x0+dx, source_size.X),
		clampCell(y0+dy, source_size.Y),
	)
}

// blockMaker is NewPlasmaBlock or NewPerlinBlock.
type blockMaker func(block_xy vector2.Int, block_size int) PlasmaBlock

func (newBlock blockMaker) upscale(source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	for by := range source_size.Y {
		for bx := range source_size.X {
			newBlock.upscaleBlock(vector2.MakeInt(bx, by), source_size, block_size, visit)
		}
	}
}

func (newBlock blockMaker) upscaleBlock(block_xy, source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	block := newBlock(block_xy, block_size)
	origin := block_xy.ScaleI(block_size)
	for j := range block_size {
		for i := range block_size {
			sub := vector2.MakeInt(i, j)
			visit(origin.Add(sub), PlasmaBlockSource(block, block_xy, sub, source_size))
		}
	}
}

func (newBlock blockMaker) zoomSource(tile_xy, source_size vector2.Int, block_size int) vector2.Int {
	block_xy := vector2.MakeInt(tile_xy.X/block_size, tile_xy.Y/block_size)
	return PlasmaBlockSource(
		newBlock(block_xy, block_size),
		block_xy,
		vector2.MakeInt(tile_xy.X%block_size, tile_xy.Y%block_size),
		source_size,
	)
}

// PlasmaUpscale walks every cell of the grid of source_size zoomed block_size
// times and gives it the source cell the random plasma block chose for it.
// Each source block builds its plasma field once. See NewPlasmaBlock for the
// sizes a block can have.
func PlasmaUpscale(source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	blockMaker(NewPlasmaBlock).upscale(source_size, block_size, visit)
}

// PerlinUpscale is PlasmaUpscale with the Perlin noise field instead of the
// random diamond-square plasma field.
func PerlinUpscale(source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	blockMaker(NewPerlinBlock).upscale(source_size, block_size, visit)
}

// PlasmaUpscaleBlock is PlasmaUpscale for the cells of one block.
func PlasmaUpscaleBlock(block_xy, source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	blockMaker(NewPlasmaBlock).upscaleBlock(block_xy, source_size, block_size, visit)
}

// PerlinUpscaleBlock is PerlinUpscale for the cells of one block.
func PerlinUpscaleBlock(block_xy, source_size vector2.Int, block_size int, visit func(tile_xy, source_xy vector2.Int)) {
	blockMaker(NewPerlinBlock).upscaleBlock(block_xy, source_size, block_size, visit)
}

// PlasmaZoomSource returns the source cell whose terrain fills the zoomed cell
// tile_xy of a map of source_size with the random plasma field.
func PlasmaZoomSource(tile_xy, source_size vector2.Int, block_size int) vector2.Int {
	return blockMaker(NewPlasmaBlock).zoomSource(tile_xy, source_size, block_size)
}

// PerlinZoomSource is PlasmaZoomSource with the Perlin noise field.
func PerlinZoomSource(tile_xy, source_size vector2.Int, block_size int) vector2.Int {
	return blockMaker(NewPerlinBlock).zoomSource(tile_xy, source_size, block_size)
}

// PlasmaBlockCell is the center cell of the source cell's block of an odd
// block_size. The centered plasma interpolation gives the block's own cell the
// whole mixing weight there, so units, colonies and rivers stay on their
// terrain.
func PlasmaBlockCell(source_xy vector2.Int, block_size int) vector2.Int {
	center := block_size / 2
	return source_xy.ScaleI(block_size).AddXY(center, center)
}

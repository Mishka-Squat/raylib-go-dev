package rl

import (
	"gamemath/vector2"
	"gamemath/vector3"
)

// PlasmaBlockSize is the side of a plasma block in fine cells: one zoomed map
// cell occupies a PlasmaBlockSize by PlasmaBlockSize block.
const PlasmaBlockSize = 5

// PlasmaBlockCenter is the center subcell of a plasma block.
const PlasmaBlockCenter = PlasmaBlockSize / 2

// PlasmaBlock is the PlasmaBlockSize by PlasmaBlockSize noise field of one
// block. Its values are normalized to [0, 1].
type PlasmaBlock [PlasmaBlockSize][PlasmaBlockSize]float32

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

// newPlasmaBlock builds the diamond-square field of one block: the corners
// are random, then every midpoint is the average of its known neighbours plus
// a random displacement that halves every subdivision step.
func newPlasmaBlock(seed uint64) (g PlasmaBlock) {
	r := plasmaRandom(seed)
	g[0][0] = r.next()
	g[0][PlasmaBlockSize-1] = r.next()
	g[PlasmaBlockSize-1][0] = r.next()
	g[PlasmaBlockSize-1][PlasmaBlockSize-1] = r.next()

	for size := PlasmaBlockSize - 1; size >= 2; size /= 2 {
		half := size / 2
		amp := float32(size) / float32(PlasmaBlockSize-1)

		// Square step: the center of every square is the average of its
		// four corners plus a random displacement.
		for y := 0; y+size < PlasmaBlockSize; y += size {
			for x := 0; x+size < PlasmaBlockSize; x += size {
				g[y+half][x+half] = (g[y][x]+g[y][x+size]+g[y+size][x]+g[y+size][x+size])*0.25 +
					(r.next()-0.5)*amp
			}
		}

		// Diamond step: the midpoint of every edge is the average of its
		// already known neighbours plus a random displacement. Border
		// midpoints average only the neighbours inside the block.
		for y := range PlasmaBlockSize {
			for x := range PlasmaBlockSize {
				if !((x%size == half && y%size == 0) || (y%size == half && x%size == 0)) {
					continue
				}
				sum, n := float32(0), 0
				if x >= half {
					sum += g[y][x-half]
					n++
				}
				if x+half < PlasmaBlockSize {
					sum += g[y][x+half]
					n++
				}
				if y >= half {
					sum += g[y-half][x]
					n++
				}
				if y+half < PlasmaBlockSize {
					sum += g[y+half][x]
					n++
				}
				g[y][x] = sum/float32(n) + (r.next()-0.5)*amp
			}
		}
	}

	mn, mx := g[0][0], g[0][0]
	for y := range PlasmaBlockSize {
		for x := range PlasmaBlockSize {
			mn = min(mn, g[y][x])
			mx = max(mx, g[y][x])
		}
	}
	span := mx - mn
	if span <= 0 {
		return g // a constant field but not a real plasma field; keep zero
	}
	for y := range PlasmaBlockSize {
		for x := range PlasmaBlockSize {
			g[y][x] = (g[y][x] - mn) / span
		}
	}
	return g
}

// NewPlasmaBlock builds the random diamond-square field of one block.
func NewPlasmaBlock(block_xy vector2.Int) PlasmaBlock {
	return newPlasmaBlock(plasmaSeedAt(block_xy))
}

// plasmaNoiseScale is the Perlin noise frequency in fine map cells, the same
// scale the old zoom noise used.
const plasmaNoiseScale float32 = 0.13

// plasmaNoisePlane is the z coordinate of the Perlin noise plane sampled for
// the field.
const plasmaNoisePlane float32 = 1

// NewPerlinBlock builds the Perlin noise field of one block. This is the
// separate alternative to the random diamond-square NewPlasmaBlock.
func NewPerlinBlock(block_xy vector2.Int) (g PlasmaBlock) {
	origin := block_xy.ScaleI(PlasmaBlockSize)
	mn, mx := float32(0), float32(0)
	for y := range PlasmaBlockSize {
		for x := range PlasmaBlockSize {
			v := GenPerlinNoise3(vector3.Make(
				float32(origin.X+x)*plasmaNoiseScale,
				float32(origin.Y+y)*plasmaNoiseScale,
				plasmaNoisePlane,
			)) / PerlinNoizeMagnitude
			g[y][x] = v
			if x == 0 && y == 0 {
				mn, mx = v, v
			} else {
				mn = min(mn, v)
				mx = max(mx, v)
			}
		}
	}
	span := mx - mn
	if span <= 0 {
		return PlasmaBlock{}
	}
	for y := range PlasmaBlockSize {
		for x := range PlasmaBlockSize {
			g[y][x] = (g[y][x] - mn) / span
		}
	}
	return g
}

// PlasmaFraction is the position of subcell i in [0, 1] inside its block: the
// center of the subcell, so the first and the last one never sit on an edge.
func PlasmaFraction(i int) float32 {
	return (float32(i) + 0.5) / float32(PlasmaBlockSize)
}

// PlasmaCenteredFraction is the subcell position relative to the center of
// its source block, in source-cell units: negative - left/up of the center,
// positive - right/down. The source tile occupies the whole block, so its
// center lies in the middle of the PlasmaBlockSize by PlasmaBlockSize block.
func PlasmaCenteredFraction(i int) float32 {
	return PlasmaFraction(i) - 0.5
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
	fx := PlasmaCenteredFraction(sub.X)
	fy := PlasmaCenteredFraction(sub.Y)
	x0, y0 := block_xy.X, block_xy.Y
	if fx < 0 {
		x0--
		fx += 1
	}
	if fy < 0 {
		y0--
		fy += 1
	}
	dx, dy := PlasmaPickCorner(block[sub.Y][sub.X], fx, fy)
	return vector2.MakeInt(
		clampCell(x0+dx, source_size.X),
		clampCell(y0+dy, source_size.Y),
	)
}

func upscale(blockAt func(vector2.Int) PlasmaBlock, source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	for by := range source_size.Y {
		for bx := range source_size.X {
			upscaleBlock(blockAt, vector2.MakeInt(bx, by), source_size, visit)
		}
	}
}

func upscaleBlock(blockAt func(vector2.Int) PlasmaBlock, block_xy, source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	block := blockAt(block_xy)
	origin := block_xy.ScaleI(PlasmaBlockSize)
	for j := range PlasmaBlockSize {
		for i := range PlasmaBlockSize {
			sub := vector2.MakeInt(i, j)
			visit(origin.Add(sub), PlasmaBlockSource(block, block_xy, sub, source_size))
		}
	}
}

// PlasmaUpscale walks every cell of the zoomed grid of source_size and gives
// it the source cell the random plasma block chose for it. Each source block
// builds its plasma field once.
func PlasmaUpscale(source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	upscale(NewPlasmaBlock, source_size, visit)
}

// PerlinUpscale is PlasmaUpscale with the Perlin noise field instead of the
// random diamond-square plasma field.
func PerlinUpscale(source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	upscale(NewPerlinBlock, source_size, visit)
}

// PlasmaUpscaleBlock is PlasmaUpscale for the cells of one block.
func PlasmaUpscaleBlock(block_xy, source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	upscaleBlock(NewPlasmaBlock, block_xy, source_size, visit)
}

// PerlinUpscaleBlock is PerlinUpscale for the cells of one block.
func PerlinUpscaleBlock(block_xy, source_size vector2.Int, visit func(tile_xy, source_xy vector2.Int)) {
	upscaleBlock(NewPerlinBlock, block_xy, source_size, visit)
}

func zoomSource(blockAt func(vector2.Int) PlasmaBlock, tile_xy, source_size vector2.Int) vector2.Int {
	block_xy := vector2.MakeInt(tile_xy.X/PlasmaBlockSize, tile_xy.Y/PlasmaBlockSize)
	return PlasmaBlockSource(
		blockAt(block_xy),
		block_xy,
		vector2.MakeInt(tile_xy.X%PlasmaBlockSize, tile_xy.Y%PlasmaBlockSize),
		source_size,
	)
}

// PlasmaZoomSource returns the source cell whose terrain fills the zoomed cell
// tile_xy of a map of source_size with the random plasma field.
func PlasmaZoomSource(tile_xy, source_size vector2.Int) vector2.Int {
	return zoomSource(NewPlasmaBlock, tile_xy, source_size)
}

// PerlinZoomSource is PlasmaZoomSource with the Perlin noise field.
func PerlinZoomSource(tile_xy, source_size vector2.Int) vector2.Int {
	return zoomSource(NewPerlinBlock, tile_xy, source_size)
}

// PlasmaBlockCell is the center cell of the source cell's block. The centered
// plasma interpolation gives the block's own cell the whole mixing weight
// there, so units, colonies and rivers stay on their terrain.
func PlasmaBlockCell(save_xy vector2.Int) vector2.Int {
	return save_xy.ScaleI(PlasmaBlockSize).AddXY(PlasmaBlockCenter, PlasmaBlockCenter)
}

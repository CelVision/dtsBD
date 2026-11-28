package engine

// SpatialGrid implements an O(1) cell-lookup Uniform Grid across the 90m x 90m torus.
type SpatialGrid struct {
	cells [GridCols * GridCols][]uint64
}

func (g *SpatialGrid) Clear() {
	for i := range g.cells {
		g.cells[i] = g.cells[i][:0]
	}
}

func cellIndex(x, y float64) (int, int) {
	wx := WrapCoord(x, MapSize)
	wy := WrapCoord(y, MapSize)
	cx := int(wx / GridCellSize)
	cy := int(wy / GridCellSize)
	if cx < 0 {
		cx = 0
	} else if cx >= GridCols {
		cx = GridCols - 1
	}
	if cy < 0 {
		cy = 0
	} else if cy >= GridCols {
		cy = GridCols - 1
	}
	return cx, cy
}

// Insert registers an entity ID at its wrapped (x, y) position.
func (g *SpatialGrid) Insert(id uint64, x, y float64) {
	cx, cy := cellIndex(x, y)
	idx := cy*GridCols + cx
	g.cells[idx] = append(g.cells[idx], id)
}

// Remove deletes an entity ID from its wrapped (x, y) cell if present.
func (g *SpatialGrid) Remove(id uint64, x, y float64) {
	cx, cy := cellIndex(x, y)
	idx := cy*GridCols + cx
	slice := g.cells[idx]
	for i, v := range slice {
		if v == id {
			slice[i] = slice[len(slice)-1]
			g.cells[idx] = slice[:len(slice)-1]
			return
		}
	}
}

// QueryRadius returns candidate entity IDs from all grid cells within Manhattan cell steps
// covering radius on the torus. Callers still perform exact TorusDistSq checks.
func (g *SpatialGrid) QueryRadius(x, y, radius float64) []uint64 {
	if radius >= MapSize*0.5 {
		var all []uint64
		for i := range g.cells {
			all = append(all, g.cells[i]...)
		}
		return all
	}
	cx, cy := cellIndex(x, y)
	span := int(radius/GridCellSize) + 1
	if span*2+1 >= GridCols {
		var all []uint64
		for i := range g.cells {
			all = append(all, g.cells[i]...)
		}
		return all
	}

	var seen [GridCols * GridCols]bool
	var out []uint64
	for dy := -span; dy <= span; dy++ {
		ny := ((cy+dy)%GridCols + GridCols) % GridCols
		for dx := -span; dx <= span; dx++ {
			nx := ((cx+dx)%GridCols + GridCols) % GridCols
			idx := ny*GridCols + nx
			if seen[idx] {
				continue
			}
			seen[idx] = true
			out = append(out, g.cells[idx]...)
		}
	}
	return out
}

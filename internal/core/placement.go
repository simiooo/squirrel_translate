package core

// Place works in physical screen pixels, including negative monitor origins.
// DPI conversion belongs at the native API boundary, never in this algorithm.
func Place(anchor, work Rect, width, height, gap int) Rect {
	width = min(width, work.Width)
	height = min(height, work.Height)
	x := anchor.X
	y := anchor.Y + anchor.Height + gap
	if y+height > work.Y+work.Height {
		y = anchor.Y - height - gap
	}
	x = max(work.X, min(x, work.X+work.Width-width))
	y = max(work.Y, min(y, work.Y+work.Height-height))
	return Rect{x, y, width, height}
}

// PlaceCentered works like Place but centers the popup horizontally on the
// anchor, keeping it visually attached to the selection instead of left-aligned
// to the anchor's edge.
func PlaceCentered(anchor, work Rect, width, height, gap int) Rect {
	r := Place(anchor, work, width, height, gap)
	x := anchor.X + (anchor.Width-r.Width)/2
	x = max(work.X, min(x, work.X+work.Width-r.Width))
	r.X = x
	return r
}

// PlaceRemembered restores saved physical bounds clamped to work, cascading
// away from any already-open windows occupying the same top-left slot so
// multiple floating windows remain visible side by side.
func PlaceRemembered(saved, work Rect, occupied []Rect, step int) Rect {
	if work.Width <= 0 || work.Height <= 0 {
		return saved
	}
	w := max(1, min(saved.Width, work.Width))
	h := max(1, min(saved.Height, work.Height))
	x := max(work.X, min(saved.X, work.X+work.Width-w))
	y := max(work.Y, min(saved.Y, work.Y+work.Height-h))
	if step <= 0 {
		step = 28
	}
	const near = 16
	for attempt := 0; attempt < 12; attempt++ {
		clash := false
		for _, other := range occupied {
			dx, dy := x-other.X, y-other.Y
			if dx < 0 {
				dx = -dx
			}
			if dy < 0 {
				dy = -dy
			}
			if dx <= near && dy <= near {
				clash = true
				break
			}
		}
		if !clash {
			break
		}
		nx, ny := x+step, y+step
		if nx+w > work.X+work.Width {
			nx = work.X + ((nx - work.X) % max(1, work.Width-w+1))
		}
		if ny+h > work.Y+work.Height {
			ny = work.Y + ((ny - work.Y) % max(1, work.Height-h+1))
		}
		x, y = max(work.X, min(nx, work.X+work.Width-w)), max(work.Y, min(ny, work.Y+work.Height-h))
	}
	return Rect{X: x, Y: y, Width: w, Height: h}
}

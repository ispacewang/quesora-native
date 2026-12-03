package diagram

// MovablePoint is the current board-space position after applying curve constraints.
type MovablePoint struct {
	Key      string
	Position Point
}

func (e Element) moveKey() string {
	if e.Opts.Fixed || (e.Type != "point" && e.Type != "glider") {
		return ""
	}
	if e.Opts.ID != "" {
		return e.Opts.ID
	}
	return e.Opts.Name
}

// BoardPointer maps a location in a centered, unzoomed image to board coordinates
// and reports the board distance corresponding to one device-independent pixel.
func (cfg Config) BoardPointer(x, y, width, height float64) (Point, float64) {
	b := cfg.Bounds
	if len(b) != 4 || width <= 0 || height <= 0 {
		return Point{}, 0
	}
	fit := min(width/640, height/380)
	scale := min(600/(b[2]-b[0]), 340/(b[1]-b[3])) * fit
	return Point{(x-width/2)/scale + (b[0]+b[2])/2, (height/2-y)/scale + (b[1]+b[3])/2}, 1 / scale
}

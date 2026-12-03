package diagram

import (
	"strings"
	"testing"
)

func TestMovablePointUpdatesDependentGeometry(t *testing.T) {
	cfg, err := Parse([]byte(`{"elements":[{"type":"midpoint","attrs":["A","B"],"opts":{"name":"M"}},{"type":"segment","attrs":["A","M"]},{"type":"point","attrs":[0,0],"opts":{"name":"A"}},{"type":"point","attrs":[2,0],"opts":{"name":"B","fixed":true}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	original, _ := cfg.SVG()
	svg, points, err := cfg.Interactive(nil, map[string]Point{"A": {2, 2}, "B": {4, 4}})
	if err != nil || len(points) != 1 || points[0].Position != (Point{2, 2}) || original == svg || !strings.Contains(svg, `cx="388.00" cy="156.00"`) {
		t.Fatal(points, err, svg)
	}
	again, _ := cfg.SVG()
	if again != original {
		t.Fatal("export changed")
	}
}

package mathtext

import (
	"strings"
	"testing"
)

func TestDisplayDerivation(t *testing.T) {
	source := "求解\n" + `\begin{align*}f(x)&=\boxed{x^2}\\g(x)&=\sum_{\substack{i=1\\j=2}}^n i\\h(x)&\xrightarrow{x\to0}0\end{align*}` + "\n证明完毕"
	parts := Split(source)
	if len(parts) != 3 || parts[1].Kind != Display {
		t.Fatalf("display parts: %#v", parts)
	}
	if _, err := Render(parts[1].TeX, 19, true); err != nil {
		t.Fatal(err)
	}
	blocks := DisplayBlocks(parts[1].TeX, 2)
	if len(blocks) != 2 || !strings.Contains(blocks[0], `i=1\\j=2`) {
		t.Fatal(blocks)
	}
	for _, block := range blocks {
		if _, err := Render(block, 19, true); err != nil {
			t.Fatal(block, err)
		}
	}
	nested := `\begin{aligned}a&=\begin{pmatrix}1\\2\end{pmatrix}\\b&=2\end{aligned}`
	if blocks := DisplayBlocks(nested, 1); len(blocks) != 2 || !strings.Contains(blocks[0], `1\\2`) {
		t.Fatal(blocks)
	}
}

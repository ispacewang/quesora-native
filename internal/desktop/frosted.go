// 局部磨砂表面的背景采样着色器。模糊只作用于表面，按钮文字在其后清晰绘制。

package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Only the surface samples and blurs the backdrop; labels paint sharply after it.
var frostedSurface = shader.MustCompile(`package desktop
var Tint vec4
func Fragment(dst vec4,pos vec2)vec4{
 b:=backdropSample(pos)
 return vec4(mix(b.rgb,Tint.rgb,Tint.a),1)
}
`)

func paintFrostedSurface(p *ui.Painter, r ui.Rect, tint s.Color) {
	frostedSurface.Draw(p, r, shader.Options{BackdropBlur: 9, Uniforms: map[string]any{"Tint": tint}})
}

package mathtext

import "strings"

// These document-level math environments use the renderer's math-mode equivalent.
var displayEnvironments = map[string]string{
	"align": "aligned", "align*": "aligned", "gather": "gathered", "gather*": "gathered",
	"equation": "", "equation*": "", "multline": "gathered", "multline*": "gathered",
}

func environmentStart(s string) (string, string, bool) {
	if !strings.HasPrefix(s, `\begin{`) {
		return "", "", false
	}
	_, nameAndRest, _ := strings.Cut(s, "{")
	name, _, ok := strings.Cut(nameAndRest, "}")
	if !ok {
		return "", "", false
	}
	_, ok = displayEnvironments[name]
	return `\begin{` + name + "}", `\end{` + name + "}", ok
}

func normalizeDisplay(s string) string {
	s = strings.TrimSpace(s)
	open, close, ok := environmentStart(s)
	if !ok || !strings.HasSuffix(s, close) {
		return s
	}
	body := strings.TrimSpace(s[len(open) : len(s)-len(close)])
	name := displayEnvironments[open[len(`\begin{`):len(open)-1]]
	if name == "" {
		return body
	}
	return `\begin{` + name + "}" + body + `\end{` + name + "}"
}

// DisplayBlocks splits long derivations at outer row boundaries. Matrices,
// cases and stacked limits nested inside a row must stay together on paper.
func DisplayBlocks(tex string, maxRows int) []string {
	whole := []string{tex}
	if maxRows < 1 {
		return whole
	}
	s := normalizeDisplay(tex)
	for _, name := range []string{"aligned", "gathered"} {
		open, close := `\begin{`+name+"}", `\end{`+name+"}"
		if !strings.HasPrefix(s, open) || !strings.HasSuffix(s, close) {
			continue
		}
		body := s[len(open) : len(s)-len(close)]
		var blocks []string
		depth, env, rows, start := 0, 0, 1, 0
		for i := 0; i < len(body); i++ {
			switch body[i] {
			case '{':
				depth++
			case '}':
				depth--
			case '\\':
				switch {
				case strings.HasPrefix(body[i:], `\begin{`):
					env++
				case strings.HasPrefix(body[i:], `\end{`):
					env--
				case i+1 < len(body) && body[i+1] == '\\':
					i++
					if depth != 0 || env != 0 {
						continue
					}
					// An optional vertical spacing argument belongs to the row separator.
					end := i + 1
					if end < len(body) && body[end] == '[' {
						j := strings.IndexByte(body[end:], ']')
						if j < 0 {
							return whole
						}
						end += j + 1
					}
					if rows == maxRows && strings.TrimSpace(body[end:]) != "" {
						blocks = append(blocks, open+body[start:i-1]+close)
						start = end
						rows = 0
					}
					rows++
					i = end - 1
				default:
					if i+1 < len(body) {
						i++
					}
				}
			}
			if depth < 0 || env < 0 {
				return whole
			}
		}
		if depth != 0 || env != 0 || len(blocks) == 0 {
			return whole
		}
		return append(blocks, open+body[start:]+close)
	}
	return whole
}

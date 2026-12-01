// 导入预览只读取解析结果；确认入库由 library.go 负责。
package desktop

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/domain"
	"github.com/ispacewang/quesora-native/internal/importer"
)

type importPreview struct {
	filename        string
	result          importer.Result
	total           int
	counts          []map[string]int
	warningPage     int
	byKind          bool
	expanded        int // sample position + 1, zero when collapsed
	representatives [][]int
}

func newImportPreview(filename string, result importer.Result) *importPreview {
	p := &importPreview{filename: filepath.Base(filename), result: result, counts: make([]map[string]int, len(result.Banks))}
	for i, bank := range result.Banks {
		p.total += len(bank.Questions)
		counts := make(map[string]int)
		var first []int
		for pos, q := range bank.Questions {
			if counts[q.Kind] == 0 {
				first = append(first, pos)
			}
			counts[q.Kind]++
		}
		p.representatives = append(p.representatives, first)
		p.counts[i] = counts
	}
	return p
}

func (a *app) importPreviewView(c *ui.Context, p *importPreview) {
	t := c.Theme()
	bank := p.result.Banks[a.importPreviewBank]
	ui.Text(c, p.filename).Label("导入源文件").FillWidth().SingleLine().FontSize(12).TextColor(t.TextMuted)
	ui.Text(c, fmt.Sprintf("识别到 %d 个题库，共 %d 道题。", len(p.result.Banks), p.total)).FontSize(14).FontWeight(600)
	if len(p.result.Banks) > 1 {
		control(c, "preview-bank", bank.Name+" ▾", bookIcon, outlineButton, nil).Label("预览其他工作表").MaxWidth(360).Height(28).Disabled(a.importBusy).Menu(func(menu *ui.Menu) {
			for i, item := range p.result.Banks {
				if menu.Item(fmt.Sprintf("%s（%d 题）", item.Name, len(item.Questions))).Checked(i == a.importPreviewBank).Chosen() {
					a.importPreviewBank = i
					p.expanded = 0
				}
			}
		})
	} else {
		ui.Text(c, bank.Name).Label("预览题库名称").FillWidth().SingleLine().FontSize(12).TextColor(t.TextMuted)
	}
	_, height := c.Size()
	ui.Scroll(c.Key("preview-details-" + bank.Name)).Label("导入预览明细").FillWidth().MaxHeight(max(96, min(456, height-260))).Children(func() {
		ui.Column(c).FillWidth().Gap(12).Padding(0, 8, 2, 0).Children(func() {
			var counts []string
			for _, kind := range domain.QuestionKinds() {
				if n := p.counts[a.importPreviewBank][kind]; n > 0 {
					counts = append(counts, fmt.Sprintf("%s %d", kind, n))
				}
			}
			ui.Text(c, strings.Join(counts, "  ·  ")).FillWidth().FontSize(11).TextColor(t.TextMuted)
			if warnings := p.result.Warnings; len(warnings) > 0 {
				const warningsPerPage = 8
				pages := (len(warnings) + warningsPerPage - 1) / warningsPerPage
				start := p.warningPage * warningsPerPage
				ui.Column(c).FillWidth().Gap(6).Padding(8, 10).Background(t.Surface).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, fmt.Sprintf("解析提示（%d 条）", len(warnings))).FontSize(12).FontWeight(600)
						if pages > 1 {
							ui.Spacer(c)
							control(c, "previous-warning-page", "", leftIcon, ghostButton, func() { p.warningPage-- }).Label("上一页解析提示").Size(24, 24).Padding(0).Disabled(p.warningPage == 0)
							ui.Text(c, fmt.Sprintf("%d / %d", p.warningPage+1, pages)).FontSize(11).TextColor(t.TextMuted)
							control(c, "next-warning-page", "", rightIcon, ghostButton, func() { p.warningPage++ }).Label("下一页解析提示").Size(24, 24).Padding(0).Disabled(p.warningPage+1 == pages)
						}
					})
					for _, warning := range warnings[start:min(start+warningsPerPage, len(warnings))] {
						ui.Text(c, warning).FillWidth().FontSize(11).TextColor(t.TextMuted)
					}
				})
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "样题").FontSize(12).FontWeight(600)
				ui.Spacer(c)
				label := "每种题型看一道"
				if p.byKind {
					label = "查看前 3 题"
				}
				control(c, "sample-mode", label, nil, outlineButton, func() { p.byKind = !p.byKind; p.expanded = 0 })
			})
			positions := []int{0, 1, 2}[:min(3, len(bank.Questions))]
			if p.byKind {
				positions = p.representatives[a.importPreviewBank]
			}
			for _, pos := range positions {
				q := bank.Questions[pos]
				full := p.expanded == pos+1
				ui.Column(c).FillWidth().Gap(4).Padding(10, 12).Border(1, t.Border.Alpha(.5)).Radius(cornerRadius(c, 64)).Children(func() {
					ui.Text(c, fmt.Sprintf("%s · 原表第 %v 行", q.Kind, q.Meta["来源行"])).FontSize(10).TextColor(t.TextMuted)
					if full {
						mathText(c, q.Prompt, 14, t.Text).FillWidth()
						questionDiagram(c, q, false)
					} else {
						ui.Text(c, q.Prompt).FillWidth().SingleLine().FontSize(13).FontWeight(500)
					}
					if len(q.Options) > 0 {
						options := make([]string, len(q.Options))
						for i, option := range q.Options {
							options[i] = fmt.Sprintf("%c. %s", rune('A'+i), option)
						}
						if full {
							for _, option := range options {
								mathText(c, option, 13, t.Text).FillWidth()
							}
						} else {
							ui.Text(c, strings.Join(options, "   ")).FillWidth().SingleLine().FontSize(11).TextColor(t.TextMuted)
						}
					}
					answer := q.TextAnswer
					if !domain.IsTextQuestion(q) {
						answer = domain.Letters(q.Answer)
					}
					if full {
						mathTextPrefix(c, "答案：", answer, 13, t.Success, 300).FillWidth()
						if q.Explanation != "" {
							mathTextPrefix(c, "解析：", q.Explanation, 13, t.TextMuted, 300).FillWidth()
						}
					} else {
						ui.Text(c, "答案："+answer).FillWidth().SingleLine().FontSize(11).TextColor(t.Success)
					}
					label := "展开完整题目"
					if full {
						label = "收起题目"
					}
					control(c, fmt.Sprint("sample-", pos), label, nil, ghostButton, func() {
						if full {
							p.expanded = 0
						} else {
							p.expanded = pos + 1
						}
					}).AlignSelf(ui.Start)
				})
			}
		})
	})
}

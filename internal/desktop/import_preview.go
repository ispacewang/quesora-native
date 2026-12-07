// 导入预览只读取解析结果；确认入库由 library.go 负责。
package desktop

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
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

func (a *app) importPreviewView(p *importPreview) {
	bank := p.result.Banks[a.importPreviewBank]
	ui.Text(p.filename).Label("导入源文件").Style(s.Width(s.Fill), s.SingleLine(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	ui.Textf("识别到 %d 个题库，共 %d 道题。", len(p.result.Banks), p.total).Style(s.FontSize(14), s.FontWeight(600))
	if len(p.result.Banks) > 1 {
		control("preview-bank", bank.Name+" ▾", bookIcon, outlineButton, nil).Label("预览其他工作表").Style(s.MaxWidth(360), s.Height(28)).Disabled(a.importBusy).Menu(func(menu *ui.Menu) {
			for i, item := range p.result.Banks {
				menu.Item(fmt.Sprintf("%s（%d 题）", item.Name, len(item.Questions))).Checked(i == a.importPreviewBank).OnClick(afterViewChange(func() {
					a.importPreviewBank = i
					p.expanded = 0
				}))
			}
		})
	} else {
		ui.Text(bank.Name).Label("预览题库名称").Style(s.Width(s.Fill), s.SingleLine(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	}
	_, height := contextDimensions()
	ui.ScrollView().Key("preview-details-"+bank.Name).Label("导入预览明细").Style(s.Width(s.Fill), s.MaxHeight(max(96, min(456, height-260)))).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(0, 8, 2, 0)).Children(func() {
			var counts []string
			for _, kind := range domain.QuestionKinds() {
				if n := p.counts[a.importPreviewBank][kind]; n > 0 {
					counts = append(counts, fmt.Sprintf("%s %d", kind, n))
				}
			}
			ui.Text(strings.Join(counts, "  ·  ")).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			if warnings := p.result.Warnings; len(warnings) > 0 {
				const warningsPerPage = 8
				pages := (len(warnings) + warningsPerPage - 1) / warningsPerPage
				start := p.warningPage * warningsPerPage
				ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(8, 10), s.Background(s.Palette.Surface)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Textf("解析提示（%d 条）", len(warnings)).Style(s.FontSize(12), s.FontWeight(600))
						if pages > 1 {
							ui.Spacer()
							control("previous-warning-page", "", leftIcon, ghostButton, func() { p.warningPage-- }).Label("上一页解析提示").Style(s.Width(24), s.Height(24)).Style(s.Padding(0)).Disabled(p.warningPage == 0)
							ui.Textf("%d / %d", p.warningPage+1, pages).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							control("next-warning-page", "", rightIcon, ghostButton, func() { p.warningPage++ }).Label("下一页解析提示").Style(s.Width(24), s.Height(24)).Style(s.Padding(0)).Disabled(p.warningPage+1 == pages)
						}
					})
					for _, warning := range warnings[start:min(start+warningsPerPage, len(warnings))] {
						ui.Text(warning).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("样题").Style(s.FontSize(12), s.FontWeight(600))
				ui.Spacer()
				label := "每种题型看一道"
				if p.byKind {
					label = "查看前 3 题"
				}
				control("sample-mode", label, nil, outlineButton, func() { p.byKind = !p.byKind; p.expanded = 0 })
			})
			positions := []int{0, 1, 2}[:min(3, len(bank.Questions))]
			if p.byKind {
				positions = p.representatives[a.importPreviewBank]
			}
			for _, pos := range positions {
				q := bank.Questions[pos]
				full := p.expanded == pos+1
				ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(10, 12), s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(.5)), s.Radius(cornerRadius(64))).Children(func() {
					ui.Textf("%s · 原表第 %v 行", q.Kind, q.Meta["来源行"]).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					if full {
						mathText(q.Prompt, 14, s.Palette.Text).Style(s.Width(s.Fill))
						questionDiagram(q, false)
					} else {
						ui.Text(q.Prompt).Style(s.Width(s.Fill), s.SingleLine(true), s.FontSize(13), s.FontWeight(500))
					}
					if len(q.Options) > 0 {
						options := make([]string, len(q.Options))
						for i, option := range q.Options {
							options[i] = fmt.Sprintf("%c. %s", rune('A'+i), option)
						}
						if full {
							for _, option := range options {
								mathText(option, 13, s.Palette.Text).Style(s.Width(s.Fill))
							}
						} else {
							ui.Text(strings.Join(options, "   ")).Style(s.Width(s.Fill), s.SingleLine(true), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						}
					}
					answer := q.TextAnswer
					if !domain.IsTextQuestion(q) {
						answer = domain.Letters(q.Answer)
					}
					if full {
						mathTextPrefix("答案：", answer, 13, s.Palette.Success, 300).Style(s.Width(s.Fill))
						if q.Explanation != "" {
							mathTextPrefix("解析：", q.Explanation, 13, s.Palette.TextMuted, 300).Style(s.Width(s.Fill))
						}
					} else {
						ui.Text("答案："+answer).Style(s.Width(s.Fill), s.SingleLine(true), s.FontSize(11), s.TextColor(s.Palette.Success))
					}
					label := "展开完整题目"
					if full {
						label = "收起题目"
					}
					control(fmt.Sprint("sample-", pos), label, nil, ghostButton, func() {
						if full {
							p.expanded = 0
						} else {
							p.expanded = pos + 1
						}
					}).Style(s.AlignSelf(s.Start))
				})
			}
		})
	})
}

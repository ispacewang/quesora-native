package desktop

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/importer"
	"maps"
	"strings"
)

type mappingState struct {
	mapBook           *importer.Workbook
	mapFile           string
	mapOpen           bool
	mapSheet, mapPage int
	mapDraft          importer.ColumnMapping
	appliedMappings   map[int]importer.ColumnMapping
}

func (a *app) openMapping() { a.mapOpen = true; a.selectMapSheet(a.mapSheet); a.importMessage = "" }
func (a *app) selectMapSheet(i int) {
	a.mapSheet = i
	a.mapPage = 0
	m, ok := a.appliedMappings[i]
	if !ok {
		m = a.mapBook.Mapping(i, -1)
	}
	m.Fields = append([]string(nil), m.Fields...)
	a.mapDraft = m
}
func (a *app) applyMapping() {
	book := a.mapBook
	if book == nil || a.importBusy {
		return
	}
	overrides := maps.Clone(a.appliedMappings)
	if overrides == nil {
		overrides = map[int]importer.ColumnMapping{}
	}
	overrides[a.mapSheet] = a.mapDraft
	filename := a.mapFile
	a.importBusy = true
	a.importMessage = "正在重新解析…"
	a.importError = false
	if !a.enqueue(func() {
		result, err := book.Parse(overrides)
		var preview *importPreview
		if err == nil {
			preview = newImportPreview(filename, result)
		}
		a.publish(func() {
			a.importBusy = false
			if !a.importOpen || a.mapBook != book {
				return
			}
			if err != nil {
				a.importError = true
				a.importMessage = err.Error()
				if len(result.Warnings) > 0 {
					a.importMessage += " · " + result.Warnings[0]
				}
				return
			}
			a.importMessage = ""
			a.importWarnings = result.Warnings
			a.importPreview = preview
			a.importPreviewBank = 0
			a.appliedMappings = overrides
			a.mapOpen = false
		})
	}) {
		a.importBusy = false
		a.importMessage = "后台任务繁忙，请重试"
	}
}
func (a *app) mappingEditor(c *ui.Context) {
	book := a.mapBook
	sheet := book.Sheets[a.mapSheet]
	m := &a.mapDraft
	ui.Text(c, "手动指定列").FontSize(18).FontWeight(600)
	ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
		control(c, "sheet", sheet.Name+" ▾", nil, outlineButton, nil).Disabled(a.importBusy).Menu(func(menu *ui.Menu) {
			for i, s := range book.Sheets {
				if menu.Item(s.Name).Checked(a.mapSheet == i).Chosen() {
					a.selectMapSheet(i)
				}
			}
		})
		ui.Text(c, fmt.Sprintf("表头第 %d 行", m.Row+1)).FontSize(12)
		for _, d := range []int{-1, 1} {
			label := "下一行"
			if d < 0 {
				label = "上一行"
			}
			control(c, label, label, nil, ghostButton, func() { a.mapDraft = book.Mapping(a.mapSheet, m.Row+d); a.mapPage = 0 }).Disabled(a.importBusy || m.Row+d < 0 || m.Row+d >= len(sheet.Rows))
		}
	})
	ui.Text(c, "为题干和答案各选一列，其余列按需要指定。").FontSize(12)
	_, h := c.Size()
	ui.Scroll(c.Key("map-columns-list")).FillWidth().MaxHeight(max(80, h-335)).Children(func() {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			for col := a.mapPage * 8; col < min((a.mapPage+1)*8, len(m.Fields)); col++ {
				ui.Row(c.Key(fmt.Sprint(col))).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					var samples []string
					for _, row := range sheet.Rows[m.Row:min(len(sheet.Rows), m.Row+3)] {
						if col < len(row) {
							samples = append(samples, row[col])
						}
					}
					ui.Text(c, fmt.Sprintf("%d · %s", col+1, strings.Join(samples, " ｜ "))).SingleLine().Grow(1).MinWidth(0).FontSize(12)
					role := m.Fields[col]
					if role == "" {
						role = "忽略"
					}
					control(c, "role", role+" ▾", nil, outlineButton, nil).Label(fmt.Sprintf("第%d列用途", col+1)).Disabled(a.importBusy).Menu(func(menu *ui.Menu) {
						if menu.Item("忽略").Chosen() {
							m.Fields[col] = ""
						}
						for _, r := range importer.MappingRoles() {
							if menu.Item(r).Checked(m.Fields[col] == r).Chosen() {
								for j, v := range m.Fields {
									if v == r {
										m.Fields[j] = ""
									}
								}
								m.Fields[col] = r
							}
						}
					})
				})
			}
		})
	})
	if len(m.Fields) > 8 {
		ui.Row(c).Gap(6).Children(func() {
			control(c, "prev-cols", "上一组列", nil, outlineButton, func() { a.mapPage-- }).Disabled(a.mapPage == 0)
			control(c, "next-cols", "下一组列", nil, outlineButton, func() { a.mapPage++ }).Disabled((a.mapPage+1)*8 >= len(m.Fields))
		})
	}
}

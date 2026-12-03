// 导入/删除对话框与公共模态容器；保留键盘焦点、禁用状态和可访问标签。

package desktop

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

func dialogClose(c *ui.Context, key string, open *bool) {
	control(c, key, "", closeIcon, ghostButton, func() { *open = false }).Label("关闭弹窗").Absolute().Right(16).Top(16).Size(16, 16).Padding(0)
}
func (a *app) libraryDialogs(c *ui.Context) {
	t := c.Theme()
	// Escape and backdrop dismissal are handled by DialogBase.
	if !a.importOpen {
		a.mappingState = mappingState{}
		a.importPreview = nil
	}
	width := float32(448)
	if a.importPreview != nil || a.mapOpen {
		width = 608
	}
	nativeModal(c.Key("import-dialog"), &a.importOpen, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			if a.mapOpen {
				a.mappingEditor(c)
			} else if p := a.importPreview; p != nil {
				ui.Text(c, "导入预览").FontSize(18).FontWeight(600)
				a.importPreviewView(c, p)
			} else {
				ui.Text(c, "上传题库").FontSize(18).FontWeight(600).LineHeight(1)
				ui.RichText(c).FillWidth().FontSize(14).LineHeight(1.43).TextColor(t.TextMuted).Children(func() {
					ui.Text(c, "支持 Excel/CSV，多 sheet 分别生成题库。自动识别表头、顶部说明、分列选项和五种题型；无法确定的数据会提示来源行。 ")
					ui.Text(c, "题库模板").TextColor(t.Accent).Underline().Label("题库模板").Focusable().Disabled(a.importBusy).OnClick(a.saveTemplate)
				})
				zone := ui.ButtonBase(c.Key("import-drop")).Label("选择题库文件").FillWidth().Padding(32, 16).Radius(cornerRadius(c, 100)).Border(2, t.Border).BorderStyle(ui.BorderDashed).Center().Disabled(a.importBusy).OnClick(a.pickQuestionFile)
				if zone.Hovered() || zone.FileDragOver() {
					zone.BorderColor(t.Accent.Alpha(.5)).Background(t.Accent.Alpha(.05))
				}
				zone.Children(func() {
					ui.Column(c).AlignItems(ui.Center).Gap(16).Children(func() {
						ui.Icon(c, uploadIcon).Size(32, 32).TextColor(t.Accent.Alpha(.6))
						ui.RichText(c, ui.Span{Text: "拖入文件，或 ", Color: t.TextMuted}, ui.Span{Text: "点击上传", Color: t.Accent, Weight: 500}).FontSize(14)
					})
				})
				if paths := zone.DroppedFiles(); len(paths) > 0 && !a.importBusy {
					a.startImport(append([]string(nil), paths...))
				}
			}
			if a.importMessage != "" {
				color := t.TextMuted
				if a.importError {
					color = t.Danger
				}
				ui.Text(c, a.importMessage).FillWidth().FontSize(12).TextColor(color).Selectable()
			}
			if !a.mapOpen && a.importPreview == nil && len(a.importWarnings) > 0 {
				ui.Scroll(c.Key("import-warnings")).FillWidth().MaxHeight(100).Children(func() {
					ui.Text(c, strings.Join(a.importWarnings, "\n")).FontSize(11).TextColor(t.TextMuted).FillWidth()
				})
			}
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				if a.mapOpen {
					control(c, "back-to-preview", "取消调整", nil, outlineButton, func() { a.mapOpen = false; a.importMessage = "" }).Disabled(a.importBusy)
					control(c, "apply-columns", "重新解析", nil, primaryButton, a.applyMapping).Disabled(a.importBusy)
					return
				}
				if a.mapBook != nil && len(a.mapBook.Sheets) > 0 {
					control(c, "map-columns", "手动指定列", nil, outlineButton, a.openMapping).Disabled(a.importBusy)
				}
				label := "关闭"
				if a.importPreview != nil && !a.importBusy {
					label = "取消"
					control(c, "replace-import", "换一个文件", nil, ghostButton, a.pickQuestionFile).Height(36)
				}
				control(c, "close-import", label, nil, outlineButton, a.closeImport).Label("关闭").Height(36).Padding(0, 16)
				if a.importPreview != nil {
					control(c, "confirm-import", "确认导入", nil, primaryButton, a.confirmImport).Height(36).Padding(0, 16).Disabled(a.importBusy)
				}
			})
		})
		control(c, "close-import-x", "", closeIcon, ghostButton, a.closeImport).Label("关闭弹窗").Absolute().Right(16).Top(16).Size(16, 16).Padding(0)
	}).Width(width).Radius(cornerRadius(c, 120)).Padding(24).Border(1, t.Border)
	nativeModal(c.Key("clear-wrong-dialog"), &a.wrongClearOpen, func() {
		scope := "所有题库的错题"
		if a.wrongClearBank != "" {
			scope = "「" + a.wrongClearBank + "」的错题"
		}
		ui.Text(c, "清空错题库？").FontSize(18).FontWeight(600)
		ui.Text(c, scope+"将从待重刷列表移除，原题库、答题统计和备注会保留。").
			FillWidth().FontSize(14).LineHeight(1.55).TextColor(t.TextMuted)
		ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
			control(c, "cancel-clear", "取消", nil, outlineButton, func() { a.wrongClearOpen = false }).
				Label("取消清空错题").Disabled(a.wrongClearBusy)
			control(c, "confirm-clear", "确认清空", nil, primaryButton, a.confirmWrongClear).
				Label("确认清空错题").Background(ui.Hex("#a44740")).TextColor(ui.Hex("#fff6f3")).Disabled(a.wrongClearBusy)
		})
	}).Width(460)
	nativeModal(c.Key("delete-dialog"), &a.deleteOpen, func() {
		ui.Column(c).FillWidth().Gap(16).Children(func() {
			ui.Text(c, "删除题库").FontSize(18).FontWeight(600)
			ui.Text(c, "删除“"+a.deleteName+"”及其答题记录？原始 Excel / CSV 文件会保留。").FillWidth().FontSize(14).TextColor(t.TextMuted)
			ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
				control(c, "cancel-delete", "取消", nil, outlineButton, func() { a.deleteOpen = false }).Disabled(a.importBusy)
				control(c, "confirm-delete", "确认删除", nil, primaryButton, a.deleteSelectedBank).Disabled(a.importBusy)
			})
		})
		dialogClose(c, "close-delete-x", &a.deleteOpen)
	}).Width(440).Radius(cornerRadius(c, 120)).Padding(24).Border(1, t.Border)
}

// nativeModal 统一模态遮罩和可用尺寸；回调只能使用本次构建中的元素，不可跨帧保存。
func nativeModal(c *ui.Context, open *bool, fn func()) ui.Element {
	w, h := c.Size()
	return ui.DialogBase(c, open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, .5))
		panel.Padding(24).Gap(16).Radius(cornerRadius(c, min(w, h)-40)).Clip().Background(c.Theme().Background).Border(1, c.Theme().Border).MaxWidth(w-40).MaxHeight(h-40).Shadow(0, 10, 24, 0, ui.RGBA(0, 0, 0, .15))
		fn()
	})
}

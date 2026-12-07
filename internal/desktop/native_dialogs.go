// 导入/删除对话框与公共模态容器；保留键盘焦点、禁用状态和可访问标签。

package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func dialogClose(key string, open *bool) {
	control(key, "", closeIcon, ghostButton, func() { *open = false }).Label("关闭弹窗").Style(s.Position(s.Absolute), s.Right(16), s.Top(16), s.Padding(0)).Style(s.Width(16), s.Height(16))
}
func (a *app) libraryDialogs() {
	// Escape and backdrop dismissal are handled by DialogBase.
	if !a.importOpen {
		a.mappingState = mappingState{}
		a.importPreview = nil
	}
	width := float32(448)
	if a.importPreview != nil || a.mapOpen {
		width = 608
	}
	nativeModal(&a.importOpen, false, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			if a.mapOpen {
				a.mappingEditor()
			} else if p := a.importPreview; p != nil {
				ui.Text("导入预览").Style(s.FontSize(18), s.FontWeight(600))
				a.importPreviewView(p)
			} else {
				ui.Text("上传题库").Style(s.FontSize(18), s.FontWeight(600), s.LineHeight(1))
				ui.RichText(func() {
					ui.Text("支持 Excel/CSV，多 sheet 分别生成题库。自动识别表头、顶部说明、分列选项和五种题型；无法确定的数据会提示来源行。 ")
					ui.Text("题库模板").Style(s.TextColor(s.Palette.Accent), s.Underline(true)).Label("题库模板").Focusable().Disabled(a.importBusy).OnClick(afterViewChange(a.saveTemplate))
				}).Style(s.Width(s.Fill), s.FontSize(14), s.LineHeight(1.43), s.TextColor(s.Palette.TextMuted))
				zone := ui.ButtonBase().Key("import-drop").Label("选择题库文件").Style(s.Width(s.Fill), s.Padding(32, 16), s.Radius(cornerRadius(100)), s.BorderWidth(2), s.BorderColor(s.Palette.Border), s.BorderStyle(s.Dashed), s.Align(s.Center), s.Justify(s.Center)).Disabled(a.importBusy).OnClick(afterViewChange(a.pickQuestionFile))
				dragging := ui.NewSignal(false)
				border, background := s.BorderColor(s.Palette.Accent.Alpha(.5)), s.Background(s.Palette.Accent.Alpha(.05))
				zone.Style(s.Hover(border, background), s.When(dragging.Get, border, background)).OnFileDragOver(dragging.Set)
				zone.Children(func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
						ui.Icon(uploadIcon).Style(s.Width(32), s.Height(32)).Style(s.TextColor(s.Palette.Accent.Alpha(.6)))
						ui.RichText(func() {
							ui.Text("拖入文件，或 ").Style(s.TextColor(s.Palette.TextMuted))
							ui.Text("点击上传").Style(s.TextColor(s.Palette.Accent), s.FontWeight(500))
						}).Style(s.FontSize(14))
					})
				})
				zone.OnFileDrop(func(paths []string) {
					if len(paths) > 0 && !a.importBusy {
						a.startImport(append([]string(nil), paths...))
						a.refreshView()
					}
				})
			}
			if a.importMessage != "" {
				color := s.Palette.TextMuted
				if a.importError {
					color = s.Palette.Danger
				}
				ui.Text(a.importMessage).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(color)).Selectable()
			}
			if !a.mapOpen && a.importPreview == nil && len(a.importWarnings) > 0 {
				ui.ScrollView().Key("import-warnings").Style(s.Width(s.Fill), s.MaxHeight(100)).Children(func() {
					ui.Text(strings.Join(a.importWarnings, "\n")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				if a.mapOpen {
					control("back-to-preview", "取消调整", nil, outlineButton, func() { a.mapOpen = false; a.importMessage = "" }).Disabled(a.importBusy)
					control("apply-columns", "重新解析", nil, primaryButton, a.applyMapping).Disabled(a.importBusy)
					return
				}
				if a.mapBook != nil && len(a.mapBook.Sheets) > 0 {
					control("map-columns", "手动指定列", nil, outlineButton, a.openMapping).Disabled(a.importBusy)
				}
				label := "关闭"
				if a.importPreview != nil && !a.importBusy {
					label = "取消"
					control("replace-import", "换一个文件", nil, ghostButton, a.pickQuestionFile).Style(s.Height(36))
				}
				control("close-import", label, nil, outlineButton, a.closeImport).Label("关闭").Style(s.Height(36), s.Padding(0, 16))
				if a.importPreview != nil {
					control("confirm-import", "确认导入", nil, primaryButton, a.confirmImport).Style(s.Height(36), s.Padding(0, 16)).Disabled(a.importBusy)
				}
			})
		})
		control("close-import-x", "", closeIcon, ghostButton, a.closeImport).Label("关闭弹窗").Style(s.Position(s.Absolute), s.Right(16), s.Top(16), s.Padding(0)).Style(s.Width(16), s.Height(16))
	}, s.Width(width), s.Radius(cornerRadius(120)), s.Padding(24), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	nativeModal(&a.wrongClearOpen, false, func() {
		scope := "所有题库的错题"
		if a.wrongClearBank != "" {
			scope = "「" + a.wrongClearBank + "」的错题"
		}
		ui.Text("清空错题库？").Style(s.FontSize(18), s.FontWeight(600))
		ui.Text(scope+"将从待重刷列表移除，原题库、答题统计和备注会保留。").
			Style(s.Width(s.Fill), s.FontSize(14), s.LineHeight(1.55), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			control("cancel-clear", "取消", nil, outlineButton, func() { a.wrongClearOpen = false }).
				Label("取消清空错题").Disabled(a.wrongClearBusy)
			control("confirm-clear", "确认清空", nil, primaryButton, a.confirmWrongClear).
				Label("确认清空错题").Style(s.Background(s.Hex("#a44740")), s.TextColor(s.Hex("#fff6f3"))).Disabled(a.wrongClearBusy)
		})
	}, s.Width(460))
	nativeModal(&a.deleteOpen, false, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Text("删除题库").Style(s.FontSize(18), s.FontWeight(600))
			ui.Text("删除“"+a.deleteName+"”及其答题记录？原始 Excel / CSV 文件会保留。").Style(s.Width(s.Fill), s.FontSize(14), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				control("cancel-delete", "取消", nil, outlineButton, func() { a.deleteOpen = false }).Disabled(a.importBusy)
				control("confirm-delete", "确认删除", nil, primaryButton, a.deleteSelectedBank).Disabled(a.importBusy)
			})
		})
		dialogClose("close-delete-x", &a.deleteOpen)
	}, s.Width(440), s.Radius(cornerRadius(120)), s.Padding(24), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

// nativeModal 统一模态遮罩和可用尺寸；回调只能使用本次构建中的元素，不可跨帧保存。
func nativeModal(open *bool, disabled bool, fn func(), attrs ...s.Attr) {
	if !*open {
		return
	}
	w, h := contextDimensions()
	ui.DialogBase(boundOpen(open), func(back, panel ui.Element) {
		back.Style(s.Background(s.RGBA(0, 0, 0, .5)))
		panel.Style(s.Padding(24)).Style(s.Gap(16)).Style(s.Radius(cornerRadius(min(w, h)-40))).Style(s.Overflow(s.Clip)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.MaxWidth(w - 40)).Style(s.MaxHeight(h - 40)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 24, Spread: 0, Color: s.RGBA(0, 0, 0, .15)}))
		panel.Style(attrs...).Disabled(disabled)
		fn()
	})
}

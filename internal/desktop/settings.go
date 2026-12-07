// 设置和数据操作视图；原生文件对话框与磁盘 I/O 在后台运行，状态仅通过 publish 回写。

package desktop

import (
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
)

func (a *app) openSettings() {
	a.settingsOpen = true
	if a.settingsScroll != nil {
		a.settingsScroll.ScrollTo(0, 0)
	}
	if !a.backupBusy {
		a.backupMessage = ""
		a.backupError = false
	}
}

// backupData 在文件选择后排队保存当前设置和数据快照，使已入队答案先于备份提交。
func (a *app) backupData() {
	if a.backupBusy || a.store == nil || a.pickBackup == nil || a.restoreBusy {
		return
	}
	a.backupBusy, a.backupError = true, false
	a.backupMessage = "请选择备份保存位置…"
	pick := a.pickBackup
	go func() {
		filename, err := pick()
		a.publish(func() {
			if err != nil {
				a.backupBusy = false
				a.backupError = true
				a.backupMessage = "无法选择位置：" + err.Error()
				return
			}
			if filename == "" {
				a.backupBusy = false
				a.backupMessage = ""
				return
			}
			if filepath.Ext(filename) == "" {
				filename += ".db"
			}
			a.backupMessage = "正在备份全部题库与记录…"
			a.persistPreferences()
			store := a.store
			if !a.enqueue(func() {
				err := store.BackupTo(filename)
				a.publish(func() {
					a.backupBusy = false
					a.backupError = err != nil
					if err != nil {
						a.backupMessage = "备份失败：" + err.Error()
					} else {
						a.backupMessage = "备份已保存：" + filename
					}
				})
			}) {
				a.backupBusy = false
				a.backupError = true
				a.backupMessage = "后台任务繁忙，请稍后重试。"
			}
		})
	}()
}

func (a *app) openDataFolder() {
	if a.store == nil || a.showDataFolder == nil {
		return
	}
	show := a.showDataFolder
	go func() {
		if err := show(); err != nil {
			a.publish(func() { a.backupError = true; a.backupMessage = "无法打开数据目录：" + err.Error() })
		}
	}()
}

func settingRow(label, description string, active bool, toggle func()) {
	ui.Row().Key(label).Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(label).Style(s.FontSize(13), s.FontWeight(500))
			ui.Text(description).Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
		})
		text, style := "已关闭", outlineButton
		if active {
			text, style = "已开启", primaryButton
		}
		control("toggle", text, nil, style, toggle).Label("设置："+label).Style(s.Width(72), s.NoShrink(true))
	})
}

// aiFeatureSettings puts the global switch ahead of the scrollable learning options.
func (a *app) aiFeatureSettings() {
	if a.macOS {
		ui.Text("AI 功能将在接入 macOS 钥匙串后开放。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.Column().Key("ai-feature").Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.Text("AI 功能（Beta）").Style(s.FontSize(13), s.FontWeight(500))
			ui.Spacer()
			control("ai-config", "配置服务商", nil, ghostButton, func() {
				if a.exam == nil {
					a.settingsOpen = false
					a.openAI("settings")
				}
			}).Label("配置AI服务商").Disabled(a.exam != nil || a.ai.Saving || a.aiConfigWriting())
			label := "开启 AI"
			if a.ai.Config.Enabled {
				label = "关闭 AI"
			}
			control("ai-toggle", label, nil, outlineButton, a.toggleAIFeatures).
				Disabled(a.ai.Saving || a.aiConfigWriting())
		})
		if a.ai.Task == "toggle" && (a.ai.Busy || a.ai.Error) {
			color := s.Palette.TextMuted
			if a.ai.Error {
				color = s.Palette.Danger
			}
			ui.Text(a.ai.Message).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(color))
		}
	})
}

// settingsDialog 固定底部关闭操作，正文独立滚动，使最小窗口仍可到达全部数据操作。
func (a *app) settingsDialog() {
	_, height := contextDimensions()
	nativeModal(&a.settingsOpen, a.restoreBusy || a.updates.installing, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(4)).Children(func() {
			ui.Text("设置与数据").Focusable().AutoFocus().Style(s.FontSize(18), s.FontWeight(600))
			ui.Text("Quesora Native · v"+buildinfo.Version).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
		ui.ScrollView().Key("settings-scroll").TrackScroll(a.settingsScroll).Style(s.Width(s.Fill), s.MaxHeight(max(120, height-210))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(20)).Style(s.Padding(0, 24, 20)).Children(func() {
				a.aiFeatureSettings()
				line()
				ui.Text("外观与学习").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				a.appearanceSettings()
				a.cornerSettings()
				settingRow("重新作答", "重新进入已答题时隐藏旧答案，提交后更新记录。", a.repeatPractice, a.toggleRepeatPractice)
				settingRow("随机题序", "本轮随机排列题目，一轮内不重复。", a.random, a.toggleRandom)
				settingRow("速刷", quickModeHint, a.quick, a.toggleQuick)
				settingRow("速刷答错时停留", "答错后读解析或写备注，按空格继续。", a.quickPauseWrong, func() { a.quickPauseWrong = !a.quickPauseWrong; a.persistPreferences() })
				settingRow("打乱选项", "随机调整选择题的选项顺序。", a.shuffle, a.toggleShuffle)
				line()
				a.updateSection()
				line()
				a.shareSettings()
				ui.Text("数据与备份").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
				ui.Text("题库、答题记录、已保存的考试和学习设置会一起备份。").Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.6))
				if a.store != nil {
					ui.Text(filepath.Dir(a.store.path())).Label("当前数据目录").Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted)).Selectable()
				} else {
					ui.Text("数据目录暂不可用，请检查启动时的错误提示。").Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.Danger))
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
					control("folder", "打开数据目录", bookIcon, outlineButton, a.openDataFolder).Label("打开数据目录").Disabled(a.store == nil || a.showDataFolder == nil)
					text := "备份全部数据"
					if a.backupBusy {
						text = "正在备份…"
					}
					control("backup", text, downloadIcon, primaryButton, a.backupData).Label("备份全部数据").Disabled(a.store == nil || a.backupBusy || a.importBusy || a.restoreBusy)
					control("restore", "从备份恢复…", historyIcon, outlineButton, a.chooseRestoreBackup).Label("从备份恢复").Disabled(a.store == nil || a.restoreBusy || a.restorePicking || a.backupBusy || a.importBusy || a.exam != nil || a.ai.Busy || a.ai.Saving)
				})
				if a.backupMessage != "" {
					color := s.Palette.TextMuted
					if a.backupError {
						color = s.Palette.Danger
					}
					ui.Text(a.backupMessage).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(color)).Selectable()
				}
				control("reset", "重置练习记录…", nil, ghostButton, func() { a.settingsOpen = false; a.resetPracticeOpen = true }).Style(s.TextColor(s.Palette.Danger)).Disabled(a.store == nil || a.backupBusy || a.importBusy || a.exam != nil || a.ai.Busy || a.ai.Saving)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(16, 24), s.BorderColor(s.Palette.Border), s.Justify(s.End), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			control("close", "完成", nil, outlineButton, func() { a.settingsOpen = false }).Label("关闭设置").Style(s.Height(32))
		})
	}, s.Width(520), s.Padding(0), s.Gap(0))
}

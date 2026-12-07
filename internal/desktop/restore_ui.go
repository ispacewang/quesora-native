// 恢复流程的原生确认和后台编排。选择文件不写数据，确认后才执行仓库恢复。
package desktop

import (
	"fmt"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// chooseRestoreBackup 仅选择候选文件；实际校验和覆盖要等用户确认。
func (a *app) chooseRestoreBackup() {
	if a.store == nil || a.pickRestore == nil || a.restoreBusy || a.restorePicking || a.backupBusy || a.importBusy || a.exam != nil {
		return
	}
	a.restorePicking = true
	a.backupError = false
	a.backupMessage = "请选择要恢复的原生备份…"
	pick := a.pickRestore
	go func() {
		filename, err := pick()
		a.publish(func() {
			a.restorePicking = false
			a.backupMessage = ""
			if err != nil {
				a.backupError = true
				a.backupMessage = "无法选择备份：" + err.Error()
				return
			}
			if filename != "" {
				a.restorePath = filename
				a.restoreOpen = true
			}
		})
	}()
}

// confirmRestore 捕获仓库和路径，后台只读写数据库；界面在事务期间禁止其他数据操作。
func (a *app) confirmRestore() {
	if !a.restoreOpen || a.restorePath == "" || a.restoreBusy || a.store == nil || a.backupBusy || a.importBusy || a.exam != nil {
		return
	}
	a.persistPreferences()
	a.restoreBusy = true
	a.backupError = false
	a.backupMessage = "正在校验备份并恢复数据…"
	store, filename := a.store, a.restorePath
	if !a.enqueue(func() {
		safety, err := store.restoreFrom(filename)
		var next *restorableState
		if err == nil {
			next, err = store.readRestorableState()
		}
		a.publish(func() {
			a.restoreBusy = false
			if err != nil {
				a.backupError = true
				a.backupMessage = "恢复失败：" + err.Error()
				if safety != "" {
					a.backupMessage += "\n恢复前备份：" + safety
				}
				return
			}
			a.acceptRestoredState(next)
			a.restoreOpen = false
			a.settingsOpen = true
			a.backupMessage = fmt.Sprintf("数据已恢复。恢复前备份：%s", safety)
		})
	}) {
		a.restoreBusy = false
		a.backupError = true
		a.backupMessage = "后台任务繁忙，请稍后重试。"
	}
}

// acceptRestoredState 只替换领域/学习状态；窗口、稳定句柄、真实仓库和调度器继续由原 app 持有。
func (a *app) acceptRestoredState(next *restorableState) {
	a.share.directory = ""
	if filepath.IsAbs(next.ShareDirectory) {
		a.share.directory = next.ShareDirectory
	}
	a.clearStudyScope()
	a.practiceRevision++
	a.mistakeNoteID, a.mistakeNote, a.mistakeNoteError = "", "", ""
	a.questions, a.answers, a.starred = next.Questions, next.Answers, next.Starred
	a.repeatPractice = next.RepeatPractice
	a.shuffle = true
	a.appearance, a.rounded = "system", defaultRounded
	a.dark, a.random, a.quick, a.quickPauseWrong = false, false, false, false
	a.filter, a.filters = "全部", nil
	a.importantOnly, a.onlyWrong = false, false
	a.order = nil
	a.leftOpen, a.rightOpen = false, false
	a.bank = ""
	a.syncStars()
	// A backup without learning preferences uses the established restore defaults.
	// Suppress persistence while applying navigation; the restored preferences stay untouched on disk.
	busy := a.restoreBusy
	a.restoreBusy = true
	if next.Preferences != nil {
		a.applyPreferences(*next.Preferences)
	} else {
		if names := a.bankNames(); len(names) > 0 {
			a.bank = names[0]
		}
		a.navigate(0)
	}
	a.restoreBusy = busy

	a.attemptAnsweredID, a.reviewedQuestionID = "", ""
	a.importantMotion = importantMotion{}
	a.paper = nil
	a.history = nil
	a.savedWrong = false
	a.exportOpen = false
	a.notice = ""
	a.closeImport()
	a.deleteOpen = false
	a.examSetupOpen = false
	a.historyOpen = false
	a.lastPreferences = ""
	a.applyTheme()
}

func (a *app) restoreDialog() {
	if a.restoreBusy {
		a.restoreOpen = true
	}
	_, height := contextDimensions()
	nativeModal(&a.restoreOpen, false, func() {
		ui.Text("从备份恢复全部数据").Style(s.FontSize(18), s.FontWeight(600))
		ui.ScrollView().Key("restore-confirm-body").Style(s.Width(s.Fill), s.MaxHeight(max(100, height-200))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text("将替换当前全部题库、答题记录、已保存考试/错题本和学习设置。恢复前会自动保存当前数据的安全备份。").Style(s.Width(s.Fill), s.FontSize(13), s.LineHeight(1.5))
				ui.Text(a.restorePath).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted)).Selectable()
				if a.restoreBusy || a.backupError {
					color := s.Palette.TextMuted
					if a.backupError {
						color = s.Palette.Danger
					}
					ui.Text(a.backupMessage).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(color))
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			control("cancel-restore", "取消", nil, outlineButton, func() { a.restoreOpen = false }).Disabled(a.restoreBusy)
			label := "确认恢复"
			if a.restoreBusy {
				label = "正在恢复…"
			}
			control("confirm-restore", label, nil, primaryButton, a.confirmRestore).Label("确认恢复").Disabled(a.restoreBusy)
		})
	}, s.Width(480))
}

// 更新公告使用本地版本记录决定是否在启动时显示，手动入口不写入任何状态。
package desktop

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
	"github.com/ispacewang/quesora-native/internal/updater"
)

// prepareReleaseNotes 只在正常启动时运行，旧版无版本记录时以现有数据库识别升级。
func (a *app) prepareReleaseNotes(version string, existingDatabase bool) error {
	version = strings.TrimPrefix(version, "v")
	if _, err := updater.CompareVersions(version, version); err != nil {
		return err
	}
	previous, first, err := a.store.RegisterAppVersion(version)
	if err != nil || !first {
		return err
	}
	if len(previous) == 0 {
		a.updates.notesOpen = existingDatabase
		return nil
	}
	for _, old := range previous {
		if comparison, err := updater.CompareVersions(version, old); err == nil && comparison <= 0 {
			return nil
		}
	}
	a.updates.notesOpen = true
	return nil
}

func (a *app) releaseNotesDialog(c *ui.Context) {
	t := c.Theme()
	_, height := c.Size()
	running := strings.TrimPrefix(buildinfo.Version, "v")
	nativeModal(c.Key("release-notes-dialog"), &a.updates.notesOpen, func() {
		ui.Row(c).FillWidth().Padding(20, 24).Gap(12).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(.6)).Children(func() {
			ui.Image(c, appIcon).Size(30, 30).Shrink(0)
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "更新公告").FontSize(20).FontWeight(600)
				ui.Text(c, "当前版本 v"+running).FontSize(12).TextColor(t.TextMuted)
			})
		})
		ui.Scroll(c.Key("release-notes-scroll")).Label("版本更新记录").FillWidth().MaxHeight(max(140, min(450, height-201))).Children(func() {
			ui.Column(c).FillWidth().Padding(20, 24).Gap(20).Children(func() {
				var hasCurrent bool
				for _, note := range buildinfo.ReleaseHistory() {
					if note.Version == running {
						releaseNoteSection(c, note, true)
						hasCurrent = true
						break
					}
				}
				if !hasCurrent {
					ui.Text(c, "当前版本的详细说明可在发布页面查看。").FillWidth().FontSize(13).TextColor(t.TextMuted)
				}
				for _, note := range buildinfo.ReleaseHistory() {
					if comparison, err := updater.CompareVersions(note.Version, running); err == nil && comparison < 0 {
						releaseNoteSection(c, note, false)
					}
				}
			})
		})
		ui.Row(c).FillWidth().Padding(14, 24).BorderWidth(1, 0, 0, 0).BorderColor(t.Border.Alpha(.6)).AlignItems(ui.Center).Children(func() {
			services := c.Services()
			control(c, "release-page", "查看发布页面", nil, ghostButton, func() {
				services.OpenURL("https://github.com/" + updater.Repository + "/releases")
			}).Height(34)
			ui.Spacer(c)
			control(c, "close", "完成", nil, primaryButton, func() { a.updates.notesOpen = false }).
				Label("关闭更新公告").Height(34).Padding(0, 16)
		})
		dialogClose(c, "close-release-notes-x", &a.updates.notesOpen)
	}).Width(600).Padding(0).Gap(0)
}

func releaseNoteSection(c *ui.Context, note buildinfo.ReleaseNote, current bool) {
	t := c.Theme()
	section := ui.Column(c.Key("release-" + note.Version)).FillWidth().Gap(8)
	if current {
		section.Padding(14, 16).Background(t.Accent.Alpha(.065)).
			Border(1, t.Accent.Alpha(.22)).Radius(cornerRadius(c, 120))
	}
	section.Children(func() {
		ui.Text(c, "v"+note.Version).FontSize(12).FontWeight(600).TextColor(t.Accent)
		ui.Text(c, note.Title).FillWidth().FontSize(15).FontWeight(600)
		for _, change := range note.Changes {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Size(4, 4).Shrink(0).Radius(2).Margin(8, 0, 0, 0).Background(t.Accent)
				ui.Text(c, change).Grow(1).MinWidth(0).FontSize(13).LineHeight(1.55)
			})
		}
	})
}

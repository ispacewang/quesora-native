// 更新公告使用本地版本记录决定是否在启动时显示，手动入口不写入任何状态。
package desktop

import (
	"strings"

	s "github.com/egoist/mygo/style"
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

func (a *app) releaseNotesDialog() {
	c := ui.Current()
	_, height := contextDimensions()
	running := strings.TrimPrefix(buildinfo.Version, "v")
	nativeModal(&a.updates.notesOpen, false, func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(12), s.Align(s.Center), s.BorderColor(s.Palette.
			Border.Alpha(.6)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Image(appIcon).Style(s.Width(30), s.Height(30)).Style(s.NoShrink(true))
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("更新公告").Style(s.FontSize(20), s.FontWeight(600))
				ui.Text("当前版本 v"+running).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.ScrollView().Key("release-notes-scroll").Label("版本更新记录").Style(s.Width(s.Fill), s.MaxHeight(max(140, min(450, height-201)))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(20, 24), s.Gap(20)).Children(func() {
				var hasCurrent bool
				for _, note := range buildinfo.ReleaseHistory() {
					if note.Version == running {
						releaseNoteSection(note, true)
						hasCurrent = true
						break
					}
				}
				if !hasCurrent {
					ui.Text("当前版本的详细说明可在发布页面查看。").Style(s.Width(s.Fill), s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				}
				for _, note := range buildinfo.ReleaseHistory() {
					if comparison, err := updater.CompareVersions(note.Version, running); err == nil && comparison < 0 {
						releaseNoteSection(note, false)
					}
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(14, 24), s.BorderColor(s.Palette.Border.Alpha(.6)), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			services := c
			control("release-page", "查看发布页面", nil, ghostButton, func() {
				services.OpenURL("https://github.com/" + updater.Repository + "/releases")
			}).Style(s.Height(34))
			ui.Spacer()
			control("close", "完成", nil, primaryButton, func() { a.updates.notesOpen = false }).
				Label("关闭更新公告").Style(s.Height(34), s.Padding(0, 16))
		})
		dialogClose("close-release-notes-x", &a.updates.notesOpen)
	}, s.Width(600), s.Padding(0), s.Gap(0))
}

func releaseNoteSection(note buildinfo.ReleaseNote, current bool) {
	section := ui.Column().Key("release-"+note.Version).Style(s.Width(s.Fill), s.Gap(8))
	if current {
		section.Style(s.Padding(14, 16)).Style(s.Background(s.Palette.Accent.Alpha(.065))).
			Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(.22))).Style(s.Radius(cornerRadius(120)))
	}
	section.Children(func() {
		ui.Text("v"+note.Version).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.Accent))
		ui.Text(note.Title).Style(s.Width(s.Fill), s.FontSize(15), s.FontWeight(600))
		for _, change := range note.Changes {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Width(4), s.Height(4)).Style(s.NoShrink(true), s.Radius(2), s.Margin(8, 0, 0, 0), s.Background(s.Palette.Accent))
				ui.Text(change).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.LineHeight(1.55))
			})
		}
	})
}

// 更新 UI 只保存持久模型值；所有网络/文件/进程操作由显式动作启动，后台结果通过 publish 回到窗口。
package desktop

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
	"github.com/ispacewang/quesora-native/internal/updater"
	// updateState 保存窗口线程上的更新状态及可注入系统边界；后台通过 generation 检查后发布不可变结果。
)

type updateState struct {
	retryAfter, lastChecked                          time.Time
	busy, installing, failed, confirmOpen, installed bool
	notesOpen                                        bool
	message                                          string
	received, total                                  int64
	generation                                       uint64
	candidate                                        *updater.Candidate
	downloaded                                       *updater.Download
	cancel                                           context.CancelFunc
	fetch                                            func(context.Context) (*updater.Candidate, error)
	download                                         func(context.Context, updater.Candidate, func(int64, int64)) (updater.Download, error)
	launch                                           func(string) error
	close                                            func()
}

// beginUpdate 为每次操作分配代次；取消后的晚到进度不能覆盖下一次操作状态。
func (a *app) beginUpdate(message string) (context.Context, uint64) {
	ctx, cancel := context.WithCancel(context.Background())
	a.updates.generation++
	a.updates.busy = true
	a.updates.failed = false
	a.updates.message = message
	a.updates.received = 0
	a.updates.total = 0
	a.updates.cancel = cancel
	return ctx, a.updates.generation
}
func (a *app) finishUpdate(generation uint64, err error) bool {
	if a.updates.generation != generation {
		return false
	}
	a.updates.busy = false
	if a.updates.cancel != nil {
		a.updates.cancel()
		a.updates.cancel = nil
	}
	if err != nil {
		var rate *updater.RateLimitError
		if errors.As(err, &rate) {
			a.updates.retryAfter = rate.Until
		}
		a.updates.failed = !errors.Is(err, context.Canceled)
		if a.updates.failed {
			a.updates.message = "更新操作失败：" + err.Error()
		} else {
			a.updates.message = "已取消更新操作。"
		}
		return false
	}
	return true
}
func (a *app) checkForUpdate() {
	if a.updates.busy || a.updates.installing || a.updates.fetch == nil || a.restoreBusy {
		return
	}
	if time.Now().Before(a.updates.retryAfter) {
		a.updates.failed = true
		a.updates.message = (&updater.RateLimitError{Until: a.updates.retryAfter}).Error()
		return
	}
	// Repeated manual checks reuse a recent success and retain an already verified installer.
	if !a.updates.lastChecked.IsZero() && time.Since(a.updates.lastChecked) < time.Minute {
		a.updates.failed = false
		a.updates.message = "刚刚已检查更新，可在 " + a.updates.lastChecked.Add(time.Minute).Local().Format("15:04:05") + " 后再次刷新；也可打开发布页面。"
		return
	}
	a.updates.candidate = nil
	a.updates.downloaded = nil
	ctx, generation := a.beginUpdate("正在检查官方发布版本…")
	fetch := a.updates.fetch
	go func() {
		candidate, err := fetch(ctx)
		a.publish(func() {
			if !a.finishUpdate(generation, err) {
				return
			}
			a.updates.lastChecked = time.Now()
			a.updates.candidate = candidate
			if candidate == nil {
				a.updates.message = "没有比当前版本更高的可用 Windows 安装版。"
			} else {
				a.updates.message = "发现新版本 v" + candidate.Version + "，下载后会校验完整性。"
			}
		})
	}()
}
func (a *app) cancelUpdate() {
	if a.updates.cancel != nil {
		a.updates.cancel()
		a.updates.message = "正在取消…"
	}
}
func (a *app) downloadAvailableUpdate() {
	if a.updates.busy || a.updates.installing || a.updates.candidate == nil || a.updates.download == nil || a.restoreBusy {
		return
	}
	candidate, download := *a.updates.candidate, a.updates.download
	a.updates.downloaded = nil
	ctx, generation := a.beginUpdate("正在下载安装包…")
	go func() {
		result, err := download(ctx, candidate, func(received, total int64) {
			a.publish(func() {
				if a.updates.generation == generation && a.updates.busy {
					a.updates.received = received
					a.updates.total = total
				}
			})
		})
		a.publish(func() {
			if !a.finishUpdate(generation, err) {
				return
			}
			a.updates.downloaded = &result
			a.updates.message = "安装包已下载，SHA-256 校验通过。"
		})
	}()
}
func (a *app) canInstallUpdate() bool {
	return a.store != nil && a.updates.downloaded != nil && a.updates.launch != nil && !a.updates.busy && !a.updates.installing && !a.restoreBusy && !a.backupBusy && !a.importBusy && a.exam == nil
}
func (a *app) requestUpdateInstall() {
	if a.canInstallUpdate() {
		a.updates.confirmOpen = true
	}
}

// confirmUpdateInstall 先排队保存学习状态，再复核安装包并创建数据备份，全部成功后才启动安装器。
func (a *app) confirmUpdateInstall() {
	if !a.updates.confirmOpen || !a.canInstallUpdate() {
		return
	}
	a.persistPreferences()
	a.updates.installing = true
	a.updates.failed = false
	a.updates.message = "正在备份数据并复核安装包…"
	downloaded, launch, store := *a.updates.downloaded, a.updates.launch, a.store
	if !a.enqueue(func() {
		err := updater.VerifyDownloaded(downloaded)
		if err == nil {
			safety := filepath.Join(filepath.Dir(store.path()), "backups", "before-update-"+time.Now().UTC().Format("20060102T150405.000000000")+".db")
			err = store.BackupTo(safety)
		}
		if err == nil {
			err = launch(downloaded.Path)
		}
		a.publish(func() {
			a.updates.installing = false
			if err != nil {
				a.updates.failed = true
				a.updates.message = "无法启动更新：" + err.Error()
				return
			}
			a.updates.confirmOpen = false
			a.updates.message = "安装器已启动。"
			if a.updates.close != nil {
				a.updates.close()
			}
		})
	}) {
		a.updates.installing = false
		a.updates.failed = true
		a.updates.message = "后台任务繁忙，请稍后再安装。"
	}
}

func (a *app) updateSection() {
	ui.Text("软件更新").Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
	if a.macOS {
		ui.Text("当前 v"+buildinfo.Version+" · macOS").Style(s.Width(s.Fill), s.FontSize(12))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
			a.updateLinks()
		})
		return
	}
	channel := "正式版本"
	if strings.Contains(buildinfo.Version, "-") {
		channel = "预览和正式版本"
	}
	ui.Text("当前 v"+buildinfo.Version+" · 检查"+channel).Style(s.Width(s.Fill), s.FontSize(12))
	if !a.updates.installed {
		ui.Text("当前为便携运行。安装包会创建安装版；保留便携方式请在发布页下载 ZIP 并保留 data 目录。").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
		control("check-update", "检查更新", historyIcon, outlineButton, a.checkForUpdate).Label("检查更新").Disabled(a.updates.busy || a.updates.installing || a.updates.fetch == nil)
		a.updateLinks()
		if a.updates.busy {
			control("cancel-update", "取消", nil, outlineButton, a.cancelUpdate).Label("取消更新操作")
		}
		if a.updates.candidate != nil && !a.updates.busy {
			if a.updates.downloaded == nil {
				control("download-update", "下载安装包", downloadIcon, primaryButton, a.downloadAvailableUpdate).Label("下载安装包").Disabled(a.updates.download == nil || a.updates.installing)
			} else {
				control("install-update", "安装更新…", downloadIcon, primaryButton, a.requestUpdateInstall).Label("安装更新").Disabled(!a.canInstallUpdate())
			}
		}
	})
	if a.updates.message != "" {
		color := s.Palette.TextMuted
		if a.updates.failed {
			color = s.Palette.Danger
		}
		text := a.updates.message
		if a.updates.busy && a.updates.total > 0 {
			text += fmt.Sprintf(" %.1f / %.1f MiB", float64(a.updates.received)/1048576, float64(a.updates.total)/1048576)
		}
		ui.Text(text).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(color)).Selectable()
	}
	if a.exam != nil {
		ui.Text("请先结束或退出当前考试，再安装更新。").Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	}
}

func (a *app) updateLinks() {
	c := ui.Current()
	control("release-notes", "更新公告", nil, outlineButton, func() { a.updates.notesOpen = true }).Label("查看更新公告")
	services := c
	control("update-release-page", "发布页面", nil, ghostButton, func() {
		services.OpenURL("https://github.com/" + updater.Repository + "/releases")
	}).Label("更新发布页面")
}

// updateInstallDialog keeps confirmation actions visible while long notices scroll independently.
func (a *app) updateInstallDialog() {
	_, height := contextDimensions()
	nativeModal(&a.updates.confirmOpen, false, func() {
		ui.Text("安装软件更新").Style(s.FontSize(18), s.FontWeight(600))
		ui.ScrollView().Key("update-confirm-body").Style(s.Width(s.Fill), s.MaxHeight(max(100, height-220))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Text("将先备份当前题库和记录，再关闭程序并启动安装向导。安装版会沿用原安装位置，完成后可启动新版。").Style(s.Width(s.Fill), s.FontSize(13), s.LineHeight(1.5))
				if !a.updates.installed {
					ui.Text("这是便携副本。安装器不会替换此副本；安装版首次启动后，可从当前数据目录的 backups 文件夹恢复更新前备份。").Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
				}
				if a.updates.failed || a.updates.installing {
					ui.Text(a.updates.message).Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.5), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
			control("cancel-install", "取消", nil, outlineButton, func() { a.updates.confirmOpen = false }).Disabled(a.updates.installing)
			control("confirm-install", "确认安装", nil, primaryButton, a.confirmUpdateInstall).Label("确认安装更新").Disabled(!a.canInstallUpdate())
		})
	}, s.Width(480))
}

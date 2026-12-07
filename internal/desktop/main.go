// 应用入口：命令行、数据目录、窗口和后台任务的创建/关闭顺序。快照模式在打开真实数据库前返回。

package desktop

import (
	"flag"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/buildinfo"
	"github.com/ispacewang/quesora-native/internal/domain"
)

// Run owns application startup and native window lifetime.
func Run() {
	snapshot := flag.String("snapshot", "", "render a preview PNG")
	dark := flag.Bool("dark", false, "dark appearance")
	rounded := flag.Bool("rounded", defaultRounded, "rounded appearance in snapshots")
	showUpload := flag.Bool("show-upload", false, "open upload dialog")
	dataDir := flag.String("data-dir", "", "directory for native question data")
	scene := flag.String("scene", "single", "preview scenario")
	flag.Parse()
	darkSpecified := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "dark" {
			darkSpecified = true
		}
	})
	a := newApp()
	a.macOS = runtime.GOOS == "darwin"
	a.dark = *dark
	if darkSpecified {
		a.appearance = "light"
		if *dark {
			a.appearance = "dark"
		}
	}
	a.importOpen = *showUpload
	if *snapshot != "" {
		a.rounded = *rounded
		a.configureScene(*scene)
		f, err := os.Create(*snapshot)
		if err != nil {
			log.Fatal(err)
		}
		if *scene == "share-card" {
			preview, err := renderShare(captureShare(a.questions[0], nil))
			if err == nil {
				err = png.Encode(f, preview)
			}
			closeErr := f.Close()
			if err != nil {
				log.Fatal(err)
			}
			if closeErr != nil {
				log.Fatal(closeErr)
			}
			return
		}
		preview := ui.NewTester(a.view, 1450, 800)
		if *scene == "mistake-note" {
			// Show the note editor below the result, without touching real user data.
			preview.Scroll(ui.Point{X: 700, Y: 600}, 0, 800)
		}
		if err = png.Encode(f, preview.Image()); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		return
	}
	var locationErr error
	if *dataDir == "" {
		var location dataLocation
		location, locationErr = defaultDataLocation()
		if locationErr == nil {
			*dataDir = location.Dir
			locationErr = prepareInstalledData(location)
		}
	}
	a.shuffle = true
	a.leftOpen = false
	a.rightOpen = false
	a.questions = nil
	a.bank = ""
	var initErr = locationErr
	existingDatabase := false
	if initErr == nil {
		filename := filepath.Join(*dataDir, "questions.db")
		if info, err := os.Stat(filename); err == nil {
			existingDatabase = info.Mode().IsRegular() && info.Size() > 0
		}
		a.store, initErr = openQuestionStore(filename)
	}
	if initErr == nil {
		defer a.store.Close()
		a.questions, initErr = a.store.LoadQuestions()
		if initErr == nil {
			var answers map[string]domain.Response
			var stars map[string]bool
			answers, stars, initErr = a.store.LoadPractice()
			if initErr == nil {
				a.answers = answers
				a.starred = stars
				var preferenceErr error
				a.repeatPractice, preferenceErr = a.store.LoadRepeatPractice()
				if preferenceErr != nil {
					a.libraryStatus = "学习设置读取失败，已使用默认显示方式"
				}
			}
		}
		if initErr == nil {
			a.syncStars()

			if err := a.restorePreferences(); err != nil {
				a.libraryStatus = "学习设置读取失败，已使用默认显示方式"
				a.navigate(0)
			}
			if darkSpecified {
				a.dark = *dark
				a.appearance = "light"
				if *dark {
					a.appearance = "dark"
				}
			}
			if a.libraryStatus == "" {
				a.libraryStatus = "题库与答题记录自动保存"
			}
		}
	}
	if initErr == nil {
		if err := a.loadExamDraft(); err != nil {
			a.libraryStatus = "考试进度读取失败：" + err.Error()
		}
		if err := a.prepareReleaseNotes(buildinfo.Version, existingDatabase); err != nil {
			log.Print("更新公告版本记录失败：", err)
		}
	}
	a.loadShareDirectory()
	if !a.macOS {
		a.configureAI()
	}
	a.jobs = newLibraryJobs()
	defer a.jobs.close()
	if initErr != nil {
		a.importOpen = true
		a.importError = true
		a.importMessage = "加载本地题库失败：" + initErr.Error()
	}
	mygo.App.WhenReady(func() {
		a.configureAppearance()
		if a.macOS {
			// Keep the application and its data session alive after the red button
			// closes the window. Dock activation creates a new native window.
			a.dispatch = a.dispatchMacUpdate
			a.configureMacMenu()
			mygo.App.OnWindowAllClosed(func() {})
			mygo.App.OnActivate(func(bool) {
				if a.win == nil && !a.closed {
					a.openMainWindow()
				}
			})
			mygo.App.OnQuit(a.shutdown)
		}
		a.openMainWindow()
		if !a.macOS {
			a.configureUpdater()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
	}
}

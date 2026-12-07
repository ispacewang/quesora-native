// 文件选择、导入和删除的异步编排。数据库任务串行执行，结果经 publish 返回 UI 线程。

package desktop

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"

	"github.com/ispacewang/quesora-native/internal/domain"
	"github.com/ispacewang/quesora-native/internal/importer"
)

// Serial jobs preserve the order of imports, answers, resets and deletes.
type libraryJobs struct {
	queue chan func()
	done  sync.WaitGroup
}

// newLibraryJobs 创建有界串行队列，保持导入、答题、重置和删除的提交顺序。
func newLibraryJobs() *libraryJobs {
	j := &libraryJobs{queue: make(chan func(), 128)}
	j.done.Add(1)
	go func() {
		defer j.done.Done()
		for job := range j.queue {
			job()
		}
	}()
	return j
}

// close 只由生命周期所有者调用一次；停止接收任务后等待已入队操作完成。
func (j *libraryJobs) close() { close(j.queue); j.done.Wait() }

// enqueue 在 UI 线程非阻塞入队；队列满时返回 false，调用方须解除自己的忙碌状态。
func (a *app) enqueue(work func()) bool {
	if a.jobs == nil || a.closed {
		return false
	}
	select {
	case a.jobs.queue <- work:
		return true
	default:
		a.libraryStatus = "操作较多，请稍后重试"
		return false
	}
}

// publish 将后台结果交给窗口调度器；窗口已关闭时丢弃模型更新。
func (a *app) publish(fn func()) {
	a.dispatch(func() {
		if !a.closed {
			fn()
			a.refreshView()
		}
	})
}
func (a *app) openImport() {
	a.importOpen = true
	if !a.importBusy {
		a.importMessage = ""
		a.importError = false
		a.importWarnings = nil
		a.importPreview = nil
		a.mappingState = mappingState{}
	}
}

func (a *app) closeImport() {
	a.importOpen = false
	a.importPreview = nil
	a.mappingState = mappingState{}
}

func (a *app) pickQuestionFile() {
	if a.importBusy || a.pickFile == nil {
		return
	}
	a.importBusy = true
	a.importMessage = "请选择题库文件…"
	a.importError = false
	pick := a.pickFile
	go func() {
		paths, err := pick()
		a.publish(func() {
			a.importBusy = false
			if err != nil {
				a.importError = true
				a.importMessage = "无法选择文件：" + err.Error()
				return
			}
			a.importMessage = ""
			if len(paths) > 0 {
				a.startImport(paths)
			}
		})
	}()
}

// startImport 在后台解析一个文件，此阶段不写入题库数据库。
func (a *app) startImport(paths []string) {
	if a.importBusy || a.restoreBusy || a.updates.installing {
		return
	}
	a.importOpen = true
	a.importWarnings = nil
	a.importError = false
	a.importPreview = nil
	a.importPreviewBank = 0
	a.mappingState = mappingState{}
	if len(paths) != 1 {
		a.importError = true
		a.importMessage = "请每次导入一个文件；同一 Excel 的多个工作表会自动拆分为题库。"
		return
	}
	if a.store == nil {
		a.importError = true
		a.importMessage = "题库数据库不可用，请检查数据目录后重新打开程序。"
		return
	}
	filename := paths[0]
	a.importBusy = true
	a.importMessage = "正在解析 " + filepath.Base(filename) + "…"
	if !a.enqueue(func() {
		result, err := importer.ParseFile(filename)
		var preview *importPreview
		if err == nil {
			preview = newImportPreview(filename, result)
		}
		a.publish(func() {
			a.importBusy = false
			if !a.importOpen {
				return
			}
			a.mapBook = result.Source
			a.mapFile = filename
			if err != nil {
				a.importError = true
				a.importWarnings = result.Warnings
				a.importMessage = "导入失败：" + err.Error()
				return
			}
			a.importMessage = ""
			a.importPreview = preview
		})
	}) {
		a.importBusy = false
		a.importError = true
		a.importMessage = "后台任务队列繁忙，请稍后重试。"
	}
}

// confirmImport 仅提交用户已审阅的解析快照，不重复读取可能已变化的源文件。
func (a *app) confirmImport() {
	if a.importPreview == nil || !a.importOpen || a.importBusy || a.store == nil || a.restoreBusy || a.updates.installing {
		return
	}
	store, result := a.store, a.importPreview.result
	a.importBusy = true
	a.importError = false
	a.importMessage = "正在保存题库…"
	if !a.enqueue(func() {
		err := store.ImportBanks(result)
		committed := err == nil
		var qs []domain.Question
		if committed {
			qs, err = store.LoadQuestions()
		}
		a.publish(func() {
			if committed {
				a.importPreview = nil
			}
			a.finishImport(result, qs, err)
		})
	}) {
		a.importBusy = false
		a.importError = true
		a.importMessage = "后台任务队列繁忙，请稍后重试。"
	}
}

// finishImport 只在 UI 线程接收解析结果，重置失效筛选并选中新导入题库。
func (a *app) finishImport(result importer.Result, qs []domain.Question, err error) {
	a.importBusy = false
	a.importWarnings = result.Warnings
	if err != nil {
		a.importError = true
		a.importMessage = "导入失败：" + err.Error()
		return
	}
	a.questions = qs
	a.savedWrong = false
	a.exportOpen = false
	a.syncStars()
	a.clearStudyScope()
	a.bank = result.Banks[0].Name
	a.filter = "全部"
	a.filters = nil
	a.importantOnly = false
	a.onlyWrong = false
	a.reorder()
	a.navigate(0)
	count := 0
	for _, b := range result.Banks {
		count += len(b.Questions)
	}
	a.importError = false
	a.importMessage = fmt.Sprintf("导入成功：%d 个题库，共 %d 道题。", len(result.Banks), count)
	a.libraryStatus = a.importMessage
}
func (a *app) saveTemplate() {
	if a.importBusy || a.win == nil {
		return
	}
	a.importBusy = true
	a.importMessage = "请选择模板保存位置…"
	a.importError = false
	win := a.win
	go func() {
		filename, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: win, Title: "保存题库模板", DefaultPath: "题库模板.xlsx", Filters: []mygo.FileFilter{{Name: "Excel 工作簿", Extensions: []string{"xlsx"}}}})
		if err == nil && filename != "" {
			if filepath.Ext(filename) == "" {
				filename += ".xlsx"
			}
			err = importer.WriteTemplate(filename)
		}
		a.publish(func() {
			a.importBusy = false
			a.importError = err != nil
			switch {
			case err != nil:
				a.importMessage = "模板保存失败：" + err.Error()
			case filename != "":
				a.importMessage = "模板已保存，可填写后上传。"
			default:
				a.importMessage = ""
			}
		})
	}()
}
func (a *app) deleteSelectedBank() {
	if a.importBusy || a.store == nil || a.deleteName == "" {
		return
	}
	name := a.deleteName
	store := a.store
	a.importBusy = true
	if !a.enqueue(func() {
		err := store.DeleteBank(name)
		var qs []domain.Question
		if err == nil {
			qs, err = store.LoadQuestions()
		}
		a.publish(func() {
			a.importBusy = false
			if err != nil {
				a.libraryStatus = "删除失败：" + err.Error()
				return
			}
			a.deleteOpen = false
			a.questions = qs
			a.savedWrong = false
			a.exportOpen = false
			a.syncStars()
			a.clearStudyScope()
			a.bank = ""
			if names := a.bankNames(); len(names) > 0 {
				a.bank = names[0]
			}
			a.filter = "全部"
			a.filters = nil
			a.importantOnly = false
			a.onlyWrong = false
			a.reorder()
			a.navigate(0)
			a.libraryStatus = "已删除题库：" + name
		})
	}) {
		a.importBusy = false
	}
}

// syncStars 用导入的重要标记初始化尚无用户选择的题目，保留用户已明确设置的值。
func (a *app) syncStars() {
	for _, q := range a.questions {
		if _, exists := a.starred[q.ID]; !exists {
			a.starred[q.ID], _ = q.Meta["isBaoMing"].(bool)
		}
	}
}

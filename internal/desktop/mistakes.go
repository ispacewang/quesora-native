// 当前错题的文本导出和独立快照保存；保存期间捕获数据，避免题库变化污染已保存内容。

package desktop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/ispacewang/quesora-native/internal/domain"
)

// wrongPracticeCount ignores the current bank and all type filters for the tab badge.
func (a *app) wrongPracticeCount() int { return a.wrongCount("") }

func (a *app) wrongCount(bank string) int {
	count := 0
	for _, q := range a.questions {
		if r, ok := a.answers[q.ID]; ok && r.InWrongBook() && (bank == "" || bank == q.Bank) {
			count++
		}
	}
	return count
}

func (a *app) wrongCountForCurrentBank() int {
	if a.onlyWrong {
		return a.wrongPracticeCount()
	}
	if a.bank == "" {
		return 0
	}
	return a.wrongCount(a.bank)
}

func (a *app) wrongText(markdown bool) string {
	var out strings.Builder
	if markdown {
		out.WriteString("# 错题本\n\n")
	} else {
		out.WriteString("--- 错题本 ---\n\n")
	}
	index := 0
	for _, q := range a.questions {
		r, ok := a.answers[q.ID]
		if !ok || !r.InWrongBook() || !a.inPracticeBank(q) {
			continue
		}
		index++
		fmt.Fprintf(&out, "%d. %s\n\n", index, q.Prompt)
		for display, i := range domain.ResponseOrder(q, r) {
			opt := q.Options[i]
			fmt.Fprintf(&out, "%c. %s\n", rune('A'+display), opt)
		}
		given, expected := domain.ResponseLetters(q, r, r.Choice), domain.ResponseLetters(q, r, q.Answer)
		if domain.IsTextQuestion(q) {
			given, expected = r.Text, q.TextAnswer
		}
		fmt.Fprintf(&out, "\n你的答案：%s\n正确答案：%s\n解析：%s\n", given, expected, q.Explanation)
		if r.Note != "" {
			if markdown {
				out.WriteString("\n> **我的备注**\n> " + strings.ReplaceAll(r.Note, "\n", "\n> ") + "\n")
			} else {
				out.WriteString("【我的备注】" + r.Note + "\n")
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}
func (a *app) exportWrong(format string) {
	if a.win == nil || a.mistakeNoteSaving {
		return
	}
	a.exportOpen = false
	text, win := a.wrongText(format == "md"), a.win
	go func() {
		filename, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: win, Title: "导出错题", DefaultPath: "错题本." + format, Filters: []mygo.FileFilter{{Name: "错题本", Extensions: []string{format}}}})
		if err == nil && filename != "" {
			err = os.WriteFile(filename, []byte(text), 0600)
		}
		a.publish(func() {
			if err != nil {
				a.libraryStatus = "导出失败：" + err.Error()
			} else if filename != "" {
				a.libraryStatus = "错题本已导出"
			}
		})
	}()
}
func (a *app) wrongBookData() ([]byte, int, error) {
	items := []savedMistake{}
	for _, q := range a.questions {
		if r, ok := a.answers[q.ID]; a.inPracticeBank(q) && ok && r.InWrongBook() {
			items = append(items, savedMistake{q, r})
		}
	}
	data, err := json.Marshal(items)
	return data, len(items), err
}
func (a *app) saveWrongBook() {
	if a.store == nil || a.wrongSaving || a.savedWrong || a.mistakeNoteSaving {
		return
	}
	data, count, err := a.wrongBookData()
	if err != nil || count == 0 {
		return
	}
	s, bank, allBanks := a.store, a.bank, a.onlyWrong
	title := bank
	if allBanks {
		title = "错题库"
	}
	key := "mistake-book:" + time.Now().UTC().Format("20060102T150405.000000000")
	a.wrongSaving = true
	if !a.enqueue(func() {
		err := s.InsertSetting(key, string(data))
		a.publish(func() {
			a.wrongSaving = false
			if err != nil {
				a.libraryStatus = "错题本保存失败：" + err.Error()
				return
			}
			current, _, currentErr := a.wrongBookData()
			a.savedWrong = a.bank == bank && a.onlyWrong == allBanks && currentErr == nil && bytes.Equal(current, data)
			a.libraryStatus = title + " · 错题本已保存"
		})
	}) {
		a.wrongSaving = false
	}
}

// openWrongClear captures the displayed scope. An empty bank means all question banks.
func (a *app) openWrongClear(bank string) {
	if a.wrongClearBusy || a.wrongCount(bank) == 0 {
		return
	}
	a.wrongClearBank = bank
	a.wrongClearOpen = true
}

func (a *app) confirmWrongClear() {
	if !a.wrongClearOpen || a.wrongClearBusy {
		return
	}
	bank := a.wrongClearBank
	var ids []string
	for _, q := range a.questions {
		if r, ok := a.answers[q.ID]; ok && r.InWrongBook() && (bank == "" || bank == q.Bank) {
			ids = append(ids, q.ID)
		}
	}
	finish := func(err error) {
		a.wrongClearBusy = false
		if err != nil {
			a.libraryStatus = "清空错题失败：" + err.Error()
			return
		}
		for _, id := range ids {
			if r, ok := a.answers[id]; ok && !r.Correct {
				r.WrongDismissed = true
				a.answers[id] = r
			}
		}
		a.wrongClearOpen = false
		a.savedWrong, a.exportOpen = false, false
		if a.onlyWrong && bank == "" {
			a.toggleWrongPractice()
		}
		a.libraryStatus = fmt.Sprintf("已从错题库移除 %d 道题", len(ids))
	}
	if a.store == nil || len(ids) == 0 {
		finish(nil)
		return
	}
	a.wrongClearBusy = true
	s := a.store
	if !a.enqueue(func() {
		err := s.DismissWrongResponses(ids)
		a.publish(func() { finish(err) })
	}) {
		finish(fmt.Errorf("后台任务繁忙，请稍后重试"))
	}
}

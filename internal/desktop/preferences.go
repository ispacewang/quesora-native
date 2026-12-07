// 版本化学习偏好的快照/重载。先在 UI 线程序列化，再将不可变 JSON 交给串行任务队列。

package desktop

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// learningPreferences 是 SQLite 中的版本化设置快照；QuestionID 在题序重建后用于恢复位置。
type learningPreferences struct {
	FreshCycle                                        int64       `json:",omitempty"`
	Study                                             studyFilter `json:",omitzero"`
	Version                                           int
	Appearance                                        string
	Rounded                                           bool
	Dark, Random, Quick, Shuffle, LeftOpen, RightOpen bool
	Bank, QuestionID, Filter                          string
	Filters                                           []string
	ImportantOnly, OnlyWrong, QuickPauseWrong         bool
}

// preferences 在 UI 线程捕获可序列化值，并排序筛选集合，使去重比较不受 map 迭代顺序影响。
func (a *app) preferences() learningPreferences {
	p := learningPreferences{FreshCycle: a.freshCycle, Study: a.studyScope, Version: 2, Appearance: a.appearance, Rounded: a.rounded, Dark: a.dark, Random: a.random, Quick: a.quick, Shuffle: a.shuffle, LeftOpen: a.leftOpen, RightOpen: a.rightOpen, Bank: a.bank, Filter: a.filter, ImportantOnly: a.importantOnly, OnlyWrong: a.onlyWrong, QuickPauseWrong: a.quickPauseWrong}
	if q, ok := a.current(); ok {
		p.QuestionID = q.ID
	}
	for kind, enabled := range a.filters {
		if enabled {
			p.Filters = append(p.Filters, kind)
		}
	}
	sort.Strings(p.Filters)
	return p
}

// persistPreferences 仅将捕获的不可变 JSON 入队；相同快照去重，写入失败允许后续重试。
func (a *app) persistPreferences() {
	if a.store == nil || a.jobs == nil || a.closed || a.restoreBusy {
		return
	}
	data, err := json.Marshal(a.preferences())
	if err != nil {
		return
	}
	raw := string(data)
	if raw == a.lastPreferences {
		return
	}
	store := a.store
	if a.enqueue(func() {
		err := store.SetSetting("learning-preferences", raw)
		if err != nil {
			a.publish(func() { a.lastPreferences = ""; a.libraryStatus = "学习设置保存失败：" + err.Error() })
		}
	}) {
		a.lastPreferences = raw
	}
}

// restorePreferences 在启动加载题目后恢复显示状态；失效题库回退，随机排列可重建但题目按 ID 恢复。
func (a *app) restorePreferences() error {
	raw, err := a.store.Setting("learning-preferences")
	if errors.Is(err, sql.ErrNoRows) {
		if names := a.bankNames(); len(names) > 0 {
			a.bank = names[0]
		}
		a.navigate(0)
		return nil
	}
	if err != nil {
		return err
	}
	p, err := decodeLearningPreferences(raw)
	if err != nil {
		return err
	}
	a.applyPreferences(p)
	return nil
}

// decodeLearningPreferences validates persisted versions without consulting window or app state.
func decodeLearningPreferences(raw string) (learningPreferences, error) {
	p := learningPreferences{Rounded: defaultRounded}
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return p, err
	}
	if p.Version != 1 && p.Version != 2 {
		return p, fmt.Errorf("不支持的学习设置版本")
	}
	if p.Version == 1 {
		p.Appearance = "light"
		if p.Dark {
			p.Appearance = "dark"
		}
	} else if !validAppearance(p.Appearance) {
		return p, fmt.Errorf("外观设置无效")
	}
	return p, nil
}

// applyPreferences owns navigation and random ordering; it is only called on the UI thread.
func (a *app) applyPreferences(p learningPreferences) {
	a.quickPauseWrong = p.QuickPauseWrong
	a.appearance = p.Appearance
	a.rounded = p.Rounded
	a.dark, a.random, a.quick, a.shuffle = p.Dark, p.Random, p.Quick, p.Shuffle
	a.leftOpen, a.rightOpen = p.LeftOpen, p.RightOpen
	a.bank, a.filter = p.Bank, p.Filter
	if a.filter == "" {
		a.filter = "全部"
	}
	a.filters = nil
	for _, kind := range p.Filters {
		if a.filters == nil {
			a.filters = map[string]bool{}
		}
		a.filters[kind] = true
	}
	a.importantOnly, a.onlyWrong = p.ImportantOnly, p.OnlyWrong
	validBank := a.bank == ""
	names := a.bankNames()
	for _, name := range names {
		if name == a.bank {
			validBank = true
		}
	}
	if !validBank {
		a.bank = ""
		if len(names) > 0 {
			a.bank = names[0]
		}
		a.filter, a.filters, a.importantOnly, a.onlyWrong = "全部", nil, false, false
	}
	a.clearStudyScope()
	if validBank && !a.onlyWrong {
		a.setStudyScope(p.Study)
		a.freshCycle = p.FreshCycle
	}
	a.reorder()
	index := 0
	for i, q := range a.visible() {
		if q.ID == p.QuestionID {
			index = i
			break
		}
	}
	a.navigate(index)
}

func (a *app) toggleRandom() { a.random = !a.random; a.reorder(); a.navigate(0) }
func (a *app) toggleQuick() {
	a.quick = !a.quick
	if !a.quick {
		a.stopQuickAdvance()
	}
	a.persistPreferences()
}
func (a *app) toggleShuffle() { a.shuffle = !a.shuffle; a.prepareOptions(); a.persistPreferences() }

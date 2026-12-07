package desktop

import (
	"fmt"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/ispacewang/quesora-native/internal/domain"
	"sort"
	"strings"
	"time"
)

type studyFilter struct {
	Chapter, Topic, Category, Query string
	Repeated                        bool
}
type studyState struct {
	studyCache             studyResults
	freshCycle             int64
	studyGeneration        uint64
	studyOpen              bool
	studyScope, studyDraft studyFilter
	studyIDs               map[string]bool
	studyPage              int
}

func metaText(q domain.Question, key string) string {
	if v := q.Meta[key]; v != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}
func (f studyFilter) matches(q domain.Question, r domain.Response) bool {
	if f.Chapter != "" && metaText(q, "一级纲要") != f.Chapter || f.Topic != "" && metaText(q, "二级纲要") != f.Topic || f.Category != "" && metaText(q, "题目分类") != f.Category {
		return false
	}
	if f.Repeated {
		n, _, _ := r.PracticeSummary()
		if n < 2 {
			return false
		}
	}
	needle := strings.ToLower(strings.TrimSpace(f.Query))
	if needle == "" {
		return true
	}
	for _, s := range []string{q.Prompt, metaText(q, "试题编号"), r.Note} {
		if strings.Contains(strings.ToLower(s), needle) {
			return true
		}
	}
	return false
}
func (f studyFilter) summary() string {
	var parts []string
	for _, v := range []string{f.Chapter, f.Topic, f.Category, f.Query} {
		if v != "" {
			parts = append(parts, v)
		}
	}
	if f.Repeated {
		parts = append(parts, "反复错题")
	}
	return strings.Join(parts, " · ")
}
func (a *app) inStudyScope(q domain.Question) bool { return a.studyIDs == nil || a.studyIDs[q.ID] }
func (a *app) clearStudyScope() {
	a.freshCycle = 0
	a.studyScope = studyFilter{}
	a.studyIDs = nil
	a.studyOpen = false
}
func (a *app) setStudyScope(f studyFilter) {
	a.studyScope = f
	a.studyIDs = nil
	if f == (studyFilter{}) {
		return
	}
	a.studyIDs = make(map[string]bool)
	for _, q := range a.questions {
		if q.Bank == a.bank && f.matches(q, a.answers[q.ID]) {
			a.studyIDs[q.ID] = true
		}
	}
}
func (a *app) applyStudyFilter(f studyFilter, id string) {
	a.setStudyScope(f)
	a.filter = "全部"
	a.filters = nil
	a.importantOnly = false
	a.finishOpen = false
	a.studyOpen = false
	a.reorder()
	idx := 0
	if id != "" {
		for i, q := range a.visible() {
			if q.ID == id {
				idx = i
				break
			}
		}
	}
	a.navigate(idx)
}
func (a *app) openStudy() {
	a.studyGeneration++
	a.studyDraft = a.studyScope
	a.studyPage = 0
	a.studyOpen = true
}
func studyMenu(key string, value *string, names []string, changed func()) {
	label := key + " · 全部"
	if *value != "" {
		label = *value
	}
	control(key, label, nil, outlineButton, nil).Label(key).Menu(func(m *ui.Menu) {
		m.Item("全部").Checked(*value == "").OnClick(afterViewChange(func() {
			*value = ""
			changed()
		}))
		for _, s := range names {
			m.Item(s).Checked(s == *value).OnClick(afterViewChange(func() {
				*value = s
				changed()
			}))
		}
	})
}

type studyResults struct {
	generation uint64
	filter     studyFilter
	matches    []int
	names      [3][]string
	valid      bool
}

func (a *app) studyResults(f studyFilter) studyResults {
	out := studyResults{generation: a.studyGeneration, filter: f, valid: true}
	seen := [3]map[string]bool{{}, {}, {}}
	for i, q := range a.questions {
		if q.Bank != a.bank {
			continue
		}
		for j, key := range []string{"一级纲要", "二级纲要", "题目分类"} {
			if j == 1 && f.Chapter != "" && metaText(q, "一级纲要") != f.Chapter {
				continue
			}
			s := metaText(q, key)
			if s != "" && !seen[j][s] {
				seen[j][s] = true
				out.names[j] = append(out.names[j], s)
			}
		}
		if f.matches(q, a.answers[q.ID]) {
			out.matches = append(out.matches, i)
		}
	}
	for i := range out.names {
		sort.Strings(out.names[i])
	}
	return out
}
func (a *app) studyDialog() {
	f := &a.studyDraft
	_, h := contextDimensions()
	nativeModal(&a.studyOpen, false, func() {
		ui.Text("选题练习 · "+a.bank).Style(mygostyle.FontSize(18), mygostyle.FontWeight(600))
		query := boundValue(&f.Query)
		ui.TextInput(query).Placeholder("搜索题干、试题编号或我的备注").Key("query").Label("搜索题目").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(36), mygostyle.Padding(6, 10), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border))
		ui.Dynamic(func() {
			f.Query = query.Get()
			cached := &a.studyCache
			if !cached.valid || cached.generation != a.studyGeneration || cached.filter != *f {
				*cached = a.studyResults(*f)
				a.studyPage = 0
			}
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6), mygostyle.Wrap(true)).Children(func() {
				if len(cached.names[0]) > 0 {
					studyMenu("一级纲要", &f.Chapter, cached.names[0], func() { f.Topic = "" })
				}
				if len(cached.names[1]) > 0 {
					studyMenu("二级纲要", &f.Topic, cached.names[1], func() {})
				}
				if len(cached.names[2]) > 0 {
					studyMenu("题目分类", &f.Category, cached.names[2], func() {})
				}
				style := outlineButton
				if f.Repeated {
					style = primaryButton
				}
				control("repeat", "反复错题", nil, style, func() { f.Repeated = !f.Repeated }).Tooltip("累计答错至少两次的题目")
			})
			n := len(cached.matches)
			pages := max(1, (n+9)/10)
			a.studyPage = min(a.studyPage, pages-1)
			ui.ScrollView().Key(fmt.Sprintf("found-%d", a.studyPage)).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(max(90, h-324))).Children(func() {
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
					if n == 0 {
						ui.Text("没有匹配题目，请调整筛选或关键词。").Style(mygostyle.FontSize(13))
					}
					for _, i := range cached.matches[a.studyPage*10 : min(n, (a.studyPage+1)*10)] {
						q := a.questions[i]
						r := a.answers[q.ID]
						ui.ButtonBase().Key(q.ID).Label("定位题目："+q.ID).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(8), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border)).OnClick(afterViewChange(func() { a.applyStudyFilter(*f, q.ID) })).Children(func() {
							ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
								prompt := q.Prompt
								if number := metaText(q, "试题编号"); number != "" {
									prompt = number + " · " + prompt
								}
								ui.Text(prompt).Style(mygostyle.Width(mygostyle.Fill), mygostyle.SingleLine(true), mygostyle.FontSize(14))
								if r.Note != "" {
									ui.Text("备注："+r.Note).Style(mygostyle.Width(mygostyle.Fill), mygostyle.SingleLine(true), mygostyle.FontSize(12))
								}
								wrong, streak, last := r.PracticeSummary()
								if len(r.Attempts) == 0 && !r.Correct {
									if _, ok := a.answers[q.ID]; ok {
										wrong = 1
									}
								}
								if wrong > 0 {
									date := "日期未记录"
									if last != 0 {
										date = time.Unix(last, 0).Local().Format("2006-01-02")
									}
									ui.Textf("累计错 %d 次 · 最近错答 %s · 连续答对 %d 次", wrong, date, streak).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted))
								}
							})
						})
					}
				})
			})
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
				control("prev", "上一页", nil, ghostButton, func() { a.studyPage-- }).Disabled(a.studyPage == 0)
				ui.Textf("%d/%d", a.studyPage+1, pages).Style(mygostyle.FontSize(12))
				control("next", "下一页", nil, ghostButton, func() { a.studyPage++ }).Disabled(a.studyPage+1 >= pages)
				ui.Spacer()
				control("cancel", "取消", nil, outlineButton, func() { a.studyOpen = false })
				control("start", fmt.Sprintf("练习这 %d 题", n), nil, primaryButton, func() { a.applyStudyFilter(*f, "") }).Disabled(n == 0)
			})
		})
	}, mygostyle.Width(680))
}

// 可重复的离屏预览场景，只使用内置示例；不读写用户题库。

package desktop

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/assets"
	"github.com/ispacewang/quesora-native/internal/domain"
	"github.com/ispacewang/quesora-native/internal/importer"
)

var sceneFixtures = assets.SceneFixtures

// configureScene 只配置内置样例和确定的 UI 状态，供 -snapshot 和回归截图复用。
func (a *app) configureScene(scene string) {
	var fixtures map[string]struct {
		ID                                  int
		Type, Question, Answer, Explanation string
		Options                             []string
		Meta                                map[string]any
	}
	if err := json.Unmarshal(sceneFixtures, &fixtures); err != nil {
		panic(err)
	}
	a.questions = nil
	a.answers = map[string]domain.Response{}
	a.bank = "数学基础"
	a.filter = "全部"
	a.filters = nil
	for _, kind := range []string{"single", "multi", "judge", "fill", "short"} {
		item := fixtures[kind]
		a.questions = append(a.questions, domain.Question{ID: strconv.Itoa(item.ID), Bank: "数学基础", Kind: item.Type, Prompt: item.Question, Options: item.Options, TextAnswer: item.Answer, Answer: domain.AnswerMask(item.Answer, item.Type, item.Options), Explanation: item.Explanation, Meta: item.Meta})
	}
	a.questions = append(a.questions, domain.Question{ID: "c1", Bank: "计算机基础", Kind: "单选题", Prompt: "下列哪一种数据结构遵循先进先出？", Options: []string{"栈", "队列"}, Answer: 2})
	a.navigate(0)
	switch scene {
	case "ai-settings":
		a.ai.Config.Enabled = true
		a.openAI("settings")
	case "ai-beta-off":
		a.openSettings()
	case "ai-generate":
		a.ai.Config.Enabled = true
		a.openAI("generate")
		a.ai.Topic = "岗位安全培训"
		a.ai.Bank = "安全知识巩固"
		a.ai.Material = "上岗前检查设备状态；异常时停止作业并报告。"
	case "ai-preview":
		a.ai.Config.Enabled = true
		a.openAI("generate")
		a.store = &questionStore{previewPath: "data/questions.db"}
		a.ai.Preview = append([]domain.Question(nil), a.questions[:3]...)
		a.ai.Message = "已生成 3 道题，请检查后保存。"
	case "ai-diagnose":
		a.ai.Config.Enabled = true
		a.answers[a.questions[0].ID] = domain.Response{Choice: 2, Correct: true}
		a.answers[a.questions[1].ID] = domain.Response{Choice: 1}
		a.openAI("diagnose")
		a.ai.Result = "多选题的关键概念辨析需要加强。建议按知识点整理易混选项，复习后进行一轮不看答案的重新作答。"
	case "restore":
		a.settingsOpen = true
		a.restoreOpen = true
		a.restorePath = "Quesora备份-20261103.db"
		a.store = &questionStore{previewPath: "data/questions.db"}
	case "update":
		a.updates.confirmOpen = true
		a.updates.installed = true
	case "release-notes":
		a.updates.notesOpen = true
	case "settings":
		a.settingsOpen = true
		a.store = &questionStore{previewPath: "data/questions.db"}
	case "history":
		a.historyOpen = true
	case "many-banks":
		for i := 1; i <= 18; i++ {
			q := domain.Question{ID: fmt.Sprintf("bank-%d", i), Bank: fmt.Sprintf("岗位安全培训题库·%02d·很长的题库名称用于验证完整显示", i), Kind: "单选题", Prompt: "下列哪一项是正确的操作？", Options: []string{"按规范操作", "省略检查步骤", "未经许可操作", "忽略设备报警"}, Answer: 1}
			a.questions = append(a.questions, q)
		}
		a.bank = a.questions[len(a.questions)-1].Bank
		a.navigate(0)
	case "exam-setup":
		a.openExamSetup()
	case "exam-setup-empty":
		a.questions = nil
		a.bank = ""
		a.openExamSetup()
	case "important":
		a.starred[a.questions[0].ID] = true
	case "math", "math-exam", "media", "media-exam", "share-card", "share":
		a.questions[0].Prompt = `已知函数 $f(x)=\frac{x^2-1}{x+1}$，求 $f(3)$。同时计算：
$\sum_{i=1}^{4} i^2=1^2+2^2+3^2+4^2$`
		a.questions[0].Options = []string{`\frac{1}{2}`, `\sqrt{4}`, `x_1^2`, `\pi`}
		a.questions[0].Explanation = `先约分得到 $f(x)=x-1$，再代入 $x=3$。`
		if scene != "math" && scene != "math-exam" {
			a.questions[0] = mediaDemoQuestion(a.questions[0])
		}
		if scene == "share" {
			card := captureShare(a.questions[0], nil)
			a.share.pixels, _ = renderShare(card)
			if a.share.pixels != nil {
				a.share.bitmap = ui.NewBitmap(a.share.pixels)
			}
			a.share.defaultDirectory = `C:\Users\示例\Downloads`
			a.share.open = true
		}
		if scene == "math-exam" || scene == "media-exam" {
			a.examForm = examSettings{Bank: a.bank, Minutes: 60, Counts: [5]float64{1}}
			a.exam, _ = newExamSession(a.questions, a.examForm, a.starred, time.Now())
		}
	case "exam", "exam-result":
		a.examForm = examSettings{Bank: a.bank, Minutes: 60, Counts: [5]float64{40, 30, 30, 10, 10}}
		a.exam, _ = newExamSession(a.questions, a.examForm, a.starred, time.Now())
		if scene == "exam-result" {
			for i, q := range a.exam.Questions {
				a.exam.Responses[i].Choice = q.Answer
				a.exam.Responses[i].Text = q.TextAnswer
			}
			a.exam.Responses[0].Choice = 0
			a.exam.submit(time.Now().Add(-time.Hour))
		}
	case "empty":
		a.questions = nil
		a.bank = ""
		a.leftOpen = false
		a.rightOpen = false
	case "unselected":
		a.bank = ""
		a.leftOpen = false
		a.rightOpen = false
	case "multi":
		a.navigate(1)
	case "judge":
		a.navigate(2)
	case "fill":
		a.navigate(3)
	case "short":
		a.navigate(4)
	case "selected":
		a.choose(1)
	case "correct":
		a.choose(1)
		a.submit()
	case "mistake-note":
		a.choose(0)
		a.submit()
		q, _ := a.current()
		r := a.answers[q.ID]
		r.Note = "先配方成 (x − 1)²，再判断最小值；不要把顶点横坐标当成函数值。"
		a.answers[q.ID] = r
		a.store = &questionStore{previewPath: "data/questions.db"}
	case "wrong":
		a.choose(0)
		a.submit()
	case "wrong-clear":
		a.answers[a.questions[0].ID] = domain.Response{Choice: 1}
		a.toggleWrongPractice()
		a.openWrongClear("")
	case "exam-resume":
		e, err := newExamSession(a.questions, examSettings{Bank: a.bank, Minutes: 30, Counts: [5]float64{1, 1, 1, 1, 1}}, a.starred, time.Now().Add(-4*time.Minute))
		if err == nil {
			e.Responses[0].Choice = e.Questions[0].Answer
			a.pendingExam, a.examResumeOpen = e, true
		}
	case "wrong-library":
		a.answers[a.questions[0].ID] = domain.Response{Choice: 1}
		a.answers["c1"] = domain.Response{Choice: 1}
		a.toggleWrongPractice()
	case "import-preview":
		questions := demoQuestions()
		for i := range questions {
			questions[i].Meta = map[string]any{"来源行": i + 2}
		}
		result := importer.Result{Banks: []importer.Bank{
			{Name: "练习题库-数学基础", Questions: questions[:6]},
			{Name: "练习题库-计算机基础", Questions: questions[6:]},
		}, Warnings: []string{"数学基础 第 8 行：答案为空，已跳过。"}}
		a.importOpen = true
		a.importPreview = newImportPreview("练习题库.xlsx", result)
	}
}

// mediaDemoQuestion is a synthetic fixture shared by snapshots and export tests.
func mediaDemoQuestion(q domain.Question) domain.Question {
	q.Prompt = `观察函数 $f(x)=x^2-1$ 的图像。若 $f(x)=3$，下列哪组是方程的解？`
	q.Options = []string{`$x=-2$ 或 $x=2$`, `$x=-1$ 或 $x=1$`, `$x=0$ 或 $x=3$`, `$x=1$ 或 $x=3$`}
	q.TextAnswer = "A"
	q.Answer = 1
	q.Explanation = `移项得 $x^2=4$，所以 $x=\pm 2$。`
	q.Meta = map[string]any{"diagram": json.RawMessage(`{"boundingbox":[-4,7,4,-3],"axis":true,"grid":true,"elements":[{"type":"functiongraph","attrs":["x^2-1"],"opts":{"strokeColor":"#d45e2e","strokeWidth":3}}]}`)}
	return q
}

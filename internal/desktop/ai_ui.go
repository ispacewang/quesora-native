// 原生 AI 助手：沿用现有主题、间距和模态布局，底部操作固定、正文独立滚动。
package desktop

import (
	"fmt"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/ispacewang/quesora-native/internal/ai"
	"github.com/ispacewang/quesora-native/internal/assets"
	"github.com/ispacewang/quesora-native/internal/domain"
)

var aiIconFiles = assets.Files
var aiBrandIcons map[string]*ui.SVG
var aiIconsOnce sync.Once

func aiProviderIcon(id string) *ui.SVG {
	aiIconsOnce.Do(func() {
		aiBrandIcons = map[string]*ui.SVG{}
		for _, p := range ai.Providers() {
			raw, e := aiIconFiles.ReadFile("resources/providers/" + p.ID + ".svg")
			if e == nil {
				aiBrandIcons[p.ID] = ui.MustParseSVG(raw)
			}
		}
	})
	return aiBrandIcons[id]
}

var aiSparkIcon = svgIcon(`<path d="m12 3 2.8 6.2L21 12l-6.2 2.8L12 21l-2.8-6.2L3 12l6.2-2.8z"/>`)

func aiField(label string, value *string, password bool) {
	ui.Column().Key(label).Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(500))
		boundTextInput(value).Password(password).Key("input").Label(label).Style(s.Width(s.Fill), s.Height(36), s.Radius(cornerRadius(36)), s.FontSize(13))
	})
}
func (a *app) aiDialogs() {
	_, h := contextDimensions()
	wasOpen := a.ai.Open
	nativeModal(&a.ai.Open, a.ai.Saving, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Style(s.Padding(20, 24, 12)).Children(func() {
			icon(aiSparkIcon, 20)
			ui.Text("AI 助手 · Beta").Style(s.FontSize(18), s.FontWeight(600))
			ui.Spacer()
			p, _ := ai.ProviderByID(a.ai.Config.Selected)
			ui.Icon(aiProviderIcon(p.ID)).Style(s.Width(18), s.Height(18))
			ui.Text(p.Name).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			if a.ai.Config.Enabled {
				control("disable-ai", "关闭 AI", nil, outlineButton, a.toggleAIFeatures).
					Tooltip("关闭 AI 功能并隐藏入口").Style(s.Height(28)).Disabled(a.aiConfigWriting())
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Style(s.Padding(0, 24, 12)).Children(func() {
			for _, tab := range []struct{ ID, Name string }{{"generate", "出题"}, {"diagnose", "学习诊断"}, {"settings", "服务商配置"}} {
				style := ghostButton
				if a.ai.Tab == tab.ID {
					style = outlineButton
				}
				control("tab-"+tab.ID, tab.Name, nil, style, func() { a.openAI(tab.ID); a.ai.Message = ""; a.ai.Error = false }).Disabled(a.ai.Busy || a.ai.Saving || !a.ai.Config.Enabled && tab.ID != "settings").Style(s.Height(28))
			}
			if a.ai.JudgeQuestion.ID != "" {
				control("tab-judge", "单题复核", nil, outlineButton, func() { a.ai.Tab = "judge" }).Disabled(a.ai.Busy || a.ai.Saving).Style(s.Height(28))
			}
		})
		ui.ScrollView().Key("ai-body-"+a.ai.Tab).Style(s.Width(s.Fill), s.MaxHeight(max(120, h-260))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Style(s.Padding(0, 24, 20)).Disabled(a.ai.Busy || a.ai.Saving).Children(func() {
				switch a.ai.Tab {
				case "settings":
					a.aiSettingsBody()
				case "diagnose":
					a.aiDiagnosisBody()
				case "judge":
					a.aiJudgmentBody()
				default:
					a.aiGenerateBody()
				}
			})
		})
		color := s.Palette.TextMuted
		if a.ai.Error {
			color = s.Palette.Danger
		}
		ui.Text(a.aiStatusText()).Label("AI任务状态").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.4), s.TextColor(color), s.Padding(8, 24), s.MaxHeight(64))
		ui.Row().Style(s.Width(s.Fill), s.Padding(14, 24), s.BorderColor(s.Palette.Border), s.Gap(8), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			if a.ai.Busy && !a.aiConfigWriting() {
				control("cancel-task", "取消任务", nil, outlineButton, a.cancelAITask).Label("取消AI任务")
			}
			if !a.ai.Busy && a.ai.Tab == "settings" {
				control("forget-key", "删除已存密钥", nil, ghostButton, a.forgetAIProvider).Label("删除AI密钥").Style(s.TextColor(s.Palette.Danger)).Disabled(a.ai.Saving || a.ai.Config.Profiles[a.ai.EditorProvider].Key == "")
			}
			ui.Spacer()
			if !a.ai.Busy {
				switch a.ai.Tab {
				case "settings":
					control("test", "测试连接", nil, outlineButton, a.testAIConnection).Label("测试AI连接").Disabled(a.ai.Saving || !a.ai.Config.Enabled)
					control("save-settings", "保存配置", nil, primaryButton, a.saveAISettings).Label("保存AI配置").Disabled(a.ai.Saving)
				case "diagnose":
					control("diagnose", "开始诊断", nil, primaryButton, a.diagnoseAI).Label("开始AI诊断").Disabled(a.ai.Saving)
				case "judge":
					control("apply-judgment", "应用到练习记录", checkIcon, primaryButton, a.applyAIJudgment).Label("应用AI复核").Disabled(a.ai.Saving || a.ai.Judgment == nil)
				default:
					if len(a.ai.Preview) > 0 {
						control("discard", "放弃预览", nil, outlineButton, func() { a.ai.Preview = nil; a.ai.Message = "" }).Disabled(a.ai.Saving)
						control("save-bank", "保存为题库", bookIcon, primaryButton, a.saveAIPreview).Label("保存AI题库").Disabled(a.ai.Saving || a.store == nil)
					} else {
						control("generate", "生成预览", aiSparkIcon, primaryButton, a.generateAIQuestions).Label("生成AI题库预览").Disabled(a.ai.Saving || a.importBusy)
					}
				}
			}
			control("close-ai", "关闭", nil, outlineButton, a.closeAI).Label("关闭AI助手").Disabled(a.ai.Saving || a.aiConfigWriting())
		})
	}, s.Width(680), s.Padding(0), s.Gap(0))
	if wasOpen && !a.ai.Open {
		if a.ai.Saving || a.aiConfigWriting() {
			a.ai.Open = true
		} else {
			a.closeAI()
		}
	}
}

func (a *app) aiSettingsBody() {
	ui.Text("选择服务商").Style(s.FontSize(12), s.FontWeight(500))
	ui.Box().Key("ai-providers").Style(s.Width(s.Fill), s.Columns(s.Repeat(5, s.Fr(1))), s.Gap(8)).Children(func() {
		for _, p := range ai.Providers() {
			box := ui.ButtonBase().Key(p.ID).Label("AI服务商："+p.Name).Style(s.MinWidth(0), s.Height(72), s.Radius(cornerRadius(72)), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background)).OnClick(afterViewChange(func() { a.selectAIProvider(p.ID) }))
			if p.ID == a.ai.EditorProvider {
				box.Style(s.BorderColor(s.Palette.Accent)).Style(s.Background(s.Palette.Accent.Alpha(.06)))
			}
			box.Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
					ui.Icon(aiProviderIcon(p.ID)).Style(s.Width(24), s.Height(24))
					ui.Text(p.Name).Style(s.FontSize(11), s.FontWeight(500), s.SingleLine(true))
				})
			})
		}
	})
	settingRow("提交时使用 AI 判题", "日常练习提交后交给当前模型判题；失败可重试。考试仍按本地标准答案评分。", a.ai.EditorAuto, func() { a.ai.EditorAuto = !a.ai.EditorAuto })
	aiField("API 地址", &a.ai.Editor.BaseURL, false)
	aiField("模型名称 / 推理接入点 ID", &a.ai.Editor.Model, false)
	aiField("API Key", &a.ai.Editor.Key, true)
	ui.Text("密钥仅使用 Windows 当前用户加密保存在本机，不包含在题库备份中。切换厂商后请分别保存配置。").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
	p, _ := ai.ProviderByID(a.ai.EditorProvider)
	if p.ID == "qwen" {
		ui.Text("千问密钥与地域对应；可填写百炼控制台提供的业务空间专属地址。").Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	}
	if p.ID == "doubao" {
		ui.Text("豆包填写已开通模型的 Model ID，或控制台创建的 ep- 推理接入点 ID。").Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	}
	ui.Text("测试连接会发送一条极短请求，可能产生少量费用。").Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
}

// aiGenerationProviderSelect 使用 MyGo 原生选择器，收起时只占一行并保留键盘导航。
func (a *app) aiGenerationProviderSelect() {
	selected := ui.NewSignal(a.ai.Config.Selected)
	ui.Watch(selected.Get, func(value, _ string) {
		if value != a.ai.Config.Selected {
			a.selectAIGenerationProvider(value)
			a.refreshView()
		}
	})
	sel := ui.SelectBase(selected)
	trigger := sel.Trigger.Key("generation-provider").Label("选择出题服务商").Style(s.Width(s.Fill)).Style(s.MinWidth(0)).Style(s.Height(36)).Style(s.Padding(0, 12)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Background(s.Palette.Background)).Style(s.Radius(cornerRadius(36)))
	trigger.Style(s.Hover(s.BorderColor(s.Palette.TextMuted.Alpha(.5))), s.Focused(s.BorderColor(s.Palette.Accent)))
	trigger.Children(func() {
		p, _ := ai.ProviderByID(a.ai.Config.Selected)
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(aiProviderIcon(p.ID)).Style(s.Width(18), s.Height(18)).Style(s.NoShrink(true))
			ui.Text(p.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13))
			ui.Icon(rightIcon).Style(s.Rotate(90)).Style(s.Width(12), s.Height(12)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(s.Padding(4)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Radius(cornerRadius(80))).Style(s.Overflow(s.Clip)).Style(s.Background(s.Palette.Background)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: s.RGBA(0, 0, 0, .12)}))
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(220)).Children(func() {
			for _, p := range ai.Providers() {
				item := sel.Item(p.ID).Label("出题服务商：" + p.Name).Style(s.Width(s.Fill)).Style(s.Padding(8, 10))
				item.Style(s.Focused(s.Background(s.Palette.Surface)))
				item.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Icon(aiProviderIcon(p.ID)).Style(s.Width(16), s.Height(16)).Style(s.NoShrink(true))
						ui.Text(p.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontSize(13))
						status := "未配置"
						if a.ai.Config.Profiles[p.ID].Key != "" {
							status = "已配置"
						}
						ui.Text(status).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						if p.ID == a.ai.Config.Selected {
							ui.Icon(checkIcon).Style(s.Width(13), s.Height(13)).Style(s.NoShrink(true), s.TextColor(s.Palette.Accent))
						}
					})
				})
			}
		})
	})
}

func (a *app) aiGenerateBody() {
	if len(a.ai.Preview) > 0 {
		a.aiPreviewBody()
		return
	}
	ui.Column().Key("generation-provider-field").Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text("出题服务商").Style(s.FontSize(12), s.FontWeight(500))
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() { a.aiGenerationProviderSelect() })
			control("configure-generation-provider", "配置此服务商", settingsIcon, outlineButton, func() { a.openAI("settings") }).Label("配置出题服务商").Style(s.Height(36))
		})
		profile := a.ai.Config.Profiles[a.ai.Config.Selected]
		status := "未配置"
		if profile.Key != "" {
			status = "已配置"
		}
		ui.Text("当前模型："+profile.Model+" · "+status).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
	ui.Text("根据主题或参考资料生成标准题目").Style(s.FontSize(14), s.FontWeight(600))
	ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() { aiField("新题库名称", &a.ai.Bank, false) })
		ui.Column().Style(s.Width(100)).Children(func() { aiField("题量（1–500）", &a.ai.Count, false) })
	})
	aiField("出题主题", &a.ai.Topic, false)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text("参考资料（可选）").Style(s.FontSize(12), s.FontWeight(500))
		ui.Spacer()
		control("attach", "添加附件", uploadIcon, outlineButton, a.pickAIMaterial).Label("添加AI参考资料").Style(s.Height(28))
		if a.ai.Material != "" {
			control("clear-material", "清除", nil, ghostButton, func() { a.ai.Material = ""; a.ai.MaterialName = "" }).Style(s.Height(28))
		}
	})
	if a.ai.MaterialName != "" {
		ui.Text(a.ai.MaterialName).Style(s.Width(s.Fill), s.FontSize(11), s.TextColor(s.Palette.Accent))
	}
	boundTextArea(&a.ai.Material).Placeholder("可粘贴资料，或添加 TXT、Markdown、CSV、Excel、DOCX、文本 PDF（16 MiB / 60000 字以内）").Key("ai-material").Label("AI参考资料正文").Style(s.Width(s.Fill), s.Height(110), s.FontSize(12), s.Radius(cornerRadius(80)))
	ui.Text("点击生成后，主题和参考资料将发送至当前服务商，可能产生费用。生成结果先预览，确认保存后才会写入题库。").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
}
func (a *app) aiPreviewBody() {
	i := min(max(a.ai.PreviewIndex, 0), len(a.ai.Preview)-1)
	q := a.ai.Preview[i]
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Textf("预览 %d / %d · %s", i+1, len(a.ai.Preview), q.Kind).Style(s.FontSize(12), s.FontWeight(600))
		ui.Spacer()
		control("preview-prev", "上一题", leftIcon, outlineButton, func() { a.ai.PreviewIndex-- }).Disabled(i == 0)
		control("preview-next", "下一题", rightIcon, outlineButton, func() { a.ai.PreviewIndex++ }).Disabled(i+1 == len(a.ai.Preview))
	})
	mathText(q.Prompt, 15, s.Palette.Text).Style(s.Width(s.Fill), s.FontWeight(600), s.LineHeight(1.6))
	questionDiagram(q, false)
	for i, opt := range q.Options {
		mathTextPrefix(fmt.Sprintf("%c. ", 'A'+i), opt, 13, s.Palette.Text, 300).Style(s.Width(s.Fill), s.Padding(8, 12), s.Radius(cornerRadius(36)), s.Background(s.Palette.Surface))
	}
	ans := q.TextAnswer
	if !domain.IsTextQuestion(q) {
		ans = domain.Letters(q.Answer)
	}
	mathTextPrefix("答案：", ans, 13, s.Palette.Success, 300).Style(s.Width(s.Fill))
	mathText(q.Explanation, 12, s.Palette.TextMuted).Style(s.Width(s.Fill), s.LineHeight(1.6))
}
func (a *app) aiDiagnosisBody() {
	good, bad := a.counts()
	ui.Text("当前题库："+a.bank).Style(s.Width(s.Fill), s.FontSize(14), s.FontWeight(600))
	ui.Textf("已答 %d 题 · 正确 %d · 错误 %d", good+bad, good, bad).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	ui.Text("仅发送当前题库名称和各题型答题统计，分析薄弱题型及下一步学习建议。").Style(s.Width(s.Fill), s.FontSize(12), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
	if a.ai.Result != "" {
		ui.Text(a.ai.Result).Style(s.Width(s.Fill), s.FontSize(14), s.LineHeight(1.7)).Selectable()
	}
}
func (a *app) aiJudgmentBody() {
	mathText(a.ai.JudgeQuestion.Prompt, 14, s.Palette.Text).Style(s.Width(s.Fill), s.FontWeight(600), s.LineHeight(1.6))
	ui.Text("复核会发送本题题干、选项、参考答案和本次作答。AI 判断仅供参考，确认应用后才更新练习记录。").Style(s.Width(s.Fill), s.FontSize(11), s.LineHeight(1.6), s.TextColor(s.Palette.TextMuted))
	if a.ai.Judgment != nil {
		label := "AI 认为：需订正"
		color := s.Palette.Danger
		if a.ai.Judgment.Correct {
			label = "AI 认为：回答正确"
			color = s.Palette.Success
		}
		ui.Text(label).Style(s.Width(s.Fill), s.FontSize(14), s.FontWeight(600), s.TextColor(color))
		ui.Text(a.ai.Judgment.Explanation).Style(s.Width(s.Fill), s.FontSize(13), s.LineHeight(1.7)).Selectable()
	}
}

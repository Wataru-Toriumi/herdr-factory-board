package automation

import (
	"fmt"
	"strings"

	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/board"
	"github.com/Wataru-Toriumi/herdr-factory-board/src/domain/schedule"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const FormHint = "Tab 項目移動   Enter 本文で改行   Ctrl+S 保存   Esc 取消"

type Settings struct {
	Timing, Prompt, Agent string
	Days, From, Until     string
}

func RuleSettings(r schedule.Rule) Settings {
	return Settings{
		Timing: r.TimingValue(), Prompt: r.Prompt, Agent: r.Agent,
		Days: r.Days, From: r.From, Until: r.Until,
	}
}

type Form struct {
	*tview.Form
	Prompt                     *tview.TextArea
	dir, agent                 string
	save, cancel, agentChanged func()
}

func NewForm(r schedule.Rule, kind string, initial Settings, submit func(Settings), cancel, agentChanged func()) *Form {
	label, example := "毎日の時刻", "09:00"
	if kind == schedule.Every {
		label, example = "実行間隔", "15m"
	}
	timing := tview.NewInputField().SetLabel(label).SetPlaceholder(example).SetFieldWidth(12).SetText(initial.Timing)
	prompt := tview.NewTextArea().SetLabel("実行内容").SetSize(6, 0).SetText(initial.Prompt, true)
	f := &Form{
		Form:         tview.NewForm(),
		Prompt:       prompt,
		dir:          r.Dir,
		agent:        initial.Agent,
		cancel:       cancel,
		agentChanged: agentChanged,
	}
	days := tview.NewInputField().SetLabel("実行曜日").SetPlaceholder("毎日 / 平日 / 月水金").SetText(initial.Days)
	from := tview.NewInputField().SetLabel("開始時刻").SetPlaceholder("09:00（空欄で終日）").SetText(initial.From)
	until := tview.NewInputField().SetLabel("終了時刻").SetPlaceholder("18:00（空欄で終日）").SetText(initial.Until)
	f.save = func() {
		submit(Settings{
			Timing: strings.TrimSpace(timing.GetText()), Prompt: prompt.GetText(), Agent: f.agent,
			Days: days.GetText(), From: from.GetText(), Until: until.GetText(),
		})
	}
	f.AddFormItem(timing).AddFormItem(prompt).AddFormItem(days).AddFormItem(from).AddFormItem(until)
	f.AddButton("保存", f.save).AddButton("取消", cancel)
	title := " 定期実行の登録 "
	if r.ID != 0 {
		title = fmt.Sprintf(" 定期実行 #%d の編集 ", r.ID)
		f.SetFocus(1)
	}
	f.SetBorder(true).SetTitle(title)
	return f
}

func (f *Form) Context() string {
	return "担当: " + board.AgentLabel(f.agent) + "（Ctrl+G 切替）  作業先: " + f.dir
}

func (f *Form) HandleKey(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyCtrlS:
		f.save()
	case tcell.KeyEscape:
		f.cancel()
	case tcell.KeyCtrlG:
		f.agent = board.NextAgent(f.agent)
		f.agentChanged()
	default:
		return event
	}
	return nil
}

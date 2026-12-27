package desktop

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var linkPattern = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

func (a *app) toolCards(c *ui.Context, row *messageRow) {
	calls := ui.NewMemoFunc(func() []workspace.ToolCall { return row.message.Get().ToolCalls }, nil)
	ui.Show(func() bool { return len(calls.Get()) > 0 }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.MarginTop(6)).Children(func() {
			ui.For(calls, func(call workspace.ToolCall) string { return call.ID }, func(call workspace.ToolCall) {
				a.toolCard(c, row, call.ID)
			})
		})
	})
}

func (a *app) toolCard(c *ui.Context, row *messageRow, id string) {
	call := func() workspace.ToolCall {
		for _, item := range row.message.Get().ToolCalls {
			if item.ID == id {
				return item
			}
		}
		return workspace.ToolCall{}
	}
	name := id
	for _, item := range row.message.Peek().ToolCalls {
		if item.ID == id {
			name = item.Name
			break
		}
	}
	open := row.toolOpen[id]
	if open == nil {
		open = ui.NewSignal(false)
		row.toolOpen[id] = open
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(2, 0)).Children(func() {
		parts := ui.CollapsibleBase(open)
		parts.Trigger.Label(name).Style(quiet, s.Width(s.Fill), s.Justify(s.Start), s.Gap(6), s.Padding(4, 8), s.Radius(8)).
			Children(func() {
				ui.Icon(chevronIcon).Style(s.Width(12), s.Height(12), s.TextColor(muted),
					s.Dynamic(func() s.Attr {
						if open.Get() {
							return s.Rotate(0)
						}
						return s.Rotate(-90)
					}))
				ui.Text(func() string { return call().Name }).Style(s.FontSize(13), s.FontWeight(s.Semibold))
				ui.Text(func() string { return a.toolStatus(call()) }).Style(s.FontSize(12), s.Dynamic(func() s.Attr {
					if call().Status == workspace.ToolFailed {
						return s.TextColor(danger)
					}
					return s.TextColor(muted)
				}))
				ui.Box().Style(s.Grow(1))
			})
		parts.Panel(func(panel ui.Element) {
			panel.Style(s.Width(s.Fill), s.Padding(4, 10), s.Gap(6), s.Background(surface), s.Radius(8))
			ui.Dynamic(func() {
				item := call()
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					if item.Arguments != "" {
						ui.Text(a.words("Arguments", "参数")).Style(s.FontSize(12), s.TextColor(muted))
						ui.Column().Selectable().Children(func() {
							ui.Text(prettyJSON(item.Arguments)).Style(s.FontSize(12), s.TextColor(muted))
						})
					}
					if item.Output != "" {
						ui.Text(a.words("Result", "结果")).Style(s.FontSize(12), s.TextColor(muted))
						ui.ScrollView().Style(s.MaxHeight(220)).Children(func() {
							ui.Column().Selectable().Children(func() {
								ui.Text(item.Output).Style(s.FontSize(12), s.TextColor(muted))
							})
						})
						a.toolSources(c, item.Output)
					}
					if item.Status == workspace.ToolComplete && item.Name == "workspace_write" {
						var output struct{ Path, Text string }
						if json.Unmarshal([]byte(item.Arguments), &output) == nil && output.Path != "" {
							a.fileButton(workspace.Attachment{Name: output.Path, MIME: "text/plain", Data: []byte(output.Text)})
						}
					}
				})
			})
		})
	})
}

func (a *app) toolStatus(call workspace.ToolCall) string {
	switch call.Status {
	case workspace.ToolRunning:
		return a.words("Running", "运行中")
	case workspace.ToolFailed:
		return a.words("Failed", "失败")
	case workspace.ToolComplete:
		return a.words("Done", "完成")
	default:
		if call.Output != "" {
			return a.words("Done", "完成")
		}
		return ""
	}
}

func prettyJSON(raw string) string {
	var out bytes.Buffer
	if json.Indent(&out, []byte(raw), "", "  ") != nil {
		return raw
	}
	return out.String()
}

func (a *app) toolSources(c *ui.Context, output string) {
	seen := make(map[string]bool)
	var links []string
	for _, raw := range linkPattern.FindAllString(output, 8) {
		raw = strings.TrimRight(raw, ".,;:!?)]}")
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Hostname() == "" || seen[raw] || !ui.SafeToOpen(raw) {
			continue
		}
		seen[raw] = true
		links = append(links, raw)
	}
	if len(links) == 0 {
		return
	}
	ui.Text(a.words("Sources", "来源")).Style(s.FontSize(12), s.TextColor(muted))
	ui.Row().Style(s.Gap(4), s.Wrap(true)).Children(func() {
		for _, link := range links {
			parsed, _ := url.Parse(link)
			label := parsed.Hostname()
			if label == "" {
				label = link
			}
			ui.ButtonBase().Label(label).Tooltip(link).Style(quiet, s.MinHeight(26), s.FontSize(12)).
				OnClick(func() { c.OpenURL(link) })
		}
	})
}

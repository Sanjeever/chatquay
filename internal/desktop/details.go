package desktop

import (
	"fmt"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) conversationDetails(current *conversation, reply *ui.Signal[*messageRow], close func(), overlay func() bool) {
	latest := ui.NewMemo(func() *messageRow {
		rows := current.rows.Get()
		for i := len(rows) - 1; i >= 0; i-- {
			if rows[i].message.Peek().Role == workspace.AssistantRole {
				return rows[i]
			}
		}
		return nil
	})
	activeReply := ui.NewMemo(func() *messageRow {
		if row := reply.Get(); row != nil {
			return row
		}
		return latest.Get()
	})
	title := func() string {
		if reply.Get() != nil {
			return a.words("Reply details", "回复详情")
		}
		return a.words("Conversation details", "对话详情")
	}
	ui.Column().Label(title).Style(s.Width(270), s.Height(s.Fill), s.NoShrink(true), s.Background(sidebar),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(line), feedback, s.Enter(s.X(12), s.Opacity(0)),
		s.When(overlay, s.Position(s.Absolute), s.Top(0), s.Right(0), s.ZIndex(2))).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, 12, 8, 16), s.Gap(4)).Children(func() {
			ui.Text(title).Role(ui.RoleHeading).Level(2).Style(s.Grow(1), s.FontWeight(s.Semibold))
			iconButton(a.words("Close details", "关闭详情"), closeIcon).OnClick(close)
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, 16, 16), s.Gap(10)).Children(func() {
				ui.Show(func() bool { return reply.Get() == nil }, func() {
					detailLine(a.words("Model", "模型"), func() string { return current.chat.Get().Model.ID })
					detailLine(a.words("Loaded messages", "已加载消息"), func() string {
						return fmt.Sprintf("%d", len(current.rows.Get()))
					})
					a.draftBudget(current)
					detailLine(a.words("Context", "上下文"), func() string {
						row := latest.Get()
						if row == nil {
							return ""
						}
						message := row.message.Get()
						used := message.Usage.Context
						if used == 0 {
							used = message.Usage.Input + message.Usage.Output
						}
						chat := current.chat.Get()
						cfg, ok := a.providerFor(chat.Model)
						if !ok || used <= 0 {
							return ""
						}
						window := generation.ContextWindow(cfg, chat.Model.ID, chat.Assistant)
						if window <= 0 {
							return ""
						}
						return fmt.Sprintf("%s / %s · %d%%", compactTokens(int(used)), compactTokens(window), used*100/int64(window))
					})
				})
				ui.Dynamic(func() {
					if row := activeReply.Get(); row != nil {
						a.replyDetails(row)
					}
				})
			})
		})
	})
}

func detailLine(label string, value func() string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.TextColor(muted), s.FontSize(13), s.NoShrink(true))
		ui.Text(func() string {
			if text := value(); text != "" {
				return text
			}
			return "—"
		}).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.TextAlign(s.End))
	})
}

func (a *app) draftBudget(current *conversation) {
	ctx := ui.Current()
	cost := ui.NewSignal(-1)
	var epoch uint64
	var stop func()
	ui.WatchFunc(func() workspace.Draft {
		return workspace.Draft{Text: current.draft.Get(), Attachments: current.attachments.Get()}
	}, func(d, _ workspace.Draft) {
		epoch++
		id := epoch
		if stop != nil {
			stop()
		}
		if d.Text == "" && len(d.Attachments) == 0 {
			cost.Set(0)
			return
		}
		cost.Set(-1)
		stop = ctx.After(160*time.Millisecond, func() {
			a.workers.Go(func() {
				value := generation.EstimateMessage(d.Text, d.Attachments)
				ctx.Post(func() {
					if id == epoch {
						cost.Set(value)
					}
				})
			})
		})
	}, nil)
	ui.OnCleanup(func() {
		epoch++
		if stop != nil {
			stop()
		}
	})
	budget := ui.NewMemo(func() int {
		chat := current.chat.Get()
		a.providers.Get()
		cfg, ok := a.providerFor(chat.Model)
		if !ok {
			return 0
		}
		return generation.ContextBudget(cfg, chat.Model.ID, chat.Assistant)
	})
	detailLine(a.words("Input budget", "输入预算"), func() string {
		if budget.Get() == 0 {
			return ""
		}
		return fmt.Sprint(budget.Get())
	})
	detailLine(a.words("Estimated draft", "草稿估算"), func() string {
		if cost.Get() < 0 {
			return "…"
		}
		return fmt.Sprintf(a.words("%d tokens", "%d 个令牌"), cost.Get())
	})
	ui.Show(func() bool { return budget.Get() > 0 && cost.Get() > budget.Get() }, func() {
		ui.Text(a.words("Draft exceeds the estimated budget. Shorten it or use a library.", "草稿可能超出输入预算，请缩短内容或使用知识库。")).Style(s.Width(s.Fill), s.TextColor(danger), s.FontSize(12))
	})
}

func (a *app) replyDetails(row *messageRow) {
	ui.Show(func() bool { return row.message.Get().Model != "" }, func() {
		detailLine(a.words("Reply model", "回复模型"), func() string { return row.message.Get().Model })
	})
	ui.Show(func() bool { return row.message.Get().Provider != "" }, func() {
		detailLine(a.words("Provider", "服务商"), func() string { return row.message.Get().Provider })
	})
	detailLine(a.words("Status", "状态"), func() string { return a.replyStatus(row.message.Get().Status) })
	ui.Show(func() bool { return row.message.Get().Created != 0 }, func() {
		detailLine(a.words("Started", "开始时间"), func() string { return time.UnixMilli(row.message.Get().Created).Format("2006-01-02 15:04:05") })
	})
	ui.Show(func() bool { return row.message.Get().FirstOutput > 0 }, func() {
		detailLine(a.words("First output", "首次输出"), func() string { return row.message.Get().FirstOutput.Round(time.Millisecond).String() })
	})
	ui.Show(func() bool { return row.message.Get().Elapsed > 0 }, func() {
		detailLine(a.words("Elapsed", "耗时"), func() string { return row.message.Get().Elapsed.Round(time.Millisecond).String() })
	})
	ui.Show(func() bool { return len(row.message.Get().AvailableTools) > 0 }, func() {
		ui.Collapsible(a.words("Available tools", "可用工具"), ui.NewSignal(false), func() {
			ui.Text(func() string { return strings.Join(row.message.Get().AvailableTools, "\n") }).Style(s.FontSize(12), s.Font("Geist Mono"), s.Width(s.Fill))
		})
	})
	ui.Show(func() bool { return row.message.Get().Usage != (workspace.Usage{}) }, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(line))
		detailLine(a.words("Input tokens", "输入令牌"), func() string { return fmt.Sprint(row.message.Get().Usage.Input) })
		ui.Show(func() bool { return row.message.Get().Usage.CacheRead > 0 }, func() {
			detailLine(a.words("Cache reads", "缓存读取"), func() string { return fmt.Sprint(row.message.Get().Usage.CacheRead) })
		})
		ui.Show(func() bool { return row.message.Get().Usage.CacheWrite > 0 }, func() {
			detailLine(a.words("Cache writes", "缓存写入"), func() string { return fmt.Sprint(row.message.Get().Usage.CacheWrite) })
		})
		detailLine(a.words("Output tokens", "输出令牌"), func() string { return fmt.Sprint(row.message.Get().Usage.Output) })
		detailLine(a.words("Total tokens", "总令牌"), func() string { return fmt.Sprint(row.message.Get().Usage.Total) })
	})
	ui.Show(func() bool { return row.message.Get().Effort != "" }, func() {
		detailLine(a.words("Reasoning effort", "推理强度"), func() string { return row.message.Get().Effort })
	})
}

func (a *app) replyStatus(status workspace.Status) string {
	switch status {
	case workspace.Generating:
		return a.words("Generating…", "正在生成…")
	case workspace.Stopped:
		return a.words("Stopped", "已停止")
	case workspace.Interrupted:
		return a.words("Interrupted", "生成中断")
	case workspace.Failed:
		return a.words("Generation failed", "生成失败")
	default:
		return a.words("Completed", "已完成")
	}
}

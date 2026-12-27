package desktop

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/Sanjeever/chatquay/internal/storage"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func diagnosticText(d storage.Diagnostics) string {
	return fmt.Sprintf("ChatQuay\nplatform=%s/%s\ngo=%s\nsqlite=%s\nschema=%d\nallocated_bytes=%d\nfree_bytes=%d",
		runtime.GOOS, runtime.GOARCH, runtime.Version(), d.SQLite, d.Schema, d.Size, d.Free)
}

func (a *app) usagePage() {
	c := ui.Current()
	usage := ui.NewSignalFunc([]storage.ModelUsage(nil), nil)
	stats := ui.NewSignal[*storage.Diagnostics](nil)
	filter, status := ui.NewSignal(""), ui.NewSignal("")
	busy := ui.NewSignal(false)
	ctx, cancel := context.WithCancel(a.ctx)
	ui.OnCleanup(cancel)
	refresh := func(compact bool) {
		if busy.Peek() {
			return
		}
		busy.Set(true)
		a.notice.Set("")
		status.Set(a.words("Reading usage…", "正在读取用量…"))
		if compact {
			status.Set(a.words("Compacting workspace…", "正在整理工作区…"))
		}
		post := c.Post
		a.workers.Go(func() {
			var err error
			if compact {
				err = a.store.Compact(ctx)
			}
			var items []storage.ModelUsage
			var d storage.Diagnostics
			if err == nil {
				items, err = a.store.Usage(ctx)
			}
			if err == nil {
				d, err = a.store.Diagnostics(ctx)
			}
			post(func() {
				if ctx.Err() != nil {
					return
				}
				busy.Set(false)
				status.Set("")
				if err != nil {
					a.notice.Set(a.words("Workspace maintenance or usage query failed", "工作区维护或用量查询失败"))
					return
				}
				usage.Set(items)
				stats.Set(&d)
			})
		})
	}
	refresh(false)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		label := a.words("Filter by model or provider", "按模型或服务商筛选")
		ui.TextInput(filter).Label(label).Placeholder(label).Style(s.Grow(1), s.MinWidth(0))
		ui.Button(a.words("Refresh", "刷新")).Disabled(busy).OnClick(func() { refresh(false) })
	})
	ui.Text(a.words("Reported tokens for saved replies. Shared branches count once. This excludes title, summary, audio and image requests.",
		"统计已保存回复中服务商返回的令牌数。共享分支去重，不含标题、摘要、语音和图片请求。")).Style(s.TextColor(muted), s.Width(s.Fill))
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(muted)) })
	list := ui.NewMemoFunc(func() []storage.ModelUsage {
		q := strings.ToLower(strings.TrimSpace(filter.Get()))
		rows := usage.Get()
		if q == "" {
			return rows
		}
		var out []storage.ModelUsage
		for _, r := range rows {
			if strings.Contains(strings.ToLower(r.Provider+" "+r.Model), q) {
				out = append(out, r)
			}
		}
		return out
	}, nil)
	ui.Show(func() bool { return stats.Get() != nil }, func() {
		ui.Text(func() string {
			var total, count int64
			for _, r := range list.Get() {
				total += r.Total
				count += r.Replies
			}
			if count == 0 {
				if len(usage.Get()) == 0 {
					return a.words("No reported usage yet", "暂无用量记录")
				}
				return a.words("No matching models", "没有匹配的模型")
			}
			return fmt.Sprintf(a.words("Tokens %d · Replies %d", "%d 个令牌 · %d 条回复"), total, count)
		}).Style(s.FontSize(18), s.FontWeight(s.Semibold))
		ui.List(list, func(r storage.ModelUsage) [2]string { return [2]string{r.Provider, r.Model} }, func(r storage.ModelUsage, row ui.ListRow) {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Height(58), s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(r.Provider + " / " + r.Model).Style(s.SingleLine(true)).TooltipTruncated()
					ui.Text(fmt.Sprintf(a.words("Input %d · Output %d · Replies %d", "输入 %d · 输出 %d · 回复 %d"), r.Input, r.Output, r.Replies)).Style(s.FontSize(12), s.TextColor(muted), s.SingleLine(true)).TooltipTruncated()
				})
				ui.Text(fmt.Sprint(r.Total)).Style(s.Font("Geist Mono"), s.FontSize(13))
			})
		}).RowHeight(58).Style(s.Width(s.Fill), s.Height(func() float32 { return float32(min(6, len(list.Get())) * 58) }))
		ui.Text(a.words("Workspace storage", "工作区存储")).Style(s.FontWeight(s.Semibold))
		ui.Text(func() string {
			d := stats.Get()
			return fmt.Sprintf(a.words("%.2f MiB allocated · %.2f MiB reusable", "已分配 %.2f MiB · 可回收 %.2f MiB"), float64(d.Size)/(1<<20), float64(d.Free)/(1<<20))
		}).Style(s.TextColor(muted))
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
			ui.Button(a.words("Copy diagnostics", "复制诊断信息")).Tooltip(a.words("Platform, versions and storage sizes", "平台、版本和存储大小")).OnClick(func() {
				c.WriteClipboardThen(diagnosticText(*stats.Peek()), func(err error) {
					if err != nil {
						a.notice.Set(a.words("Could not copy diagnostics", "无法复制诊断信息"))
						return
					}
					status.Set(a.words("Copied", "已复制"))
				})
			})
			ui.Button(a.words("Compact workspace…", "整理工作区…")).Disabled(func() bool { return busy.Get() || stats.Get().Free == 0 }).OnClick(func() {
				a.confirmAction(a.words("Reclaim unused space?", "回收未使用的空间？"), a.words("This rewrites the database and may pause writes. Keep the page open.", "此操作将重写数据库，期间可能暂停写入。请保持页面打开。"), a.words("Compact", "整理"), func() {
					for _, chat := range a.sessions {
						if chat.busy.Peek() || chat.summarizing.Peek() {
							a.notice.Set(a.words("Wait for generation to finish", "请等待生成结束"))
							return
						}
					}
					refresh(true)
				})
			})
		})
	})
}

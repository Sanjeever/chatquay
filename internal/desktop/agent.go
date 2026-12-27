package desktop

import (
	"context"
	"path/filepath"
	"time"

	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type agentApproval struct {
	// Operation is the immutable proposal for this one permission request.
	Operation tools.Operation
	// Endpoint is the recipient of any approved local data.
	Endpoint string
	// Decision delivers at most one response to the waiting tool.
	Decision chan bool
}

func (a *app) chooseWorkingFolder(current *conversation, compact bool) {
	parent, post := a.window(compact), a.mainContext.Post
	title := a.words("Choose an Agent working folder", "选择 Agent 工作目录")
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Directory: true})
		post(func() {
			if err != nil {
				current.notice.Set(a.words("Could not open folder", "无法打开目录"))
				return
			}
			if len(paths) == 1 && a.active.Peek() == current && !current.busy.Peek() {
				current.paused.Set(true)
				current.directory.Set(paths[0])
				current.program.Set("")
			}
		})
	})
}

func (a *app) chooseProgram(current *conversation, compact bool) {
	parent, post := a.window(compact), a.mainContext.Post
	title := a.words("Choose an executable for approved runs", "选择审批后可运行的程序")
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title})
		post(func() {
			if err != nil {
				current.notice.Set(a.words("Could not select a program", "无法选择程序"))
				return
			}
			if len(paths) == 1 && a.active.Peek() == current && !current.busy.Peek() && current.directory.Peek() != "" {
				current.paused.Set(true)
				current.program.Set(paths[0])
			}
		})
	})
}

func (a *app) approver(c *conversation, destination workspace.Provider) tools.Approval {
	post := a.mainContext.Post
	return func(parent context.Context, op tools.Operation) error {
		ctx, cancel := context.WithTimeout(parent, 2*time.Minute)
		defer cancel()
		request := &agentApproval{Operation: op, Endpoint: destination.Endpoint, Decision: make(chan bool, 1)}
		post(func() {
			if ctx.Err() == nil {
				c.approval.Set(request)
			}
		})
		defer post(func() {
			if c.approval.Peek() == request {
				c.approval.Set(nil)
			}
		})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ok := <-request.Decision:
			if !ok {
				return generation.ErrToolDenied
			}
			return ctx.Err()
		}
	}
}

func (a *app) agentBar(current *conversation) {
	c := ui.Current()
	ui.Show(func() bool { return current.directory.Get() != "" }, func() {
		ui.Row().Style(contentWidth, s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Icon(folderIcon).Style(s.Width(16), s.Height(16), s.TextColor(muted))
			ui.Text(func() string { return "Agent · " + filepath.Base(current.directory.Get()) }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).Tooltip(current.directory)
			ui.Button(func() string {
				if path := current.program.Get(); path != "" {
					return filepath.Base(path)
				}
				return a.words("Choose program…", "选择程序…")
			}).Style(quiet, s.MaxWidth(150), s.SingleLine(true)).Disabled(current.busy).OnClick(func() {
				if current.program.Peek() != "" {
					current.program.Set("")
					return
				}
				a.chooseProgram(current, c != a.mainContext)
			}).Tooltip(a.words("Choose or remove the program. Every run needs approval.", "选择或移除程序。每次运行都需要审批。"))
			iconButton(a.words("Turn off Agent", "关闭 Agent"), closeIcon).Disabled(current.busy).OnClick(func() {
				current.paused.Set(true)
				current.directory.Set("")
				current.program.Set("")
			})
		})
	})
	ui.Show(func() bool { return c.WindowActive().Get() }, func() {
		ui.DialogFor(current.approval, func(req *agentApproval, panel ui.Element) {
			op := req.Operation
			decide := func(approved bool) {
				select {
				case req.Decision <- approved:
				default:
				}
			}
			ui.OnCleanup(func() { decide(false) })
			title := a.words("Share local data?", "发送本地数据？")
			allow := a.words("Send once", "允许本次发送")
			deny := a.words("Deny", "拒绝")
			if op.Name == "mcp_call" {
				title = a.words("Allow this MCP tool call?", "允许本次 MCP 工具调用？")
				allow = a.words("Allow once", "允许一次")
			}
			if op.Name == "tool_failure" {
				title = a.words("Tool failed. Continue without tools?", "工具调用失败，是否停用工具并继续？")
				allow = a.words("Continue", "继续")
				deny = a.words("Stop", "停止")
			}
			if op.Name == "read_page" {
				title = a.words("Fetch this page and share its text?", "读取网页并发送正文？")
				allow = a.words("Fetch once", "允许本次读取")
			}
			if op.Name == "workspace_run" {
				title = a.words("Run this program?", "运行此程序？")
				allow = a.words("Run once", "运行一次")
			}
			if op.Name == "workspace_output" {
				title = a.words("Send this program output?", "发送程序输出？")
			}
			if op.Name == "workspace_write" {
				title = a.words("Create this file?", "创建此文件？")
				if op.Replace {
					title = a.words("Replace this file?", "替换此文件？")
				}
				allow = a.words("Write once", "允许本次写入")
			}
			panel.Label(title).Style(s.Width(620), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(90)), s.Gap(10))
			ui.Text(title).Style(s.FontWeight(s.Semibold), s.FontSize(17))
			if op.Name == "mcp_call" {
				ui.Text(a.words("Review the server, action and arguments. The server can make changes and its output will be sent to the model.",
					"请核对服务、操作和参数。服务可能执行写入等操作，其输出会发送给模型。")).Style(s.Width(s.Fill), s.TextColor(muted))
			}
			if op.Name == "workspace_run" {
				ui.Text(a.words("This program runs with your account permissions. It can access the network and files outside the folder. Check each argument below.",
					"程序以你的账户权限运行，可访问网络和工作目录以外的文件。请逐项核对下方参数。")).Style(s.Width(s.Fill), s.TextColor(danger))
			}
			if op.Directory != "" {
				ui.Text(filepath.Join(op.Directory, op.Path)).Style(s.Width(s.Fill), s.TextColor(muted))
			}
			ui.Text(req.Endpoint).Style(s.Width(s.Fill), s.TextColor(muted))
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(320), s.Shrink(1), s.Background(surface), s.Padding(10)).Children(func() {
				ui.Column().Selectable().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					if op.Replace {
						ui.Text(a.words("Current contents", "当前内容")).Style(s.FontWeight(s.Semibold))
						ui.Text(op.Before).Style(s.Width(s.Fill))
						ui.Text(a.words("Replacement", "替换内容")).Style(s.FontWeight(s.Semibold))
					}
					ui.Text(op.After).Style(s.Width(s.Fill))
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				ui.Button(deny).OnClick(func() { decide(false) }).Focus()
				ui.Button(allow).OnClick(func() { decide(true) })
			})
		})
	})
}

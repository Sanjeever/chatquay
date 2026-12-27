package desktop

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) assistantsPage() {
	editor := ui.NewSignal[*workspace.Assistant](nil)
	ui.Button(a.words("Add assistant", "添加助手")).Style(s.AlignSelf(s.Start)).OnClick(func() { editor.Set(&workspace.Assistant{}) })
	ui.For(a.assistants, func(assistant workspace.Assistant) string { return assistant.ID }, func(assistant workspace.Assistant) {
		settingsRow(assistant.Name, func() {
			ui.Button(a.words("Start chat", "开始对话")).Style(quiet).OnClick(func() { a.newChat("", assistant) })
			ui.Button(a.words("Edit", "编辑")).Style(quiet).OnClick(func() { editor.Set(&assistant) })
		})
	})
	a.assistantEditor(editor, false)
}

func (a *app) assistantEditor(editor *ui.Signal[*workspace.Assistant], perChat bool) {
	ui.DialogFor(editor, func(original *workspace.Assistant, panel ui.Element) {
		current := a.active.Peek()
		title := a.words("Assistant", "助手")
		if perChat {
			title = a.words("Conversation settings", "对话设置")
		}
		panel.Label(title).Style(s.Width(520), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(94)))
		ui.Text(title).Style(s.FontWeight(s.Semibold), s.FontSize(18))
		name, instruction := ui.NewSignal(original.Name), ui.NewSignal(original.Instruction)
		turns := ui.NewSignal(number(original.HistoryTurns))
		memory := ui.NewSignal(!original.ExcludeMemory)
		auto := ui.NewSignal(!original.ManualSummary)
		threshold := ui.NewSignal(number(original.SummaryPercent))
		prompt := ui.NewSignal(original.SummaryPrompt)
		advanced := ui.NewSignal(false)
		model, status := ui.NewSignal(original.Model), ui.NewSignal("")
		maxTokens, contextLimit := ui.NewSignal(number(original.MaxOutput)), ui.NewSignal(number(original.Context))
		temp, topP := ui.NewSignal(decimal(original.Temperature)), ui.NewSignal(decimal(original.TopP))
		cfg := a.toolConfig.Peek()
		type toolSource struct{ id, name string }
		sources := make([]toolSource, 0, len(cfg.Servers)+1)
		if cfg.SearchEnabled() {
			sources = append(sources, toolSource{"search", a.words("Web search", "网页搜索")})
		}
		for _, server := range cfg.Servers {
			sources = append(sources, toolSource{server.ID, server.Name})
		}
		checks := make(map[string]*ui.Signal[bool], len(sources))
		libraries := a.libraries.Peek()
		skills := a.skills.Peek()
		skillChecks := make(map[string]*ui.Signal[bool])
		for _, skill := range skills {
			skillChecks[skill.ID] = ui.NewSignal(slices.Contains(original.Skills, skill.ID))
		}
		target, providerName := a.embeddingTarget()
		semantic := ui.NewSignal(original.Embedding != nil && *original.Embedding == target)
		libraryChecks := make(map[string]*ui.Signal[bool])
		for _, l := range libraries {
			libraryChecks[l.ID] = ui.NewSignal(slices.Contains(original.Libraries, l.ID))
		}
		for _, source := range sources {
			checks[source.id] = ui.NewSignal(slices.Contains(original.Tools, source.id))
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.Shrink(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
				if !perChat {
					inputField(a.words("Name", "名称"), "", name).Focus()
				}
				textField(a.words("Instructions", "指令"), instruction, 3, 6)
				modelLabel := a.words("Default model", "默认模型")
				if perChat {
					modelLabel = a.words("Model", "模型")
				}
				settingsRow(modelLabel, func() {
					ui.Button(func() string {
						if m := model.Get(); m.ID != "" {
							return m.ID
						}
						return a.words("Choose model", "选择模型")
					}).OnClick(func() { a.modelChoice.Set(&modelSelection{initial: model.Peek(), choose: model.Set}) })
				})
				pairedInputs(a.words("Temperature", "温度"), temp, "Top P", topP, a.words("Default", "默认"))
				pairedInputs(a.words("Maximum output tokens", "最大输出令牌数"), maxTokens, a.words("Context tokens", "上下文令牌数"), contextLimit, "")
				inputField(a.words("Recent turns including the current prompt", "最近轮次（含当前提问）"), a.words("Fit to context window", "按上下文窗口自动选择"), turns)
				ui.Checkbox(memory, a.words("Include global and project memory", "使用全局和项目记忆"))
				if len(libraries) > 0 {
					ui.Text(a.words("Share matching excerpts with the chat model", "向对话模型发送匹配的知识库片段")).Style(s.TextColor(muted))
					for _, l := range libraries {
						ui.Checkbox(libraryChecks[l.ID], l.Name)
					}
					if target.Model != "" {
						ui.Checkbox(semantic, fmt.Sprintf(a.words("Send questions to %s / %s for semantic search", "将问题发送到 %s / %s 做语义检索"), providerName, target.Model))
					}
				}
				ui.Collapsible(a.words("Context summaries", "上下文摘要"), advanced, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Checkbox(auto, a.words("Summarize automatically", "自动生成摘要"))
						ui.Show(auto, func() {
							inputField(a.words("Window usage threshold (40–95%)", "窗口用量阈值（40–95%）"), "75", threshold)
						})
						textField(a.words("Custom summary instructions", "自定义摘要指令"), prompt, 2, 5)
					})
				})
				if len(skills) > 0 {
					ui.Text(a.words("Skills available on request", "可按需加载的技能")).Style(s.TextColor(muted))
					for _, skill := range skills {
						ui.Checkbox(skillChecks[skill.ID], skill.Name).Tooltip(skill.Description)
					}
				}
				if len(sources) > 0 {
					ui.Text(a.words("Tools", "工具")).Style(s.TextColor(muted), s.Padding(4, 0, 0))
					for _, source := range sources {
						ui.Checkbox(checks[source.id], source.name)
					}
				}
			})
		})
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
		ui.Row().Style(s.Justify(s.End), s.Gap(7)).Children(func() {
			if !perChat && original.ID != "" {
				ui.Button(a.words("Delete", "删除")).OnClick(func() {
					a.confirm(a.words("Delete assistant?", "删除助手？"), original.Name, func() {
						a.write(status, a.words("Could not delete assistant", "无法删除助手"), func(ctx context.Context) error {
							return a.store.DeleteAssistant(ctx, original.ID)
						}, func() {
							a.assistants.Set(slices.DeleteFunc(slices.Clone(a.assistants.Peek()), func(assistant workspace.Assistant) bool { return assistant.ID == original.ID }))
							editor.Set(nil)
						})
					})
				})
			}
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).OnClick(func() {
				entry := *original
				entry.Name, entry.Instruction, entry.Model = strings.TrimSpace(name.Peek()), instruction.Peek(), model.Peek()
				var err error
				if entry.MaxOutput, err = integer(maxTokens.Peek()); err == nil {
					entry.Context, err = integer(contextLimit.Peek())
				}
				if err == nil {
					entry.Temperature, err = optionalFloat(temp.Peek(), 2)
				}
				if err == nil {
					entry.TopP, err = optionalFloat(topP.Peek(), 1)
				}
				if err == nil {
					entry.HistoryTurns, err = integer(turns.Peek())
				}
				entry.ExcludeMemory = !memory.Peek()
				entry.ManualSummary = !auto.Peek()
				entry.SummaryPrompt = strings.TrimSpace(prompt.Peek())
				if err == nil && auto.Peek() {
					entry.SummaryPercent, err = integer(threshold.Peek())
					if entry.SummaryPercent != 0 && (entry.SummaryPercent < 40 || entry.SummaryPercent > 95) {
						status.Set(a.words("Choose a threshold from 40 to 95", "请输入 40 到 95 之间的阈值"))
						return
					}
				}
				selected := make([]string, 0, len(sources))
				entry.Libraries = nil
				entry.Skills = nil
				for _, skill := range skills {
					if skillChecks[skill.ID].Peek() {
						entry.Skills = append(entry.Skills, skill.ID)
					}
				}
				entry.Embedding = nil
				for _, l := range libraries {
					if libraryChecks[l.ID].Peek() {
						entry.Libraries = append(entry.Libraries, l.ID)
					}
				}
				if semantic.Peek() && len(entry.Libraries) > 0 {
					entry.Embedding = &target
				}
				for _, source := range sources {
					if checks[source.id].Peek() {
						selected = append(selected, source.id)
					}
				}
				entry.Tools = selected
				if err != nil || (!perChat && entry.Name == "") {
					status.Set(a.words("Check the required fields and generation parameters", "请检查必填项和生成参数"))
					return
				}
				if perChat {
					if current != a.active.Peek() || current.busy.Peek() || current.savingModel.Peek() > 0 {
						status.Set(a.words("Wait for the current conversation to finish updating", "请等待当前对话更新完成"))
						return
					}
					chat := current.chat.Peek()
					chat.Assistant = entry
					chat.Tools = len(entry.Tools) > 0
					chat.Model = entry.Model
					current.paused.Set(true)
					current.savingModel.Set(1)
					runJob(a, status, func(ctx context.Context) (struct{}, error) {
						return struct{}{}, a.store.UpdateChat(ctx, chat)
					}, func(_ struct{}, err error) {
						current.savingModel.Set(0)
						if err != nil {
							status.Set(a.words("Could not save conversation settings", "无法保存对话设置"))
							return
						}
						current.chat.Set(chat)
						a.upsertChat(chat)
						editor.Set(nil)
					})
					return
				}
				runJob(a, status, func(ctx context.Context) (workspace.Assistant, error) {
					return a.store.SaveAssistant(ctx, entry)
				}, func(saved workspace.Assistant, err error) {
					if err != nil {
						status.Set(a.words("Could not save assistant", "无法保存助手"))
						return
					}
					entries := slices.DeleteFunc(slices.Clone(a.assistants.Peek()), func(assistant workspace.Assistant) bool { return assistant.ID == saved.ID })
					a.assistants.Set(append(entries, saved))
					editor.Set(nil)
				})
			})
		})
	})
}

func pairedInputs(firstLabel string, first *ui.Signal[string], secondLabel string, second *ui.Signal[string], placeholder string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		half := s.Of(s.Width(0), s.Grow(1), s.MinWidth(0))
		ui.Column().Style(half).Children(func() { inputField(firstLabel, placeholder, first) })
		ui.Column().Style(half).Children(func() { inputField(secondLabel, placeholder, second) })
	})
}

func compactTokens(n int) string {
	if n >= 1_000_000 {
		value := float64(n) / 1_000_000
		if value == float64(int(value)) {
			return strconv.Itoa(int(value)) + "M"
		}
		return strconv.FormatFloat(value, 'f', 1, 64) + "M"
	}
	if n >= 1_000 {
		return strconv.Itoa(n/1000) + "k"
	}
	return strconv.Itoa(n)
}

func number(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func decimal(n *float64) string {
	if n == nil {
		return ""
	}
	return strconv.FormatFloat(*n, 'f', -1, 64)
}

func integer(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, errors.New("invalid positive integer")
	}
	return n, nil
}

func optionalFloat(value string, max float64) (*float64, error) {
	if value == "" {
		return nil, nil
	}
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || !(n >= 0 && n <= max) {
		return nil, errors.New("invalid parameter")
	}
	return &n, nil
}

func (a *app) projectsPage() {
	editor := ui.NewSignal[*workspace.Project](nil)
	ui.Button(a.words("Add project", "添加项目")).Style(s.AlignSelf(s.Start)).OnClick(func() { editor.Set(&workspace.Project{}) })
	ui.For(a.projects, func(p workspace.Project) string { return p.ID }, func(p workspace.Project) {
		settingsRow(p.Name, func() {
			ui.Button(a.words("New chat", "新对话")).Style(quiet).OnClick(func() { a.newChat(p.ID, workspace.Assistant{}) })
			ui.Button(a.words("Edit", "编辑")).Style(quiet).OnClick(func() { editor.Set(&p) })
		})
	})
	ui.DialogFor(editor, func(p *workspace.Project, panel ui.Element) {
		panel.Label(a.words("Project", "项目")).Style(s.Width(510), s.MaxHeight(s.Percent(92)))
		name, instructions, status := ui.NewSignal(p.Name), ui.NewSignal(p.Instruction), ui.NewSignal("")
		memory := ui.NewSignal(p.Memory)
		libraries := a.libraries.Peek()
		checks := make(map[string]*ui.Signal[bool])
		for _, l := range libraries {
			checks[l.ID] = ui.NewSignal(slices.Contains(p.Libraries, l.ID))
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Shrink(1)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				inputField(a.words("Name", "名称"), "", name).Focus()
				textField(a.words("Instructions", "指令"), instructions, 3, 8)
				textField(a.words("Memory", "记忆"), memory, 2, 6)
				if len(libraries) > 0 {
					ui.Text(a.words("Share matching excerpts in all project chats", "在所有项目对话中分享匹配片段")).Style(s.TextColor(muted))
					for _, l := range libraries {
						ui.Checkbox(checks[l.ID], l.Name)
					}
				}
				ui.Text(status).Style(s.TextColor(danger))
				if p.ID != "" {
					a.projectFiles(p.ID, status)
				}
			})
		})
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			if p.ID != "" {
				ui.Button(a.words("Delete", "删除")).OnClick(func() {
					a.confirm(a.words("Delete project?", "删除项目？"), p.Name, func() {
						a.write(status, a.words("Could not delete project", "无法删除项目"), func(ctx context.Context) error {
							return a.store.DeleteProject(ctx, p.ID)
						}, func() {
							a.projects.Set(slices.DeleteFunc(slices.Clone(a.projects.Peek()), func(old workspace.Project) bool { return old.ID == p.ID }))
							for _, chat := range a.sessions {
								c := chat.chat.Peek()
								if c.ProjectID == p.ID {
									c.ProjectID = ""
									chat.chat.Set(c)
									a.upsertChat(c)
								}
							}
							editor.Set(nil)
						})
					})
				})
			}
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).OnClick(func() {
				entry := workspace.Project{ID: p.ID, Name: strings.TrimSpace(name.Peek()), Instruction: instructions.Peek(), Memory: memory.Peek()}
				for _, l := range libraries {
					if checks[l.ID].Peek() {
						entry.Libraries = append(entry.Libraries, l.ID)
					}
				}
				runJob(a, status, func(ctx context.Context) (workspace.Project, error) { return a.store.SaveProject(ctx, entry) },
					func(saved workspace.Project, err error) {
						if err != nil {
							status.Set(a.words("Could not save project", "无法保存项目"))
							return
						}
						items := slices.DeleteFunc(slices.Clone(a.projects.Peek()), func(old workspace.Project) bool { return old.ID == saved.ID })
						a.projects.Set(append(items, saved))
						editor.Set(nil)
					})
			})
		})
	})
}

func (a *app) projectFiles(project string, status *ui.Signal[string]) {
	files := ui.NewSignalFunc[[]storage.ProjectFile](nil, nil)
	refresh := func() {
		runJob(a, status, func(ctx context.Context) ([]storage.ProjectFile, error) {
			return a.store.ProjectFiles(ctx, project)
		}, func(all []storage.ProjectFile, err error) {
			if err == nil {
				files.Set(all)
			}
		})
	}
	refresh()
	ui.ScrollView().Style(s.MaxHeight(165), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.For(files, func(file storage.ProjectFile) int64 { return file.ID }, func(file storage.ProjectFile) {
				settingsRow(file.Name, func() {
					ui.Button(a.words("Remove", "移除")).Style(quiet).OnClick(func() {
						a.write(status, a.words("Could not remove file", "无法移除文件"), func(ctx context.Context) error {
							return a.store.DeleteProjectFile(ctx, project, file.ID)
						}, refresh)
					})
				})
			})
		})
	})
	ui.Button(a.words("Add project documents", "添加项目资料")).OnClick(func() {
		parent, post := a.main, a.mainContext.Post
		title := a.words("Add project documents", "添加项目资料")
		a.workers.Go(func() {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Multiple: true})
			if err == nil && len(paths) > 0 {
				var attachments []workspace.Attachment
				attachments, err = readFiles(a.ctx, nil, paths, true)
				if err == nil {
					err = a.store.SaveProjectFiles(a.ctx, project, attachments)
				}
			}
			post(func() {
				if err != nil {
					status.Set(a.words("Could not add project documents", "无法添加项目资料"))
				} else {
					refresh()
				}
			})
		})
	})
}

func (a *app) toolsPage() {
	config := a.toolConfig.Peek()
	engines := []string{"off", "tavily", "brave", "exa", "perplexity", "searxng"}
	choices := []string{a.words("Off", "关闭"), "Tavily", "Brave", "Exa", "Perplexity", "SearXNG"}
	search := ui.NewSignal(choices[max(0, slices.Index(engines, config.Search))])
	endpoint, key := ui.NewSignal(config.SearchEndpoint), ui.NewSignal("")
	servers := ui.NewSignalFunc(config.Servers, nil)
	// Pending secrets are scoped to the editor until the page is saved.
	changes := make(map[string]string)
	editor := ui.NewSignal[*tools.Server](nil)
	current := func() string { return engines[max(0, slices.Index(choices, search.Get()))] }
	settingsRow(a.words("Web search", "网页搜索"), func() { ui.Select(search, choices).Label(a.words("Web search", "网页搜索")) })
	ui.Show(func() bool { return current() == "searxng" }, func() {
		inputField(a.words("SearXNG URL", "SearXNG 地址"), "https://search.example.com", endpoint)
	})
	ui.Show(func() bool { return current() != "off" && current() != "searxng" }, func() {
		inputField(a.words("Search API key", "搜索 API 密钥"), a.words("Stored in system credentials", "保存在系统凭据中"), key).Password(true)
	})
	ui.Text(a.words("MCP servers", "MCP 服务")).Style(s.FontWeight(s.Semibold), s.Padding(8, 0, 0))
	ui.For(servers, func(server tools.Server) string { return server.ID }, func(server tools.Server) {
		settingsRow(server.Name, func() {
			address := server.Program
			if server.Endpoint != "" {
				address = server.Endpoint
			}
			ui.Text(address).Style(s.TextColor(muted), s.MaxWidth(240), s.NoWrap(true)).TooltipTruncated()
			ui.Button(a.words("Edit", "编辑")).Style(quiet).OnClick(func() { editor.Set(&server) })
			ui.Button(a.words("Remove", "移除")).Style(quiet).OnClick(func() {
				servers.Set(slices.DeleteFunc(slices.Clone(servers.Peek()), func(item tools.Server) bool { return item.ID == server.ID }))
			})
		})
	})
	ui.Button(a.words("Add MCP server", "添加 MCP 服务")).OnClick(func() { editor.Set(&tools.Server{}) })
	ui.DialogFor(editor, func(original *tools.Server, panel ui.Element) {
		panel.Label(a.words("MCP server", "MCP 服务")).Style(s.Width(500), s.Gap(8))
		name, program, status := ui.NewSignal(original.Name), ui.NewSignal(original.Program), ui.NewSignal("")
		mode := "stdio"
		if original.Endpoint != "" {
			mode = "Streamable HTTP"
		}
		transport := ui.NewSignal(mode)
		remote := ui.NewSignal(original.Endpoint)
		token := ui.NewSignal("")
		removeToken := ui.NewSignal(false)
		initialArgs := "[]"
		if len(original.Args) > 0 {
			if raw, err := json.MarshalIndent(original.Args, "", "  "); err == nil {
				initialArgs = string(raw)
			}
		}
		args := ui.NewSignal(initialArgs)
		inputField(a.words("Name", "名称"), "", name).Focus()
		settingsRow(a.words("Transport", "传输方式"), func() {
			ui.Select(transport, []string{"stdio", "Streamable HTTP"}).Label(a.words("Transport", "传输方式"))
		})
		ui.Show(func() bool { return transport.Get() == "stdio" }, func() {
			inputField(a.words("Program", "程序"), "/path/to/mcp-server", program)
			textField(a.words("Arguments (JSON array)", "参数（JSON 数组）"), args, 2, 6)
		}, func() {
			inputField(a.words("MCP endpoint", "MCP 地址"), "https://example.com/mcp", remote)
			inputField(a.words("Bearer token", "Bearer 令牌"), a.words("Optional · stored in system credentials", "可选，保存在系统凭据中"), token).Password(true)
			if original.Endpoint != "" {
				ui.Checkbox(removeToken, a.words("Remove saved token", "移除已保存的令牌"))
			}
		})
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
		ui.Row().Style(s.Justify(s.End), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).OnClick(func() {
				entry := *original
				entry.Name = strings.TrimSpace(name.Peek())
				if transport.Peek() == "stdio" {
					entry.Endpoint = ""
					entry.Program = strings.TrimSpace(program.Peek())
					var values []string
					if json.Unmarshal([]byte(args.Peek()), &values) != nil || len(values) > 64 {
						status.Set(a.words("Enter a JSON array of arguments", "请输入程序参数的 JSON 数组"))
						return
					}
					entry.Args = values
				} else {
					entry.Program, entry.Args = "", nil
					entry.Endpoint = strings.TrimSpace(remote.Peek())
				}
				oldID := entry.ID
				if entry.ID == "" || entry.Program != original.Program || entry.Endpoint != original.Endpoint || !slices.Equal(entry.Args, original.Args) {
					entry.ID = rand.Text()
				}
				if err := (tools.Config{Servers: []tools.Server{entry}}).Validate(); err != nil {
					status.Set(a.words("Check the name and program or HTTP(S) endpoint", "请检查名称和程序或 HTTP(S) 地址"))
					return
				}
				if entry.Endpoint != "" {
					if removeToken.Peek() {
						changes[mcpAccount(entry)] = ""
					} else if value := strings.TrimSpace(token.Peek()); value != "" {
						if strings.ContainsAny(value, "\r\n") {
							status.Set(a.words("Invalid token", "令牌格式无效"))
							return
						}
						changes[mcpAccount(entry)] = value
					}
				}
				entries := slices.DeleteFunc(slices.Clone(servers.Peek()), func(item tools.Server) bool { return item.ID == oldID })
				servers.Set(append(entries, entry))
				editor.Set(nil)
			})
		})
	})
	ui.PrimaryButton(a.words("Save", "保存")).Style(s.AlignSelf(s.Start)).OnClick(func() {
		cfg := tools.Config{Search: current(), SearchEndpoint: strings.TrimSpace(endpoint.Peek()), Servers: servers.Peek()}
		if err := cfg.Validate(); err != nil {
			a.notice.Set(a.words("Check the search URL and MCP servers", "请检查搜索地址和 MCP 服务"))
			return
		}
		data, err := json.Marshal(cfg)
		if err != nil {
			return
		}
		secret := strings.TrimSpace(key.Peek())
		tokens := make(map[string]string)
		for _, server := range cfg.Servers {
			if server.Endpoint != "" {
				account := mcpAccount(server)
				if value, changed := changes[account]; changed {
					tokens[account] = value
				}
			}
		}
		previous := a.toolConfig.Peek()
		a.write(a.notice, a.words("Could not save tools", "无法保存工具配置"), func(ctx context.Context) error {
			for account, value := range tokens {
				if value == "" {
					if err := a.secrets.Delete(account); err != nil && !errors.Is(err, credentials.ErrNotFound) {
						return err
					}
				} else if err := a.secrets.Set(account, value); err != nil {
					return err
				}
			}
			if cfg.SearchEnabled() && cfg.Search != "searxng" && secret != "" {
				if err := a.secrets.Set("search/"+cfg.Search, secret); err != nil {
					return err
				}
			}
			return a.store.SetSetting(ctx, "tools", string(data))
		}, func() {
			a.toolConfig.Set(cfg)
			key.Set("")
			for account, value := range tokens {
				if changes[account] == value {
					delete(changes, account)
				}
			}
			a.notice.Set("")
			for _, old := range previous.Servers {
				if old.Endpoint != "" && !slices.ContainsFunc(cfg.Servers, func(server tools.Server) bool { return server.ID == old.ID && server.Endpoint == old.Endpoint }) {
					a.write(a.notice, a.words("Saved settings. Could not remove an old MCP token.", "设置已保存，旧 MCP 令牌移除失败。"), func(context.Context) error {
						err := a.secrets.Delete(mcpAccount(old))
						if errors.Is(err, credentials.ErrNotFound) {
							return nil
						}
						return err
					}, nil)
				}
			}
		})
	})
}

func mcpAccount(server tools.Server) string {
	return "mcp/" + server.ID + "/" + server.Endpoint
}

func (a *app) generationTools(current *conversation, chat workspace.Chat, destination workspace.Provider) generation.ToolFactory {
	cfg := a.toolConfig.Peek()
	directory := current.directory.Peek()
	program := current.program.Peek()
	sources := []string{}
	if chat.Tools {
		sources = selectedToolSources(cfg, chat.Assistant.Tools)
	}
	var skills []workspace.Skill
	for _, skill := range a.skills.Peek() {
		if slices.Contains(chat.Assistant.Skills, skill.ID) {
			skills = append(skills, skill)
		}
	}
	if len(sources) == 0 && directory == "" && len(skills) == 0 {
		return nil
	}
	approve := a.approver(current, destination)
	return func(ctx context.Context) (generation.Tools, error) {
		key := ""
		if cfg.SearchEnabled() && slices.Contains(sources, "search") && cfg.Search != "searxng" {
			var err error
			key, err = a.secrets.Get("search/" + cfg.Search)
			if errors.Is(err, credentials.ErrNotFound) {
				return nil, errors.New("web search requires an API key")
			}
			if err != nil {
				return nil, err
			}
		}
		sessionConfig := cfg
		sessionConfig.Servers = slices.Clone(cfg.Servers)
		for i, server := range sessionConfig.Servers {
			if server.Endpoint == "" || !slices.Contains(sources, server.ID) {
				continue
			}
			token, err := a.secrets.Get(mcpAccount(server))
			if err != nil && !errors.Is(err, credentials.ErrNotFound) {
				return nil, errors.New("cannot read MCP credential")
			}
			sessionConfig.Servers[i].Bearer = token
		}
		session, err := tools.Open(ctx, sessionConfig, key, sources)
		if err != nil {
			return nil, err
		}
		session.ReviewMCP(approve)
		if err := session.EnableSkills(skills, a.store.SkillBody); err != nil {
			session.Close()
			return nil, err
		}
		if err := session.EnableWebReading(approve); err != nil {
			session.Close()
			return nil, err
		}
		if directory != "" {
			if err := session.EnableAgent(directory, approve); err != nil {
				session.Close()
				return nil, err
			}
			if program != "" {
				if err := session.EnableProgram(program); err != nil {
					session.Close()
					return nil, err
				}
			}
		}
		return session, nil
	}
}

func selectedToolSources(cfg tools.Config, selected []string) []string {
	available := make([]string, 0, len(cfg.Servers)+1)
	if cfg.SearchEnabled() {
		available = append(available, "search")
	}
	for _, server := range cfg.Servers {
		available = append(available, server.ID)
	}
	chosen := make(map[string]bool, len(selected))
	for _, id := range selected {
		chosen[id] = true
	}
	result := make([]string, 0, len(available))
	for _, id := range available {
		if chosen[id] {
			result = append(result, id)
		}
	}
	return result
}

func (a *app) dataPage() {
	settingsRow(a.words("Conversation text", "对话正文"), func() {
		ui.Button(a.words("Import JSON…", "导入 JSON…")).OnClick(a.importTranscript)
	})
	ui.Text(a.words("ChatQuay or Chatbox session JSON. Each topic opens as a new chat with user and assistant text.",
		"支持 ChatQuay 或 Chatbox 会话 JSON。每个话题新建一条对话，导入用户和助手正文。")).Style(s.TextColor(muted), s.Width(s.Fill))
	settingsRow(a.words("Workspace backup", "工作区备份"), func() {
		ui.Button(a.words("Save backup…", "保存备份…")).OnClick(func() {
			a.saveFile(a.main, a.words("Save backup", "保存备份"), "chatquay-backup.sqlite", "sqlite", a.notice, a.store.Backup)
		})
	})
	settingsRow(a.words("Restore to a new workspace", "恢复到新工作区"), func() {
		ui.Button(a.words("Restore…", "恢复…")).OnClick(a.restore)
	})
	ui.Show(func() bool { return a.restored.Get() != "" }, func() { ui.Text(a.restored).Style(s.TextColor(muted)) })
	settingsRow(a.words("Open workspace", "打开工作区"), func() {
		ui.Button(a.words("Choose workspace…", "选择工作区…")).OnClick(a.openWorkspace)
	})
	settingsRow(a.words("Export configuration", "导出配置"), func() {
		ui.Button(a.words("Export…", "导出…")).OnClick(func() {
			a.saveFile(a.main, a.words("Export configuration", "导出配置"), "chatquay-config.json", "json", a.notice, a.exportConfig)
		})
	})
	settingsRow(a.words("Import configuration", "导入配置"), func() {
		ui.Button(a.words("Import…", "导入…")).OnClick(a.importConfigDialog)
	})
	ui.Show(func() bool { return a.imported.Get() != "" }, func() { ui.Text(a.imported).Style(s.TextColor(muted)) })
}

func (a *app) restore() {
	post, parent := a.mainContext.Post, a.main
	title, saveTitle := a.words("Choose backup", "选择备份"), a.words("Restore workspace", "恢复工作区")
	a.workers.Go(func() {
		sources, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title})
		if err == nil && len(sources) == 0 {
			return
		}
		var destination string
		if err == nil {
			destination, err = mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: parent, Title: saveTitle, DefaultPath: "chatquay-restored.sqlite"})
		}
		if err == nil && destination == "" {
			return
		}
		if err == nil {
			err = storage.Restore(a.ctx, sources[0], destination)
		}
		post(func() {
			if err != nil {
				a.notice.Set(a.words("Could not restore workspace", "无法恢复工作区"))
				return
			}
			a.notice.Set("")
			a.restored.Set(filepath.Base(destination))
		})
	})
}

func (a *app) openWorkspace() {
	post, parent := a.mainContext.Post, a.main
	title := a.words("Choose workspace", "选择工作区")
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title})
		if err == nil && len(paths) == 0 {
			return
		}
		if err == nil {
			err = storage.Validate(a.ctx, paths[0])
		}
		post(func() {
			if err != nil {
				a.notice.Set(a.words("Could not open this workspace", "无法打开此工作区"))
				return
			}
			mygo.App.Relaunch("--workspace", paths[0])
		})
	})
}

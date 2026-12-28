package desktop

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type preferencesPage struct {
	// key identifies the page. A blank key starts a navigation group.
	key string
	// en names the page or group in English.
	en string
	// zh names the page or group in Simplified Chinese.
	zh string
	// icon appears next to selectable pages.
	icon *ui.SVG
}

var settingsPages = []preferencesPage{
	{"", "General", "通用", nil},
	{"preferences", "Preferences", "偏好", slidersIcon},
	{"reading", "Reading", "阅读", typeIcon},
	{"shortcuts", "Shortcuts", "快捷键", keyboardIcon},
	{"", "Models", "模型", nil},
	{"providers", "Providers", "服务商", plugIcon},
	{"models", "Default models", "默认模型", modelIcon},
	{"usage", "Usage", "用量", usageIcon},
	{"", "Workspace", "工作区", nil},
	{"assistants", "Assistants", "助手", assistantIcon},
	{"projects", "Projects", "项目", folderIcon},
	{"memory", "Memory", "记忆", memoryIcon},
	{"knowledge", "Knowledge", "知识库", promptIcon},
	{"skills", "Skills", "技能", skillIcon},
	{"tools", "Tools", "工具", toolsIcon},
	{"data", "Data", "数据", databaseIcon},
}

func (a *app) settingsView() {
	c := ui.Current()
	width := func() float32 {
		if c.Size().Get().Width < wideWindow {
			return 184 + c.TitleBar().Get().Left/2
		}
		return sidebarWidth
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(width), s.Height(s.Fill), s.Background(sidebar),
			s.BorderWidth(0, 1, 0, 0), s.BorderColor(line)).Children(func() {
			ui.Row().DragWindow().Style(windowBar(func() bool { return true }, false, 14)).Children(func() {
				navButton(a.words("Back to chats", "返回对话"), backIcon, "").Style(s.Width(s.Auto), s.Grow(1)).
					OnClick(func() { a.settings.Set(false) })
			})
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(0, 12, 16), s.Gap(2)).Children(func() {
				for _, page := range settingsPages {
					if page.key == "" {
						ui.Text(a.words(page.en, page.zh)).Style(s.Padding(14, 10, 5), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(muted))
						continue
					}
					active := func() bool { return a.configPage.Get() == page.key }
					navButton(a.words(page.en, page.zh), page.icon, "").AccessSelected(active).
						Style(s.When(active, s.Background(selected), s.FontWeight(s.Medium), s.Hover(s.Background(selected)))).
						OnClick(func() { a.configPage.Set(page.key); a.notice.Set("") })
				}
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
			ui.Row().DragWindow().Style(windowBar(nil, true, 16), s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).
				Children(func() {
					ui.Text(a.words("Settings", "设置")).Style(s.FontWeight(s.Semibold))
				})
			ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Align(s.Center)).Children(func() {
					ui.Column().Style(contentWidth, s.Gap(16)).Children(func() {
						ui.Text(func() string {
							key := a.configPage.Get()
							for _, p := range settingsPages {
								if p.key == key {
									return a.words(p.en, p.zh)
								}
							}
							return ""
						}).Role(ui.RoleHeading).Level(1).Style(s.FontSize(24), s.LetterSpacing(-0.6), s.FontWeight(s.Semibold), s.Margin(0, 0, 8))
						ui.Show(func() bool { return a.notice.Get() != "" }, func() {
							ui.Text(a.notice).Style(s.TextColor(danger))
						})
						ui.Dynamic(func() {
							switch a.configPage.Get() {
							case "providers":
								a.providersPage()
							case "models":
								a.defaultModelsPage()
							case "assistants":
								a.assistantsPage()
							case "projects":
								a.projectsPage()
							case "memory":
								a.memoryPage()
							case "knowledge":
								a.knowledgePage()
							case "skills":
								a.skillsPage()
							case "shortcuts":
								a.shortcutsPage()
							case "reading":
								a.readingPage()
							case "usage":
								a.usagePage()
							case "tools":
								a.toolsPage()
							case "preferences":
								a.preferencesPage()
							case "data":
								a.dataPage()
							}
						})
					})
				})
			})
		})
	})
}

func settingsRow(label string, contents func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(0, 0, 10),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
		ui.Text(label).Style(s.Grow(1), s.MinWidth(120))
		contents()
	})
}

func inputField(label, placeholder string, value *ui.Signal[string]) *ui.TextInputElement {
	var field *ui.TextInputElement
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium))
		field = ui.TextInput(value).Placeholder(placeholder)
		field.Label(label).Style(s.Width(s.Fill), s.Background(canvas), s.Hover(s.BorderColor(muted)), feedback)
	})
	return field
}

func textField(label string, value *ui.Signal[string], minLines, maxLines int) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium))
		ui.TextArea(value).Lines(minLines, maxLines).Label(label).Style(s.Width(s.Fill), s.MinHeight(0), s.Background(canvas), s.Hover(s.BorderColor(muted)), feedback)
	})
}

func (a *app) memoryPage() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.TextArea(a.memory).Lines(8, 20).Label(a.words("Memory", "记忆")).Style(s.Width(s.Fill))
		ui.PrimaryButton(a.words("Save", "保存")).Style(s.AlignSelf(s.Start)).OnClick(func() {
			memory := a.memory.Peek()
			a.write(a.notice, a.words("Could not save memory", "无法保存记忆"), func(ctx context.Context) error {
				return a.store.SetSetting(ctx, "memory", memory)
			}, func() { a.notice.Set("") })
		})
	})
}

func (a *app) providersPage() {
	editor := ui.NewSignal[*workspace.Provider](nil)
	ui.PrimaryButton(a.words("Add provider", "添加服务商")).Style(filledButton, s.AlignSelf(s.Start)).
		OnClick(func() { editor.Set(&workspace.Provider{API: workspace.ChatCompletions}) })
	ui.For(a.providers, func(p workspace.Provider) string { return p.ID }, func(p workspace.Provider) {
		settingsRow(p.Name, func() {
			ui.Text(string(p.API)).Style(s.TextColor(muted))
			ui.Button(a.words("Edit", "编辑")).Style(quiet).OnClick(func() { editor.Set(&p) })
		})
	})
	ui.DialogFor(editor, func(p *workspace.Provider, panel ui.Element) {
		a.providerForm(panel, *p, func() { editor.Set(nil) })
	})
}

func advancedJSON(value any) string {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil || string(raw) == "null" || string(raw) == "{}" {
		return ""
	}
	return string(raw)
}

func parseObject[T any](text string) (T, error) {
	var value T
	if strings.TrimSpace(text) == "" {
		return value, nil
	}
	err := json.Unmarshal([]byte(text), &value)
	return value, err
}

var providerPresets = []workspace.Provider{
	{Name: "OpenAI", API: workspace.Responses, Endpoint: "https://api.openai.com/v1"},
	{Name: "Anthropic", API: workspace.Messages, Endpoint: "https://api.anthropic.com/v1"},
	{Name: "Google Gemini", API: workspace.Gemini, Endpoint: "https://generativelanguage.googleapis.com/v1beta"},
	{Name: "Azure OpenAI", API: workspace.Responses, KeyHeader: "api-key"},
	{Name: "DeepSeek", API: workspace.ChatCompletions, Endpoint: "https://api.deepseek.com"},
	{Name: "OpenRouter", API: workspace.ChatCompletions, Endpoint: "https://openrouter.ai/api/v1"},
	{Name: "Ollama", API: workspace.Ollama, Endpoint: "http://127.0.0.1:11434"},
	{Name: "LM Studio", API: workspace.ChatCompletions, Endpoint: "http://127.0.0.1:1234/v1"},
}

func (a *app) providerForm(panel ui.Element, original workspace.Provider, close func()) {
	title := a.words("Edit provider", "编辑服务商")
	if original.ID == "" {
		title = a.words("Add provider", "添加服务商")
	}
	size := ui.Current().Size()
	short := func() bool { return size.Get().Height < 600 }
	panel.Label(title).Style(popupMotion(), s.Width(560), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(93)), s.Gap(14), s.Radius(14),
		s.When(short, s.Gap(8), s.Padding(12, 16)))
	name := ui.NewSignal(original.Name)
	endpoint := ui.NewSignal(original.Endpoint)
	effort := ui.NewSignal(original.Effort)
	stream := ui.NewSignal(!original.Buffered)
	protocols := []string{"Chat Completions", "Responses", "Anthropic Messages", "Ollama", "Google Gemini"}
	apis := []workspace.API{workspace.ChatCompletions, workspace.Responses, workspace.Messages, workspace.Ollama, workspace.Gemini}
	protocol := ui.NewSignal(protocols[max(0, slices.Index(apis, original.API))])
	key := ui.NewSignal("")
	models := ui.NewSignal(strings.Join(original.Models, "\n"))
	headers, body := ui.NewSignal(advancedJSON(original.Headers)), ui.NewSignal(advancedJSON(original.Body))
	capabilities := ui.NewSignal(advancedJSON(original.Capabilities))
	keyHeader, keyPrefix := ui.NewSignal(original.KeyHeader), ui.NewSignal(original.KeyPrefix)
	advanced := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	status := ui.NewSignal("")
	resultText := ui.NewSignal("")
	var stop context.CancelFunc
	mounted := true
	ui.OnCleanup(func() {
		mounted = false
		if stop != nil {
			stop()
		}
	})
	read := func() (workspace.Provider, error) {
		result := original
		result.Name = strings.TrimSpace(name.Peek())
		result.Endpoint = strings.TrimSpace(endpoint.Peek())
		result.API = apis[max(0, slices.Index(protocols, protocol.Peek()))]
		result.Effort = strings.TrimSpace(effort.Peek())
		result.Buffered = !stream.Peek()
		result.Models = splitModels(models.Peek())
		result.KeyHeader = strings.TrimSpace(keyHeader.Peek())
		result.KeyPrefix = keyPrefix.Peek()
		var err error
		if result.Headers, err = parseObject[map[string]string](headers.Peek()); err != nil {
			return result, err
		}
		if result.Body, err = parseObject[map[string]json.RawMessage](body.Peek()); err != nil {
			return result, err
		}
		if result.Capabilities, err = parseObject[map[string]workspace.ModelCapability](capabilities.Peek()); err != nil {
			return result, err
		}
		return result, provider.ValidateCustomization(result)
	}
	probe := func(test bool) {
		cfg, err := read()
		status.Set("")
		resultText.Set("")
		if err != nil {
			status.Set(a.words("Check the advanced request options", "请检查高级请求选项"))
			return
		}
		if _, err := provider.Endpoint(cfg.Endpoint, cfg.API, false); err != nil {
			status.Set(a.words("Enter a valid HTTP(S) URL", "请输入有效的 HTTP(S) 地址"))
			return
		}
		if test && len(cfg.Models) == 0 {
			status.Set(a.words("Enter or discover a model first", "请先输入或发现模型"))
			return
		}
		entered := strings.TrimSpace(key.Peek())
		busy.Set(true)
		if test {
			resultText.Set(a.words("Testing ", "正在测试 ") + cfg.Models[0] + "…")
		} else {
			resultText.Set(a.words("Discovering models…", "正在发现模型…"))
		}
		ctx, cancel := context.WithTimeout(a.ctx, 25*time.Second)
		stop = cancel
		post := a.mainContext.Post
		a.workers.Go(func() {
			defer cancel()
			ids, err := a.probeProvider(ctx, original, cfg, entered, test)
			post(func() {
				if !mounted {
					return
				}
				stop = nil
				busy.Set(false)
				resultText.Set("")
				latest, parseErr := read()
				if parseErr != nil || !reflect.DeepEqual(latest, cfg) || entered != strings.TrimSpace(key.Peek()) {
					status.Set(a.words("Settings changed. Run the check again.", "配置已更改，请重新检查。"))
					return
				}
				switch {
				case errors.Is(err, errKeyDestination):
					status.Set(a.words("Enter a key for the new endpoint or remove the saved key.", "请为新地址输入密钥或移除已保存的密钥。"))
				case a.providerError(err) != "":
					status.Set(a.providerError(err))
				case err != nil && test:
					status.Set(a.words("Model test failed. Check the URL, key and model ID.", "模型测试失败，请检查地址、密钥和模型 ID。"))
				case err != nil:
					status.Set(a.words("Could not discover models", "无法发现模型"))
				case test:
					resultText.Set(cfg.Models[0] + a.words(" responded", " 已响应"))
				case len(ids) == 0:
					status.Set(a.words("No models found", "未发现模型"))
				default:
					models.Set(strings.Join(splitModels(strings.Join(slices.Concat(cfg.Models, ids), "\n")), "\n"))
					resultText.Set(fmt.Sprintf(a.words("Models found: %d", "发现 %d 个模型"), len(ids)))
				}
			})
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Icon(plugIcon).Style(s.Width(20), s.Height(20))
		ui.Text(title).Role(ui.RoleHeading).Level(2).Style(s.FontSize(18), s.LetterSpacing(-0.4), s.FontWeight(s.Semibold), s.Grow(1))
		if original.ID == "" {
			ui.MenuButton(a.words("Presets", "预设"), func(menu *ui.Menu) {
				for _, preset := range providerPresets {
					menu.Item(preset.Name).OnClick(func() {
						key.Set("")
						name.Set(preset.Name)
						protocol.Set(protocols[slices.Index(apis, preset.API)])
						endpoint.Set(preset.Endpoint)
						keyHeader.Set(preset.KeyHeader)
						keyPrefix.Set("")
						headers.Set("")
						body.Set("")
						models.Set("")
						effort.Set("")
						stream.Set(true)
						capabilities.Set("")
						status.Set("")
						resultText.Set("")
					})
				}
			}).Disabled(busy)
		}
	})
	ui.ScrollView().Style(s.Width(s.Fill), s.Shrink(1), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(3), s.When(short, s.Gap(8))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.End)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					inputField(a.words("Name", "名称"), "", name).Focus()
				})
				ui.Column().Style(s.Width(206), s.Gap(4)).Children(func() {
					label := a.words("Protocol", "协议")
					ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Medium))
					ui.Select(protocol, protocols).Label(label).Style(s.Width(s.Fill), s.Background(canvas))
				})
			})
			inputField(a.words("Base URL", "基础 URL"), "https://api.example.com/v1", endpoint)
			ui.Show(func() bool { return keyHeader.Get() == "api-key" }, func() {
				ui.Text(a.words("For Azure, use https://<resource>.openai.azure.com/openai/v1 and enter deployment names as model IDs.",
					"Azure 地址为 https://<资源名>.openai.azure.com/openai/v1，模型 ID 填部署名称。")).Style(s.Width(s.Fill), s.FontSize(12), s.TextColor(muted))
			})
			inputField(a.words("API key", "API 密钥"), a.words("Optional", "可选"), key).Password(true)
			textField(a.words("Model IDs, one per line", "模型 ID，每行一个"), models, 2, 6)
			ui.Checkbox(stream, a.words("Stream replies", "流式回复"))
			ui.Collapsible(a.words("Advanced request options", "高级请求选项"), advanced, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					inputField(a.words("Reasoning effort", "推理强度"), a.words("Default", "默认"), effort)
					textField(a.words("Model capabilities (JSON)", "模型能力（JSON）"), capabilities, 3, 7)
					ui.Text(`{"model-id": {"context": 128000, "vision": true}}`).Style(s.FontSize(11), s.TextColor(muted))
					textField(a.words("Additional headers (JSON)", "附加请求头（JSON）"), headers, 2, 5)
					ui.Text(`{"X-Title": "ChatQuay"}`).Style(s.FontSize(11), s.TextColor(muted))
					textField(a.words("Additional body fields (JSON)", "附加请求体字段（JSON）"), body, 2, 5)
					ui.Text(`{"enable_thinking": true}`).Style(s.FontSize(11), s.TextColor(muted))
					inputField(a.words("API key header", "API 密钥请求头"), a.words("Automatic", "自动"), keyHeader)
					inputField(a.words("API key prefix", "API 密钥前缀"), a.words("Automatic", "自动"), keyPrefix)
				})
			})
		})
	})
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
	ui.Show(func() bool { return resultText.Get() != "" }, func() { ui.Text(resultText).Style(s.TextColor(muted), s.SingleLine(true)).TooltipTruncated() })
	ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.Padding(14, 0, 0), s.When(short, s.Padding(6, 0, 0)),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(line)).Children(func() {
		ui.Button(a.words("Discover models", "发现模型")).Style(action).Disabled(busy).OnClick(func() { probe(false) })
		ui.Button(a.words("Test model", "测试模型")).Style(quiet).Disabled(busy).
			Tooltip(a.words("Send a short test to the first model. Usage charges may apply.", "向首个模型发送简短测试，可能产生费用。")).
			OnClick(func() { probe(true) })
		if original.ID != "" {
			ui.MenuButton("⋯", func(menu *ui.Menu) {
				menu.Item(a.words("Remove API key", "移除 API 密钥")).OnClick(func() {
					a.write(status, a.words("Could not remove key", "无法移除密钥"), func(context.Context) error {
						err := a.secrets.Delete(original.ID)
						if errors.Is(err, credentials.ErrNotFound) {
							return nil
						}
						return err
					}, func() { key.Set("") })
				})
				menu.Item(a.words("Delete provider", "删除服务商")).OnClick(func() {
					a.confirm(a.words("Delete provider?", "删除服务商？"), original.Name, func() {
						a.write(status, a.words("Could not delete provider", "无法删除服务商"), func(ctx context.Context) error {
							if err := a.secrets.Delete(original.ID); err != nil && !errors.Is(err, credentials.ErrNotFound) {
								return err
							}
							return a.store.DeleteProvider(ctx, original.ID)
						}, func() {
							a.providers.Set(slices.DeleteFunc(slices.Clone(a.providers.Peek()), func(p workspace.Provider) bool { return p.ID == original.ID }))
							close()
						})
					})
				})
			}).Label(a.words("Provider actions", "服务商操作")).Disabled(busy)
		}
		ui.Box().Style(s.Grow(1))
		ui.Button(a.words("Cancel", "取消")).Style(quiet).OnClick(close)
		ui.PrimaryButton(a.words("Save", "保存")).Style(filledButton).Disabled(busy).OnClick(func() {
			cfg, parseErr := read()
			if parseErr != nil || cfg.Name == "" {
				status.Set(a.words("Check the name and advanced JSON", "请检查名称和高级 JSON"))
				return
			}
			if _, err := provider.Endpoint(cfg.Endpoint, cfg.API, false); err != nil {
				status.Set(a.words("Enter a valid HTTP(S) URL", "请输入有效的 HTTP(S) 地址"))
				return
			}
			if slices.ContainsFunc(a.providers.Peek(), func(p workspace.Provider) bool {
				return p.ID != cfg.ID && strings.EqualFold(p.Name, cfg.Name)
			}) {
				status.Set(a.words("Provider name already exists", "服务商名称已存在"))
				return
			}
			secret := strings.TrimSpace(key.Peek())
			busy.Set(true)
			status.Set("")
			runJob(a, status, func(ctx context.Context) (workspace.Provider, error) {
				var previous string
				if cfg.ID != "" && (cfg.Endpoint != original.Endpoint || secret != "") {
					var err error
					previous, err = a.providerSecret(original, original, "")
					if err != nil {
						return cfg, err
					}
					if previous != "" && secret == "" {
						return cfg, errKeyDestination
					}
				}
				if cfg.ID == "" {
					cfg.ID = rand.Text()
				}
				if secret != "" {
					if err := a.secrets.Set(cfg.ID, secret); err != nil {
						return cfg, err
					}
				}
				out, err := a.store.SaveProvider(ctx, cfg)
				if err != nil && secret != "" {
					if previous != "" {
						err = errors.Join(err, a.secrets.Set(cfg.ID, previous))
					} else {
						err = errors.Join(err, a.secrets.Delete(cfg.ID))
					}
				}
				return out, err
			}, func(out workspace.Provider, err error) {
				if err != nil {
					if mounted {
						busy.Set(false)
						status.Set(a.words("Could not save provider or credential", "无法保存服务商或密钥"))
						if errors.Is(err, errKeyDestination) {
							status.Set(a.words("Enter a key for the new endpoint or remove the saved key.", "请为新地址输入密钥或移除已保存的密钥。"))
						}
					}
					return
				}
				items := slices.DeleteFunc(slices.Clone(a.providers.Peek()), func(p workspace.Provider) bool { return p.ID == out.ID })
				a.providers.Set(append(items, out))
				if c := a.active.Peek(); c.chat.Peek().Model.ID == "" && len(out.Models) > 0 {
					chat := c.chat.Peek()
					chat.Model = workspace.Model{ProviderID: out.ID, ID: out.Models[0]}
					a.updateChat(c, chat)
				}
				if mounted {
					close()
				}
			})
		})
	})
}

var errKeyDestination = errors.New("stored key belongs to a different endpoint")

func (a *app) providerError(err error) string {
	if errors.Is(err, context.DeadlineExceeded) {
		return a.words("Provider timed out", "服务商响应超时")
	}
	if errors.Is(err, provider.ErrConnection) {
		return a.words("Cannot connect. Check the address and network.", "连接失败，请检查地址和网络。")
	}
	var code provider.HTTPError
	if !errors.As(err, &code) {
		return ""
	}
	var detail string
	switch {
	case code == 401 || code == 403:
		detail = a.words("Check your API key and access permissions.", "请检查 API 密钥和访问权限。")
	case code == 404:
		detail = a.words("Check the endpoint and model ID.", "请检查服务地址和模型 ID。")
	case code == 429:
		detail = a.words("Check your quota or try again later.", "请检查配额或稍后重试。")
	case code >= 300 && code < 400:
		detail = a.words("Redirect blocked. Enter the final URL.", "已阻止重定向，请填写最终地址。")
	case code >= 500:
		detail = a.words("The service is unavailable. Try again later.", "服务暂时不可用，请稍后重试。")
	default:
		detail = a.words("Check the selected model and request parameters.", "请检查模型和请求参数。")
	}
	return fmt.Sprintf("HTTP %d · %s", code, detail)
}

func (a *app) providerSecret(original, cfg workspace.Provider, entered string) (string, error) {
	if entered != "" || original.ID == "" {
		return entered, nil
	}
	key, err := a.secrets.Get(original.ID)
	if errors.Is(err, credentials.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if key != "" && original.Endpoint != cfg.Endpoint {
		return "", errKeyDestination
	}
	return key, nil
}

func (a *app) probeProvider(ctx context.Context, original, cfg workspace.Provider, entered string, test bool) ([]string, error) {
	secret, err := a.providerSecret(original, cfg, entered)
	if err != nil {
		return nil, err
	}
	if !test {
		return a.client.Models(ctx, cfg, secret)
	}
	input := provider.Input{Model: cfg.Models[0], Assistant: workspace.Assistant{MaxOutput: 64}}
	history := provider.History(cfg.API, []workspace.HistoryMessage{{Role: workspace.User, Text: "Reply with OK."}})
	received := false
	_, err = a.client.Stream(ctx, cfg, secret, input, history, func(delta provider.Delta) error {
		received = received || strings.TrimSpace(delta.Text) != ""
		return nil
	})
	if err == nil && !received {
		return nil, errors.New("model returned no text")
	}
	return nil, err
}

func splitModels(value string) []string {
	var result []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(value, "\n") {
		if model := strings.TrimSpace(line); model != "" && !seen[model] {
			seen[model] = true
			result = append(result, model)
		}
	}
	return result
}

// Watch applies the initial value synchronously. Mounting a form must not
// change system preferences or schedule a write for an existing value.
func watchEdits[T comparable](signal *ui.Signal[T], edited func(T)) {
	initial := true
	ui.Watch(signal.Get, func(value, _ T) {
		if !initial {
			edited(value)
		}
	})
	initial = false
}

func (a *app) preferencesPage() {
	settingsRow(a.words("Theme", "主题"), func() {
		values := []string{"system", "light", "dark"}
		choice := ui.NewSignal(max(0, slices.Index(values, a.theme.Peek())))
		group := ui.Segmented(choice, a.words("System", "系统"), a.words("Light", "浅色"), a.words("Dark", "深色"))
		group.Label(a.words("Theme", "主题")).Style(s.BorderColor(line), s.Radius(8))
		for i := range values {
			group.Choice(i).Style(feedback, s.Padding(5, 10), s.FontSize(13), s.Radius(6), s.TextColor(muted),
				s.Checked(s.TextColor(ink), s.FontWeight(s.Medium)))
		}
		watchEdits(choice, func(i int) { a.setTheme(values[i]) })
	})
	settingsRow(a.words("Language", "语言"), func() {
		values := []string{"English", "简体中文"}
		choices := []string{"en", "zh-Hans"}
		signal := ui.NewSignal(values[max(0, slices.Index(choices, a.language.Peek()))])
		ui.Select(signal, values).Label(a.words("Language", "语言"))
		watchEdits(signal, func(value string) {
			if i := slices.Index(values, value); i >= 0 {
				a.savePreference("language", choices[i])
				a.language.Set(choices[i])
				a.applyLanguage()
			}
		})
	})
	a.desktopPreferences()
	settingsRow(a.words("Send with Enter", "按 Enter 发送"), func() {
		ui.Switch(a.sendWithEnter, "").Label(a.words("Send with Enter", "按 Enter 发送"))
		watchEdits(a.sendWithEnter, func(current bool) {
			value := "shortcut"
			if current {
				value = "enter"
			}
			a.savePreference("send_key", value)
		})
	})
	pasteLabel := a.words("Attach pastes over 16 KiB", "粘贴超过 16 KiB 时转为附件")
	settingsRow(pasteLabel, func() {
		ui.Switch(a.attachPastes, "").Label(pasteLabel)
		watchEdits(a.attachPastes, func(attach bool) {
			mode := "inline"
			if attach {
				mode = "attach"
			}
			a.savePreference("paste_mode", mode)
		})
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(a.words("Quick Chat shortcut", "快捷聊天键"))
		accelerator := a.hotkey.Peek()
		if accelerator == "off" {
			accelerator = ""
		}
		record := ui.NewSignal(accelerator)
		apply := func(accelerator string) {
			accelerator = strings.TrimSpace(accelerator)
			if accelerator != "off" {
				k, err := ui.ParseKeyShortcut(accelerator)
				if err != nil || a.conflict(-1, k, a.shortcuts.Peek()) != nil {
					a.hotkeyError.Set(true)
					return
				}
			}
			if accelerator != "" && a.registerHotkey(accelerator) {
				a.hotkey.Set(accelerator)
				a.savePreference("hotkey", accelerator)
			}
		}
		ui.TextInput(record).Placeholder(a.words("Disabled", "已停用")).Label(a.words("Quick Chat shortcut", "快捷聊天键")).Style(s.Width(s.Fill))
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Button(a.words("Apply", "应用")).OnClick(func() { apply(record.Peek()) })
			ui.Button(a.words("Reset", "重置")).OnClick(func() { record.Set(defaultHotkey); apply(defaultHotkey) })
			ui.Button(a.words("Disable", "停用")).OnClick(func() { apply("off"); record.Set("") })
		})
	})
	ui.Show(a.hotkeyError, func() {
		ui.Text(a.words("Shortcut unavailable. Choose a different combination.", "快捷键不可用。请选择其他组合。")).Style(s.TextColor(danger))
	})
}

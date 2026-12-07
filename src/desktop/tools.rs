use super::*;

impl Desktop {
    pub(super) fn conversation_options(&self) -> &ChatOptions {
        self.selected
            .as_ref()
            .map(|chat| &chat.options)
            .unwrap_or(&self.draft.options)
    }

    pub(super) fn tools_label(&self) -> String {
        let options = self.conversation_options();
        let settings = &self.workspace.settings;
        let mut active = Vec::new();
        if options.search(settings) != WebSearch::Off {
            active.push(self.t("Search", "搜索"));
        }
        if options.mcp(settings).is_some() {
            active.push("MCP");
        }
        if options
            .effort
            .as_ref()
            .is_some_and(|effort| !effort.is_empty())
        {
            active.push(self.t("Reasoning", "推理"));
        }
        if active.is_empty() {
            self.t("Tools", "工具").into()
        } else {
            active.join(" · ")
        }
    }

    fn save_tools(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let Some(Panel::Tools(options)) = self.panel.as_ref() else {
            return;
        };
        let options = options.clone();
        if let Some(chat) = self.selected.as_ref() {
            let id = chat.id.clone();
            let request = Some(id.clone());
            if self.preparing.contains(&request) {
                return;
            }
            self.preparing.insert(request.clone());
            self.close_panel(window, cx);
            self.db(
                window,
                cx,
                move |db| {
                    db.set_chat_options(&id, &options)?;
                    Ok((id, options))
                },
                move |this, result, window, _| {
                    this.preparing.remove(&request);
                    if this.close_when_idle(window) {
                        return;
                    }
                    match result {
                        Ok((id, options)) => {
                            if let Some(chat) = this.selected.as_mut().filter(|chat| chat.id == id)
                            {
                                chat.options = options.clone();
                            }
                            if let Some(chat) =
                                this.workspace.chats.iter_mut().find(|chat| chat.id == id)
                            {
                                chat.options = options;
                            }
                        }
                        Err(error) => this.issue = Some(error.to_string()),
                    }
                },
            );
        } else {
            self.draft.options = options;
            self.draft_changed(window, cx);
            self.close_panel(window, cx);
        }
    }

    pub(super) fn tools_panel(&self, options: &ChatOptions, cx: &mut Context<Self>) -> AnyElement {
        let follow_settings = self.t("Follow settings", "跟随偏好设置");
        let off = self.t("Off", "关闭");
        let provider_default = self.t("Provider default", "服务商默认");
        let mcp_configured = self.workspace.settings.mcp.is_some();
        let assistant = self
            .selected
            .as_ref()
            .map(|chat| chat.assistant.name.as_str())
            .or_else(|| {
                self.workspace
                    .assistants
                    .iter()
                    .find(|assistant| Some(&assistant.id) == self.assistant.as_ref())
                    .map(|assistant| assistant.name.as_str())
            })
            .filter(|name| !name.is_empty());
        vcol()
            .gap_3()
            .when(
                self.selected.is_none() && !self.workspace.assistants.is_empty(),
                |col| {
                    col.child(
                        hrow()
                            .justify_between()
                            .child(div().font_medium().child(self.t("Assistant", "助手")))
                            .child(
                                button(
                                    "assistant",
                                    assistant.unwrap_or(self.t("Default", "默认")).to_owned(),
                                )
                                .on_click(cx.listener(
                                    |this, _, _, cx| {
                                        this.panel = Some(Panel::Assistants);
                                        cx.notify();
                                    },
                                )),
                            ),
                    )
                },
            )
            .when(self.selected.is_some() && assistant.is_some(), |col| {
                col.child(
                    hrow()
                        .justify_between()
                        .child(div().font_medium().child(self.t("Assistant", "助手")))
                        .child(assistant.unwrap().to_owned()),
                )
            })
            .child(
                vcol()
                    .gap_1()
                    .child(div().font_medium().child(self.t("Web search", "联网搜索")))
                    .child(
                        hrow().flex_wrap().gap_1().children(
                            [
                                (None, follow_settings),
                                (Some(WebSearch::Off), off),
                                (Some(WebSearch::Tavily), "Tavily"),
                                (Some(WebSearch::Brave), "Brave"),
                            ]
                            .into_iter()
                            .enumerate()
                            .map(|(i, (value, label))| {
                                button(("search", i), label)
                                    .selected(options.search == value)
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Tools(options)) = &mut this.panel {
                                            options.search = value;
                                            cx.notify();
                                        }
                                    }))
                            }),
                        ),
                    ),
            )
            .child(
                vcol()
                    .gap_1()
                    .child(div().font_medium().child("MCP"))
                    .child(
                        hrow().gap_1().children(
                            [(None, follow_settings), (Some(false), off)]
                                .into_iter()
                                .enumerate()
                                .map(|(i, (enabled, label))| {
                                    button(("mcp", i), label)
                                        .selected(options.mcp == enabled)
                                        .disabled(!mcp_configured && enabled.is_some())
                                        .on_click(cx.listener(move |this, _, _, cx| {
                                            if let Some(Panel::Tools(options)) = &mut this.panel {
                                                options.mcp = enabled;
                                                cx.notify();
                                            }
                                        }))
                                }),
                        ),
                    ),
            )
            .child(
                vcol()
                    .gap_1()
                    .child(
                        div()
                            .font_medium()
                            .child(self.t("Reasoning effort", "推理强度")),
                    )
                    .child(
                        hrow().flex_wrap().gap_1().children(
                            [
                                (None, provider_default),
                                (Some(""), self.t("Automatic", "自动")),
                                (Some("low"), self.t("Low", "低")),
                                (Some("medium"), self.t("Medium", "中")),
                                (Some("high"), self.t("High", "高")),
                            ]
                            .into_iter()
                            .enumerate()
                            .map(|(i, (effort, label))| {
                                button(("effort", i), label)
                                    .selected(options.effort.as_deref() == effort)
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Tools(options)) = &mut this.panel {
                                            options.effort = effort.map(str::to_owned);
                                            cx.notify();
                                        }
                                    }))
                            }),
                        ),
                    ),
            )
            .child(
                hrow().justify_end().child(
                    Button::new("save-tools")
                        .small()
                        .primary()
                        .label(self.t("Save", "保存"))
                        .on_click(cx.listener(|this, _, window, cx| this.save_tools(window, cx))),
                ),
            )
            .into_any_element()
    }

    pub(super) fn reply_parameters(&self, parameters: &ReplyParameters) -> Div {
        let search = match parameters.search {
            WebSearch::Off => self.t("Off", "关闭"),
            WebSearch::Tavily => "Tavily",
            WebSearch::Brave => "Brave",
        };
        vcol()
            .gap_1()
            .text_sm()
            .when(!parameters.effort.is_empty(), |col| {
                col.child(format!(
                    "{} · {}",
                    self.t("Reasoning effort", "推理强度"),
                    parameters.effort,
                ))
            })
            .when_some(parameters.temperature, |col, value| {
                col.child(format!("{} · {value}", self.t("Temperature", "温度"),))
            })
            .when_some(parameters.top_p, |col, value| {
                col.child(format!("Top P · {value}"))
            })
            .when_some(parameters.max_output, |col, value| {
                col.child(format!("{} · {value}", self.t("Max output", "最大输出"),))
            })
            .child(format!("{} · {search}", self.t("Web search", "联网搜索")))
            .when(parameters.mcp, |col| {
                col.child(self.t("MCP enabled", "MCP 已启用"))
            })
    }
}

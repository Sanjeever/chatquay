use super::*;
use chatquay::store::Hit;

pub(in crate::desktop) struct SearchPanel {
    input: Entity<InputState>,
    _subscription: Subscription,
    work: Option<Task<()>>,
    results: Vec<Hit>,
    index: usize,
    scroll: ScrollHandle,
    query: String,
    more: bool,
    commands: bool,
    loading: bool,
}

#[derive(Clone, Copy)]
enum Command {
    New,
    Sidebar,
    Models,
    Assistants,
    Theme,
    Motion,
    Settings,
    Rename,
    Pin,
    Export,
}

enum SearchEntry<'a> {
    Conversation(&'a Hit),
    Command(Command, &'static str),
    More,
}

impl SearchEntry<'_> {
    fn is_command(&self) -> bool {
        matches!(self, Self::Command(..))
    }
}

impl Command {
    fn label(self, zh: bool, pinned: bool, reduced: bool) -> &'static str {
        match self {
            Self::New => tr(zh, "New chat", "新对话"),
            Self::Sidebar => tr(zh, "Toggle sidebar", "切换侧栏"),
            Self::Models => tr(zh, "Choose model", "选择模型"),
            Self::Assistants => tr(zh, "Choose assistant", "选择助手"),
            Self::Theme => tr(zh, "Toggle light and dark", "切换浅色与深色"),
            Self::Motion if reduced => tr(zh, "Enable animations", "启用动画"),
            Self::Motion => tr(zh, "Reduce motion", "减少动态效果"),
            Self::Settings => tr(zh, "Open settings…", "打开设置…"),
            Self::Rename => tr(zh, "Rename conversation…", "重命名对话…"),
            Self::Pin if pinned => tr(zh, "Unpin conversation", "取消置顶"),
            Self::Pin => tr(zh, "Pin conversation", "置顶对话"),
            Self::Export => tr(zh, "Export Markdown…", "导出 Markdown…"),
        }
    }
}

impl Desktop {
    pub(in crate::desktop) fn open_search(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.open_search_panel(true, window, cx);
    }

    pub(in crate::desktop) fn open_conversation_search(
        &mut self,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.open_search_panel(false, window, cx);
    }

    fn open_search_panel(&mut self, commands: bool, window: &mut Window, cx: &mut Context<Self>) {
        if matches!(&self.panel, Some(Panel::Search(search)) if search.commands == commands) {
            self.close_panel(window, cx);
            return;
        }
        if self.panel.as_ref().and_then(Panel::settings_page).is_some() {
            self.leave_settings(window, cx);
        }
        self.remember_panel_focus(window, cx);
        let hint = if commands {
            self.t("Search conversations and commands", "搜索对话和命令")
        } else {
            self.t("Search titles and messages", "搜索标题和消息")
        };
        let input = cx.new(|cx| InputState::new(window, cx).placeholder(hint));
        let subscription = cx.subscribe_in(
            &input,
            window,
            |this, _, event: &InputEvent, window, cx| match event {
                InputEvent::Change => this.search(false, window, cx),
                InputEvent::PressEnter { .. } => this.activate_search(window, cx),
                _ => {}
            },
        );
        input.update(cx, |input, cx| input.focus(window, cx));
        self.panel = Some(Panel::Search(SearchPanel {
            input,
            _subscription: subscription,
            work: None,
            results: recent_hits(&self.workspace.chats, self.zh()),
            index: 0,
            scroll: ScrollHandle::new(),
            query: String::new(),
            more: false,
            commands,
            loading: false,
        }));
        cx.notify();
    }

    fn search(&mut self, more: bool, window: &Window, cx: &mut Context<Self>) {
        let chinese = self.zh();
        let Some(Panel::Search(search)) = &mut self.panel else {
            return;
        };
        let query = search.input.read(cx).value().trim().to_string();
        if !more {
            search.query = query.clone();
            search.results = if query.is_empty() {
                recent_hits(&self.workspace.chats, chinese)
            } else {
                Vec::new()
            };
            search.more = false;
            search.index = 0;
            search.scroll.set_offset(point(px(0.), px(0.)));
        }
        search.work.take();
        search.loading = false;
        let Some(path) = self.path.clone().filter(|_| !query.is_empty()) else {
            cx.notify();
            return;
        };
        let offset = search.results.len();
        search.loading = true;
        search.work = Some(cx.spawn_in(window, async move |view, cx| {
            if !more {
                cx.background_executor()
                    .timer(std::time::Duration::from_millis(120))
                    .await;
            }
            let term = query.clone();
            let result = cx
                .background_spawn(async move { Store::open(&path)?.search(&term, offset) })
                .await;
            view.update_in(cx, |this, _, cx| {
                let Some(Panel::Search(search)) = &mut this.panel else {
                    return;
                };
                if search.query != query {
                    return;
                }
                search.loading = false;
                match result {
                    Ok(mut results) => {
                        search.more = results.len() == 64;
                        search.results.append(&mut results);
                    }
                    Err(error) => this.issue = Some(error.to_string()),
                }
                cx.notify();
            })
            .ok();
        }));
        cx.notify();
    }

    fn commands(&self, query: &str) -> Vec<(Command, &'static str)> {
        let mut commands = vec![
            Command::New,
            Command::Sidebar,
            Command::Models,
            Command::Theme,
            Command::Motion,
            Command::Settings,
        ];
        if self.selected.is_some() {
            commands.extend([Command::Rename, Command::Pin, Command::Export]);
        } else if !self.workspace.assistants.is_empty() {
            commands.push(Command::Assistants);
        }
        let query = query.to_lowercase();
        let pinned = self.selected.as_ref().is_some_and(|chat| chat.pinned);
        commands
            .into_iter()
            .filter_map(|command| {
                let label = command.label(self.zh(), pinned, self.workspace.settings.reduce_motion);
                label
                    .to_lowercase()
                    .contains(&query)
                    .then_some((command, label))
            })
            .collect()
    }

    fn activate_search(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let Some(Panel::Search(search)) = &self.panel else {
            return;
        };
        match self.search_entries(search).get(search.index) {
            Some(SearchEntry::Command(command, _)) => self.command(*command, window, cx),
            Some(SearchEntry::Conversation(hit)) => {
                self.open(Some(hit.chat.clone()), hit.seq, window, cx);
            }
            Some(SearchEntry::More) => self.search(true, window, cx),
            None => {}
        }
    }

    fn search_entries<'a>(&self, search: &'a SearchPanel) -> Vec<SearchEntry<'a>> {
        let commands = if search.commands {
            self.commands(&search.query)
        } else {
            Vec::new()
        }
        .into_iter()
        .map(|(command, label)| SearchEntry::Command(command, label));
        let conversations = search
            .results
            .iter()
            .map(SearchEntry::Conversation)
            .chain(search.more.then_some(SearchEntry::More));
        if search.query.is_empty() {
            conversations.chain(commands).collect()
        } else {
            commands.chain(conversations).collect()
        }
    }

    pub(super) fn render_search(&self, search: &SearchPanel, cx: &Context<Self>) -> AnyElement {
        let theme = cx.theme();
        let entries = self.search_entries(search);
        let total = entries.len();
        vcol()
            .id("search-panel")
            .gap_2()
            .on_key_down(cx.listener(move |this, event: &KeyDownEvent, _, cx| {
                let Some(Panel::Search(search)) = &mut this.panel else {
                    return;
                };
                if total == 0 {
                    return;
                }
                search.index = match event.keystroke.key.as_str() {
                    "up" => search.index.checked_sub(1).unwrap_or(total - 1),
                    "down" => (search.index + 1) % total,
                    _ => return,
                };
                search.scroll.scroll_to_item(search.index);
                cx.stop_propagation();
                cx.notify();
            }))
            .child(Input::new(&search.input).aria_label(self.t("Search", "搜索")))
            .when(search.loading || total == 0, |col| {
                col.child(
                    div()
                        .px_2()
                        .py_2()
                        .text_color(theme.muted_foreground)
                        .child(if search.loading {
                            self.t("Searching…", "正在搜索…")
                        } else if search.query.is_empty() {
                            self.t("No conversations yet", "暂无对话")
                        } else {
                            self.t("No matches", "没有匹配结果")
                        }),
                )
            })
            .child(
                vcol()
                    .id("search-results")
                    .track_scroll(&search.scroll)
                    .overflow_y_scroll()
                    .max_h(rems(23.))
                    .children(entries.iter().enumerate().map(|(ix, entry)| {
                        let selected = search.index == ix;
                        let group_start =
                            ix == 0 || entries[ix - 1].is_command() != entry.is_command();
                        let item = match entry {
                            SearchEntry::Command(command, label) => {
                                let command = *command;
                                option_row(("command", command as usize), *label, selected)
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        this.command(command, window, cx);
                                    }))
                            }
                            SearchEntry::Conversation(hit) => {
                                let chat = hit.chat.clone();
                                let seq = hit.seq;
                                let key = SharedString::from(format!("hit:{chat}:{seq:?}"));
                                let title = hit.title.clone();
                                let excerpt = hit.excerpt.clone();
                                let mut row = Button::new(key)
                                    .small()
                                    .ghost()
                                    .w_full()
                                    .selected(selected)
                                    .accessibility_label(title.clone());
                                if !excerpt.is_empty() {
                                    row = row.large();
                                }
                                row.child(
                                    vcol()
                                        .w_full()
                                        .min_w_0()
                                        .text_left()
                                        .child(div().truncate().child(title))
                                        .when(!excerpt.is_empty(), |col| {
                                            col.child(
                                                div()
                                                    .truncate()
                                                    .text_xs()
                                                    .text_color(theme.muted_foreground)
                                                    .child(excerpt),
                                            )
                                        }),
                                )
                                .on_click(cx.listener(
                                    move |this, _, window, cx| {
                                        this.open(Some(chat.clone()), seq, window, cx);
                                    },
                                ))
                            }
                            SearchEntry::More => option_row(
                                "more-results",
                                self.t("More results", "更多结果"),
                                selected,
                            )
                            .disabled(search.loading)
                            .on_click(
                                cx.listener(|this, _, window, cx| this.search(true, window, cx)),
                            ),
                        };
                        vcol()
                            .when(group_start, |col| {
                                col.child(
                                    div()
                                        .px_2()
                                        .pt_2()
                                        .pb_1()
                                        .text_xs()
                                        .font_medium()
                                        .text_color(theme.muted_foreground)
                                        .child(if entry.is_command() {
                                            self.t("Commands", "命令")
                                        } else if search.query.is_empty() {
                                            self.t("Recent conversations", "最近对话")
                                        } else {
                                            self.t("Conversations and messages", "对话和消息")
                                        }),
                                )
                            })
                            .child(item)
                    })),
            )
            .into_any_element()
    }

    fn command(&mut self, command: Command, window: &mut Window, cx: &mut Context<Self>) {
        self.close_panel(window, cx);
        match command {
            Command::New => self.open(None, None, window, cx),
            Command::Sidebar => self.toggle_sidebar(window, cx),
            Command::Models => self.open_models(window, cx),
            Command::Assistants if self.selected.is_none() => {
                self.show_panel(Panel::Assistants, window, cx)
            }
            Command::Assistants => {}
            Command::Theme => self.toggle_theme(window, cx),
            Command::Motion => {
                let mut settings = self.workspace.settings.clone();
                settings.reduce_motion = !settings.reduce_motion;
                self.update_settings(settings, String::new(), false, window, cx);
            }
            Command::Settings => self.open_settings(window, cx),
            Command::Rename => {
                if let Some(chat) = self.selected.clone() {
                    self.open_rename(chat, window, cx);
                }
            }
            Command::Pin => {
                if let Some(chat) = self.selected.clone() {
                    self.pin(chat, window, cx);
                }
            }
            Command::Export => self.export(window, cx),
        }
        cx.notify();
    }
}

fn recent_hits(chats: &[Chat], chinese: bool) -> Vec<Hit> {
    chats
        .iter()
        .take(12)
        .map(|chat| Hit {
            chat: chat.id.clone(),
            title: if chat.title.is_empty() {
                tr(chinese, "New conversation", "新对话").into()
            } else {
                chat.title.clone()
            },
            seq: None,
            excerpt: String::new(),
        })
        .collect()
}

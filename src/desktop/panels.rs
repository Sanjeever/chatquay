mod settings;

use chatquay::store::{ContextSummary, Hit, PAGE};
use gpui_kit::component::{
    checkbox::Checkbox,
    input::{Input, InputState},
};

use super::projects::{ProjectForm, ProjectView};
use super::*;
use settings::SettingsPage;

pub(super) enum Panel {
    Search(SearchPanel),
    Settings(SettingsPage),
    Models(ModelPicker),
    Tools(ChatOptions),
    Assistants,
    Provider(ProviderForm),
    Assistant(AssistantForm),
    Preferences(PreferencesForm),
    ChatMenu(Chat),
    MessageMenu(Arc<Message>),
    Details(Arc<Message>),
    Rename(Rename),
    Confirm(Confirm),
    ReplaceMessages,
    Projects,
    LoadingProject(Id),
    Project(ProjectView),
    EditProject(ProjectForm),
    MoveToProject(Id),
    SummaryLoading(Id),
    ContextSummary {
        chat: Chat,
        summary: Option<ContextSummary>,
    },
    WorkspaceFiles {
        pending: bool,
        saved: Option<PathBuf>,
    },
}

pub(super) struct SearchPanel {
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

pub(super) struct ModelPicker {
    pub(super) retry: Option<i64>,
    input: Entity<InputState>,
    _subscription: Subscription,
    index: Option<usize>,
    scroll: ScrollHandle,
    manual_provider: Option<Id>,
    saved_filter: SharedString,
}

pub(super) struct ProviderForm {
    provider: Provider,
    fields: Fields,
    operation: Option<ProviderOperation>,
    remove_key: bool,
    in_settings: bool,
}

#[derive(Clone, Copy, PartialEq, Eq)]
enum ProviderOperation {
    Save,
    Discover,
}

pub(super) struct AssistantForm {
    assistant: Assistant,
    fields: Fields,
    pending: bool,
}

pub(super) struct PreferencesForm {
    settings: Settings,
    fields: Fields,
    mcp: bool,
    pending: bool,
}

pub(super) struct Rename {
    chat: Chat,
    input: Entity<InputState>,
    pending: bool,
}

#[derive(Clone)]
pub(super) enum Confirm {
    Chat(Id),
    Truncate(Id, i64),
    Profile(bool, Id),
    Project(Id),
}

struct Fields {
    inputs: Vec<(&'static str, Entity<InputState>)>,
    multiline: Vec<(&'static str, Entity<TextareaState>)>,
}

impl Fields {
    fn new() -> Self {
        Self {
            inputs: Vec::new(),
            multiline: Vec::new(),
        }
    }

    fn input(
        mut self,
        key: &'static str,
        value: impl Into<SharedString>,
        secret: bool,
        window: &mut Window,
        cx: &mut Context<Desktop>,
    ) -> Self {
        let value = value.into();
        let entity = cx.new(|cx| {
            let mut input = InputState::new(window, cx).masked(secret);
            input.set_value(value, window, cx);
            input
        });
        self.inputs.push((key, entity));
        self
    }

    fn multiline(
        mut self,
        key: &'static str,
        value: impl Into<SharedString>,
        window: &mut Window,
        cx: &mut Context<Desktop>,
    ) -> Self {
        let value = value.into();
        let entity = cx.new(|cx| {
            let mut input = TextareaState::new(window, cx).auto_grow(2, 6);
            input.set_value(value, window, cx);
            input
        });
        self.multiline.push((key, entity));
        self
    }

    fn value(&self, key: &str, cx: &App) -> String {
        if let Some((_, input)) = self.inputs.iter().find(|(name, _)| *name == key) {
            return input.read(cx).value().to_string();
        }
        self.area(key).read(cx).value().to_string()
    }

    fn area(&self, key: &str) -> &Entity<TextareaState> {
        &self
            .multiline
            .iter()
            .find(|(name, _)| *name == key)
            .expect("form field")
            .1
    }

    fn field(&self, key: &str, name: &'static str) -> Div {
        let element = if let Some((_, input)) = self.inputs.iter().find(|(id, _)| *id == key) {
            Input::new(input).aria_label(name).into_any_element()
        } else {
            Textarea::new(self.area(key))
                .aria_label(name)
                .into_any_element()
        };
        field(name, element).debug_selector(|| format!("profile-{key}"))
    }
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

impl Command {
    fn label(self, zh: bool, pinned: bool, reduced: bool) -> &'static str {
        match self {
            Self::New => tr(zh, "New conversation", "新对话"),
            Self::Sidebar => tr(zh, "Toggle sidebar", "切换侧栏"),
            Self::Models => tr(zh, "Choose model", "选择模型"),
            Self::Assistants => tr(zh, "Choose assistant", "选择助手"),
            Self::Theme => tr(zh, "Toggle light and dark", "切换浅色与深色"),
            Self::Motion if reduced => tr(zh, "Enable animations", "启用动画"),
            Self::Motion => tr(zh, "Reduce motion", "减少动态效果"),
            Self::Settings => tr(zh, "Open settings", "打开设置"),
            Self::Rename => tr(zh, "Rename conversation", "重命名对话"),
            Self::Pin if pinned => tr(zh, "Unpin conversation", "取消置顶"),
            Self::Pin => tr(zh, "Pin conversation", "置顶对话"),
            Self::Export => tr(zh, "Export Markdown", "导出 Markdown"),
        }
    }
}

impl Desktop {
    pub(super) fn close_panel(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        if let Some(panel) = self.panel.take() {
            self.issue = None;
            if let Some(page) = panel.settings_page() {
                if matches!(
                    panel,
                    Panel::Provider(_) | Panel::Assistant(_) | Panel::Confirm(_)
                ) {
                    self.navigate_settings(page, window, cx);
                } else {
                    self.leave_settings(window, cx);
                }
                return;
            }
            let focus = self.details_return_focus.take();
            if matches!(panel, Panel::Details(_))
                && let Some(focus) = focus
            {
                focus.focus(window, cx);
            } else {
                self.composer
                    .update(cx, |input, cx| input.focus(window, cx));
            }
            cx.notify();
        }
    }

    pub(super) fn open_search(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.open_search_panel(true, window, cx);
    }

    pub(super) fn open_conversation_search(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.open_search_panel(false, window, cx);
    }

    fn open_search_panel(&mut self, commands: bool, window: &mut Window, cx: &mut Context<Self>) {
        if matches!(&self.panel, Some(Panel::Search(search)) if search.commands == commands) {
            self.close_panel(window, cx);
            return;
        }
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
            results: if commands {
                Vec::new()
            } else {
                recent_hits(&self.workspace.chats, self.zh())
            },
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
            search.results = if query.is_empty() && !search.commands {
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
            Command::Assistants,
            Command::Theme,
            Command::Motion,
            Command::Settings,
        ];
        if self.selected.is_some() {
            commands.extend([Command::Rename, Command::Pin, Command::Export]);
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
        let commands = if search.commands {
            self.commands(&search.query)
        } else {
            Vec::new()
        };
        if let Some(&(command, _)) = commands.get(search.index) {
            self.command(command, window, cx);
        } else if let Some(hit) = search
            .results
            .get(search.index.saturating_sub(commands.len()))
        {
            self.open(Some(hit.chat.clone()), hit.seq, window, cx);
        } else if search.more {
            self.search(true, window, cx);
        }
    }

    fn command(&mut self, command: Command, window: &mut Window, cx: &mut Context<Self>) {
        self.close_panel(window, cx);
        match command {
            Command::New => self.open(None, None, window, cx),
            Command::Sidebar => self.toggle_sidebar(window, cx),
            Command::Models => self.open_models(window, cx),
            Command::Assistants if self.selected.is_none() => self.panel = Some(Panel::Assistants),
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

    pub(super) fn open_models(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        if self.path.is_none() || self.draft_reading || self.preparing.contains(&self.chat_request)
        {
            return;
        }
        if matches!(self.panel, Some(Panel::Models(_))) {
            self.close_panel(window, cx);
        } else if self.workspace.providers.is_empty() {
            self.open_provider(None, window, cx);
        } else {
            self.open_model_picker(None, window, cx);
        }
    }

    fn open_model_picker(
        &mut self,
        retry: Option<i64>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let hint = self.t("Filter models", "筛选模型");
        let input = cx.new(|cx| InputState::new(window, cx).placeholder(hint));
        let subscription =
            cx.subscribe_in(&input, window, |this, _, event: &InputEvent, window, cx| {
                let Some(Panel::Models(picker)) = &mut this.panel else {
                    return;
                };
                match event {
                    InputEvent::Change => {
                        picker.index = Some(0);
                        picker.scroll.set_offset(point(px(0.), px(0.)));
                        cx.notify();
                    }
                    InputEvent::PressEnter { .. } => {
                        if picker.manual_provider.is_some() {
                            this.use_manual_model(window, cx);
                            return;
                        }
                        let term = picker.input.read(cx).value();
                        let index = picker.index;
                        let models = this.filtered_models(&term);
                        let index = index.or_else(|| this.model_index(&models)).unwrap_or(0);
                        let model = models.into_iter().nth(index).map(|(model, _)| model);
                        if let Some(model) = model {
                            this.choose_model(model, window, cx);
                        }
                    }
                    _ => {}
                }
            });
        input.update(cx, |input, cx| input.focus(window, cx));
        self.panel = Some(Panel::Models(ModelPicker {
            retry,
            input,
            _subscription: subscription,
            index: None,
            scroll: ScrollHandle::new(),
            manual_provider: None,
            saved_filter: SharedString::default(),
        }));
        cx.notify();
    }

    pub(super) fn current_model(&self) -> Option<&Model> {
        self.selected
            .as_ref()
            .map(|chat| &chat.model)
            .or(self.model.as_ref())
    }

    fn filtered_models(&self, term: &str) -> Vec<(Model, &str)> {
        let term = term.trim().to_lowercase();
        self.workspace
            .providers
            .iter()
            .flat_map(|provider| {
                let term = term.as_str();
                let provider_matches =
                    term.is_empty() || provider.name.to_lowercase().contains(term);
                let temporary = self.current_model().filter(|model| {
                    provider.id == model.provider && !provider.models.contains(&model.name)
                });
                provider
                    .models
                    .iter()
                    .chain(temporary.map(|model| &model.name))
                    .filter(move |name| provider_matches || name.to_lowercase().contains(term))
                    .map(|name| {
                        (
                            Model {
                                provider: provider.id.clone(),
                                name: name.clone(),
                            },
                            provider.name.as_str(),
                        )
                    })
            })
            .collect()
    }

    fn model_index(&self, models: &[(Model, &str)]) -> Option<usize> {
        let current = self.current_model()?;
        models.iter().position(|(model, _)| model == current)
    }

    fn set_manual_model(&mut self, manual: bool, window: &mut Window, cx: &mut Context<Self>) {
        let provider = manual
            .then(|| {
                let current = self.current_model().map(|model| &model.provider);
                self.workspace
                    .providers
                    .iter()
                    .find(|provider| Some(&provider.id) == current)
                    .or_else(|| self.workspace.providers.first())
                    .map(|provider| provider.id.clone())
            })
            .flatten();
        let hint = if provider.is_some() {
            self.t("Model ID", "模型 ID")
        } else {
            self.t("Filter models", "筛选模型")
        };
        if let Some(Panel::Models(picker)) = &mut self.panel {
            if manual {
                picker.saved_filter = picker.input.read(cx).value();
            }
            picker.manual_provider = provider;
            picker.index = None;
            picker.input.update(cx, |input, cx| {
                input.set_placeholder(hint, window, cx);
                if !manual {
                    input.set_value(std::mem::take(&mut picker.saved_filter), window, cx);
                }
                input.focus(window, cx);
            });
            cx.notify();
        }
    }

    fn use_manual_model(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let Some(Panel::Models(picker)) = &self.panel else {
            return;
        };
        let value = picker.input.read(cx).value();
        let name = value.trim();
        if let Some(provider) = &picker.manual_provider
            && !name.is_empty()
            && self
                .workspace
                .providers
                .iter()
                .any(|item| &item.id == provider)
        {
            self.choose_model(
                Model {
                    provider: provider.clone(),
                    name: name.into(),
                },
                window,
                cx,
            );
        }
    }

    pub(super) fn open_provider(
        &mut self,
        existing: Option<Provider>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.issue = None;
        let in_settings = self.panel.as_ref().and_then(Panel::settings_page).is_some();
        let provider = existing.unwrap_or_else(|| Provider {
            id: id(),
            name: String::new(),
            api: Api::Chat,
            base_url: String::new(),
            models: Vec::new(),
            effort: String::new(),
        });
        let fields = Fields::new()
            .input("name", provider.name.clone(), false, window, cx)
            .input("base", provider.base_url.clone(), false, window, cx)
            .input("key", "", true, window, cx)
            .input("effort", provider.effort.clone(), false, window, cx)
            .multiline("models", provider.models.join("\n"), window, cx);
        fields.inputs[0]
            .1
            .update(cx, |input, cx| input.focus(window, cx));
        self.panel = Some(Panel::Provider(ProviderForm {
            provider,
            fields,
            operation: None,
            remove_key: false,
            in_settings,
        }));
        cx.notify();
    }

    fn provider_draft(form: &ProviderForm, cx: &App) -> (Provider, String) {
        let mut provider = form.provider.clone();
        provider.name = form.fields.value("name", cx);
        provider.base_url = form.fields.value("base", cx);
        provider.effort = form.fields.value("effort", cx).trim().to_owned();
        provider.models = form
            .fields
            .value("models", cx)
            .lines()
            .map(str::to_owned)
            .collect();
        (provider, form.fields.value("key", cx))
    }

    fn save_provider(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Provider(form)) = &mut self.panel else {
            return;
        };
        if form.operation.is_some() {
            return;
        }
        let (mut provider, key) = Self::provider_draft(form, cx);
        let remove_key = form.remove_key;
        let id = provider.id.clone();
        let select_model = self.chat_request.is_none() && self.model.is_none();
        let editor = form.fields.inputs[0].1.clone();
        form.operation = Some(ProviderOperation::Save);
        self.issue = None;
        self.db(
            window,
            cx,
            move |db| {
                chatquay::protocol::endpoint(&provider.base_url, provider.api, false)?;
                anyhow::ensure!(
                    !provider.name.trim().is_empty()
                        && provider.models.iter().any(|m| !m.trim().is_empty()),
                    "Enter a provider name and at least one model"
                );
                if !key.is_empty() || remove_key {
                    set_secret(&format!("provider:{}", provider.id), &key)?;
                }
                db.save_provider(&mut provider)?;
                Ok((provider, db.workspace()?))
            },
            move |this, result, window, cx| {
                let visible = matches!(&this.panel, Some(Panel::Provider(form)) if form.fields.inputs[0].1 == editor);
                match result {
                    Ok((provider, workspace)) => {
                        this.workspace = workspace;
                        if select_model
                            || this.model.as_ref().is_some_and(|m| {
                                m.provider == id && !provider.models.contains(&m.name)
                            })
                        {
                            this.model = provider.models.first().map(|name| Model {
                                provider: id,
                                name: name.clone(),
                            });
                        }
                        if visible {
                            this.close_panel(window, cx);
                        }
                    }
                    Err(error) => {
                        if let Some(Panel::Provider(form)) = &mut this.panel
                            && visible
                        {
                            form.operation = None;
                            this.issue = Some(error.to_string());
                        }
                    }
                }
            },
        );
    }

    fn discover(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Provider(form)) = &mut self.panel else {
            return;
        };
        if form.operation.is_some() {
            return;
        }
        let (provider, key) = Self::provider_draft(form, cx);
        let remove_key = form.remove_key;
        let editor = form.fields.inputs[0].1.clone();
        form.operation = Some(ProviderOperation::Discover);
        self.issue = None;
        let task = self.runtime.spawn(async move {
            let key = if key.is_empty() && !remove_key {
                let target = format!("provider:{}", provider.id);
                tokio::task::spawn_blocking(move || read_secret(&target)).await??
            } else {
                key
            };
            generation::discover(&provider, &key).await
        });
        cx.spawn_in(window, async move |view, cx| {
            let result = task.await.map_err(anyhow::Error::from).and_then(|r| r);
            view.update_in(cx, |this, window, cx| {
                let Some(Panel::Provider(form)) = &mut this.panel else {
                    return;
                };
                if form.fields.inputs[0].1 != editor {
                    return;
                }
                form.operation = None;
                match result {
                    Ok(models) => {
                        let current = form.fields.value("models", cx);
                        let mut current: Vec<_> = current.lines().map(str::to_owned).collect();
                        for model in models {
                            if !current.contains(&model) {
                                current.push(model);
                            }
                        }
                        form.fields.area("models").update(cx, |input, cx| {
                            input.set_value(current.join("\n"), window, cx)
                        });
                    }
                    Err(error) => this.issue = Some(error.to_string()),
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
        cx.notify();
    }

    fn open_assistant(
        &mut self,
        existing: Option<Assistant>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.issue = None;
        let assistant = existing.unwrap_or_else(|| Assistant {
            id: id(),
            ..Default::default()
        });
        let fields = Fields::new()
            .input("name", assistant.name.clone(), false, window, cx)
            .multiline("prompt", assistant.prompt.clone(), window, cx)
            .input(
                "temperature",
                numeric(assistant.temperature),
                false,
                window,
                cx,
            )
            .input("top_p", numeric(assistant.top_p), false, window, cx)
            .input("output", numeric(assistant.max_output), false, window, cx)
            .input(
                "context",
                numeric(assistant.context_limit),
                false,
                window,
                cx,
            );
        fields.inputs[0]
            .1
            .update(cx, |input, cx| input.focus(window, cx));
        self.panel = Some(Panel::Assistant(AssistantForm {
            assistant,
            fields,
            pending: false,
        }));
        cx.notify();
    }

    fn save_assistant(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Assistant(form)) = &mut self.panel else {
            return;
        };
        let result = (|| {
            let mut assistant = form.assistant.clone();
            assistant.name = form.fields.value("name", cx).trim().to_owned();
            assistant.prompt = form.fields.value("prompt", cx);
            assistant.temperature = parse_number(&form.fields.value("temperature", cx))?;
            assistant.top_p = parse_number(&form.fields.value("top_p", cx))?;
            assistant.max_output = parse_number(&form.fields.value("output", cx))?;
            assistant.context_limit = parse_number(&form.fields.value("context", cx))?;
            Ok::<_, anyhow::Error>(assistant)
        })();
        let assistant = match result {
            Ok(value) => value,
            Err(error) => {
                self.issue = Some(error.to_string());
                cx.notify();
                return;
            }
        };
        form.pending = true;
        let id = assistant.id.clone();
        self.issue = None;
        self.db(
            window,
            cx,
            move |db| db.save_assistant(&assistant),
            move |this, result, window, cx| {
                let visible =
                    matches!(&this.panel, Some(Panel::Assistant(form)) if form.assistant.id == id);
                match result {
                    Ok(()) => {
                        if visible {
                            this.navigate_settings(SettingsPage::Assistants, window, cx);
                        }
                        this.refresh(window, cx);
                    }
                    Err(error) => {
                        if let Some(Panel::Assistant(form)) = &mut this.panel
                            && visible
                        {
                            form.pending = false;
                            this.issue = Some(error.to_string());
                        }
                    }
                }
            },
        );
        cx.notify();
    }

    fn open_preferences(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.issue = None;
        let settings = self.workspace.settings.clone();
        let fields = Fields::new()
            .input("key", "", true, window, cx)
            .input(
                "program",
                settings
                    .mcp
                    .as_ref()
                    .map(|m| m.program.to_string_lossy().into_owned())
                    .unwrap_or_default(),
                false,
                window,
                cx,
            )
            .multiline(
                "args",
                settings
                    .mcp
                    .as_ref()
                    .map(|m| m.args.join("\n"))
                    .unwrap_or_default(),
                window,
                cx,
            );
        let mcp = settings.mcp.is_some();
        self.panel = Some(Panel::Preferences(PreferencesForm {
            settings,
            fields,
            mcp,
            pending: false,
        }));
        cx.notify();
    }

    fn save_preferences(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Preferences(form)) = &mut self.panel else {
            return;
        };
        let program = form.fields.value("program", cx);
        if form.mcp && program.trim().is_empty() {
            self.issue = Some("Enter the MCP executable".into());
            cx.notify();
            return;
        }
        let mut settings = form.settings.clone();
        settings.mcp = form.mcp.then(|| McpConfig {
            program: PathBuf::from(program.trim()),
            args: form
                .fields
                .value("args", cx)
                .lines()
                .map(str::to_owned)
                .collect(),
        });
        let key = form.fields.value("key", cx);
        form.pending = true;
        self.update_settings(settings, key, true, window, cx);
    }

    fn update_settings(
        &mut self,
        mut settings: Settings,
        key: String,
        close: bool,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        self.issue = None;
        self.db(
            window,
            cx,
            move |db| {
                if let Some(target) = settings.search.credential().filter(|_| !key.is_empty()) {
                    set_secret(target, &key)?;
                }
                let current = db.settings()?;
                settings.last_model = current.last_model;
                settings.last_assistant = current.last_assistant;
                db.save_settings(&settings)?;
                Ok(settings)
            },
            move |this, result, window, cx| match result {
                Ok(settings) => {
                    this.workspace.settings = settings;
                    this.apply_preferences(window, cx);
                    if close && matches!(this.panel, Some(Panel::Preferences(_))) {
                        this.open_preferences(window, cx);
                    }
                }
                Err(error) => {
                    if let Some(Panel::Preferences(form)) = &mut this.panel {
                        form.pending = false;
                    }
                    this.issue = Some(error.to_string());
                }
            },
        );
    }

    pub(super) fn toggle_theme(&mut self, window: &Window, cx: &mut Context<Self>) {
        let mut settings = self.workspace.settings.clone();
        settings.theme = if cx.theme().is_dark() {
            Theme::Light
        } else {
            Theme::Dark
        };
        self.update_settings(settings, String::new(), false, window, cx);
    }

    fn open_rename(&mut self, chat: Chat, window: &mut Window, cx: &mut Context<Self>) {
        self.issue = None;
        let input = cx.new(|cx| {
            let mut input = InputState::new(window, cx);
            input.set_value(chat.title.clone(), window, cx);
            input.focus(window, cx);
            input
        });
        self.panel = Some(Panel::Rename(Rename {
            chat,
            input,
            pending: false,
        }));
        cx.notify();
    }

    fn rename(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Rename(form)) = &mut self.panel else {
            return;
        };
        let id = form.chat.id.clone();
        let title = form.input.read(cx).value().trim().to_owned();
        if let Some(cancel) = self.title_jobs.remove(&id) {
            cancel.cancel();
        }
        form.pending = true;
        let edit_id = id.clone();
        self.db(
            window,
            cx,
            move |db| {
                db.rename(&edit_id, &title)?;
                Ok(title)
            },
            move |this, result, window, cx| match result {
                Ok(title) => {
                    if let Some(chat) = &mut this.selected
                        && chat.id == id
                    {
                        chat.title = title;
                    }
                    this.close_panel(window, cx);
                    this.refresh(window, cx);
                }
                Err(error) => {
                    if let Some(Panel::Rename(form)) = &mut this.panel {
                        form.pending = false;
                    }
                    this.issue = Some(error.to_string());
                }
            },
        );
    }

    fn preview_title(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(Panel::Rename(form)) = &mut self.panel else {
            return;
        };
        let chat = form.chat.clone();
        let id = chat.id.clone();
        form.pending = true;
        let fetch = id.clone();
        self.db(
            window,
            cx,
            move |db| {
                let question = db
                    .page(&fetch, 0, true, 1)?
                    .first()
                    .map(Message::text)
                    .unwrap_or_default();
                let reply = db
                    .page(&fetch, i64::MAX, false, PAGE)?
                    .iter()
                    .rev()
                    .find(|message| message.role == Role::Assistant)
                    .map(Message::text)
                    .unwrap_or_default();
                Ok((question, reply))
            },
            move |this, result, window, cx| match result {
                Ok((question, reply)) => this.request_title(
                    chat,
                    question,
                    reply,
                    window,
                    cx,
                    move |this, result, window, cx| {
                        let Some(Panel::Rename(form)) = &mut this.panel else {
                            return;
                        };
                        if form.chat.id != id {
                            return;
                        }
                        form.pending = false;
                        match result {
                            Ok(title) => form
                                .input
                                .update(cx, |input, cx| input.set_value(title, window, cx)),
                            Err(error) => this.issue = Some(error.to_string()),
                        }
                    },
                ),
                Err(error) => {
                    if let Some(Panel::Rename(form)) = &mut this.panel {
                        form.pending = false;
                    }
                    this.issue = Some(error.to_string());
                }
            },
        );
    }

    fn pin(&mut self, chat: Chat, window: &Window, cx: &mut Context<Self>) {
        let id = chat.id.clone();
        self.db(
            window,
            cx,
            move |db| db.pin(&id, !chat.pinned),
            move |this, result, window, cx| match result {
                Ok(()) => {
                    if let Some(selected) = &mut this.selected
                        && selected.id == chat.id
                    {
                        selected.pinned = !chat.pinned;
                    }
                    this.close_panel(window, cx);
                    this.refresh(window, cx);
                }
                Err(error) => this.issue = Some(error.to_string()),
            },
        );
    }

    fn confirm(&mut self, action: Confirm, window: &mut Window, cx: &mut Context<Self>) {
        let done = action.clone();
        self.panel = match action {
            Confirm::Profile(true, _) => Some(Panel::Settings(SettingsPage::Providers)),
            Confirm::Profile(false, _) => Some(Panel::Settings(SettingsPage::Assistants)),
            _ => None,
        };
        if self.panel.is_some() {
            self.settings_focus.focus(window, cx);
        }
        self.issue = None;
        self.db(
            window,
            cx,
            move |db| match action {
                Confirm::Chat(id) => db.delete(&id),
                Confirm::Truncate(id, seq) => db.truncate_after(&id, seq),
                Confirm::Project(id) => db.delete_project(&id),
                Confirm::Profile(provider, id) => {
                    if provider {
                        set_secret(&format!("provider:{id}"), "")?;
                    }
                    db.delete_profile(provider, &id)
                }
            },
            move |this, result, window, cx| match result {
                Ok(()) => {
                    match done {
                        Confirm::Chat(id) => {
                            if let Some(cancel) = this.title_jobs.remove(&id) {
                                cancel.cancel();
                            }
                            if this.chat_request.as_ref() == Some(&id) {
                                this.open(None, None, window, cx);
                            }
                            this.drafts.remove(&Some(id.clone()));
                            this.replies.remove(&id);
                        }
                        Confirm::Truncate(id, _) if this.chat_request.as_ref() == Some(&id) => {
                            this.open(Some(id), None, window, cx)
                        }
                        Confirm::Project(id) => {
                            if this.new_project.as_ref() == Some(&id) {
                                this.open(None, None, window, cx);
                            }
                            if let Some(chat) = &mut this.selected
                                && chat.project.as_ref() == Some(&id)
                            {
                                chat.project = None;
                            }
                            let key = Some(format!("project:{id}"));
                            this.drafts.remove(&key);
                            this.draft_changes.remove(&key);
                        }
                        _ => {}
                    }
                    this.refresh(window, cx);
                }
                Err(error) => this.issue = Some(error.to_string()),
            },
        );
    }

    pub(super) fn render_panel(
        &mut self,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) -> Option<AnyElement> {
        let panel = self.panel.as_ref()?;
        let settings_page = panel.settings_page();
        let is_details = matches!(panel, Panel::Details(_));
        let attached_to_composer = matches!(panel, Panel::Models(_) | Panel::Tools(_));
        let theme = cx.theme().clone();
        let mut title = None;
        let mut foot = None;
        let content = match panel {
            Panel::Search(search) => {
                let commands = if search.commands {
                    self.commands(&search.query)
                } else {
                    Vec::new()
                };
                let selected = search.index;
                let total = commands.len() + search.results.len() + usize::from(search.more);
                let list = vcol()
                    .id("search-results")
                    .track_scroll(&search.scroll)
                    .overflow_y_scroll()
                    .max_h(px(360.))
                    .gap_1()
                    .children(
                        commands
                            .into_iter()
                            .enumerate()
                            .map(|(index, (command, label))| {
                                option_row(("command", index), label, selected == index, &theme)
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        this.command(command, window, cx)
                                    }))
                            }),
                    )
                    .children(search.results.iter().enumerate().map(|(index, hit)| {
                        let id = hit.chat.clone();
                        let seq = hit.seq;
                        let position =
                            total - search.results.len() - usize::from(search.more) + index;
                        option_row(
                            ("hit", index),
                            hit.title.clone(),
                            selected == position,
                            &theme,
                        )
                        .when(!hit.excerpt.is_empty(), |row| {
                            row.child(
                                div()
                                    .text_xs()
                                    .truncate()
                                    .text_color(theme.muted_foreground)
                                    .child(hit.excerpt.clone()),
                            )
                        })
                        .on_click(cx.listener(
                            move |this, _, window, cx| this.open(Some(id.clone()), seq, window, cx),
                        ))
                    }))
                    .when(search.more, |list| {
                        list.child(
                            button("more-results", self.t("More results", "更多结果")).on_click(
                                cx.listener(|this, _, window, cx| this.search(true, window, cx)),
                            ),
                        )
                    });
                vcol()
                    .id("search-panel")
                    .gap_3()
                    .on_key_down(cx.listener(move |this, event: &KeyDownEvent, _, cx| {
                        let Some(Panel::Search(search)) = &mut this.panel else {
                            return;
                        };
                        if total == 0 {
                            return;
                        }
                        match event.keystroke.key.as_str() {
                            "up" => search.index = search.index.checked_sub(1).unwrap_or(total - 1),
                            "down" => search.index = (search.index + 1) % total,
                            _ => return,
                        }
                        search.scroll.scroll_to_item(search.index);
                        cx.stop_propagation();
                        cx.notify();
                    }))
                    .child(Input::new(&search.input).aria_label(self.t("Search", "搜索")))
                    .when(
                        !search.commands && search.query.is_empty() && !search.results.is_empty(),
                        |col| {
                            col.child(
                                div()
                                    .px_2()
                                    .text_xs()
                                    .text_color(theme.muted_foreground)
                                    .child(self.t("Recent conversations", "最近对话")),
                            )
                        },
                    )
                    .when(total == 0, |col| {
                        col.child(
                            div()
                                .px_2()
                                .pb_2()
                                .text_color(theme.muted_foreground)
                                .child(if search.loading {
                                    self.t("Searching…", "正在搜索…")
                                } else if search.query.is_empty() {
                                    self.t("No conversations", "暂无对话")
                                } else {
                                    self.t("No matches", "没有匹配结果")
                                }),
                        )
                    })
                    .child(list)
                    .into_any_element()
            }
            Panel::Settings(page) => {
                title = Some(page.label(self.zh()));
                self.settings_collection(*page, cx)
            }
            Panel::Tools(options) => {
                title = Some(self.t("Conversation tools", "对话工具"));
                self.tools_panel(options, cx)
            }
            Panel::Models(picker) if picker.manual_provider.is_some() => {
                title = Some(self.t("Enter model ID", "输入模型 ID"));
                let available = self
                    .workspace
                    .providers
                    .iter()
                    .any(|provider| picker.manual_provider.as_ref() == Some(&provider.id));
                foot = Some(
                    hrow()
                        .justify_between()
                        .child(
                            button("back-models", self.t("Back", "返回")).on_click(cx.listener(
                                |this, _, window, cx| this.set_manual_model(false, window, cx),
                            )),
                        )
                        .child(
                            Button::new("use-model")
                                .small()
                                .primary()
                                .label(self.t("Use model", "使用模型"))
                                .disabled(
                                    !available || picker.input.read(cx).value().trim().is_empty(),
                                )
                                .on_click(cx.listener(|this, _, window, cx| {
                                    this.use_manual_model(window, cx)
                                })),
                        ),
                );
                vcol()
                    .gap_3()
                    .child(field(
                        self.t("Provider", "服务商"),
                        hrow()
                            .flex_wrap()
                            .gap_1()
                            .children(self.workspace.providers.iter().map(|provider| {
                                let id = provider.id.clone();
                                button(SharedString::from(id.clone()), provider.name.clone())
                                    .selected(picker.manual_provider.as_ref() == Some(&id))
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Models(picker)) = &mut this.panel {
                                            picker.manual_provider = Some(id.clone());
                                            cx.notify();
                                        }
                                    }))
                            })),
                    ))
                    .child(field(
                        self.t("Model ID", "模型 ID"),
                        Input::new(&picker.input).aria_label(self.t("Model ID", "模型 ID")),
                    ))
                    .into_any_element()
            }
            Panel::Models(picker) => {
                title = Some(if picker.retry.is_some() {
                    self.t("Retry with another model", "换模型重试")
                } else if self.selected.is_some() {
                    self.t("Model for next message", "下一条消息的模型")
                } else {
                    self.t("Choose model", "选择模型")
                });
                let models = self.filtered_models(&picker.input.read(cx).value());
                let count = models.len();
                let selected = picker
                    .index
                    .or_else(|| self.model_index(&models))
                    .or((count > 0).then_some(0));
                let rows =
                    vcol()
                        .id("model-results")
                        .track_scroll(&picker.scroll)
                        .overflow_y_scroll()
                        .max_h(rems(19.))
                        .children(models.iter().enumerate().map(
                            |(index, (model, provider_name))| {
                                let group_start =
                                    index == 0 || models[index - 1].0.provider != model.provider;
                                let current = self.current_model() == Some(model);
                                let model = model.clone();
                                let name = model.name.clone();
                                let full_name = format!("{} · {}", name, provider_name);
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
                                                .child(provider_name.to_string()),
                                        )
                                    })
                                    .child(
                                        Button::new((
                                            ElementId::from(SharedString::from(
                                                model.provider.clone(),
                                            )),
                                            SharedString::from(name.clone()),
                                        ))
                                        .small()
                                        .ghost()
                                        .w_full()
                                        .selected(selected == Some(index))
                                        .tooltip(full_name.clone())
                                        .accessibility_label(full_name)
                                        .child(
                                            hrow()
                                                .w_full()
                                                .min_w_0()
                                                .gap_2()
                                                .child(
                                                    div().flex_1().min_w_0().truncate().child(name),
                                                )
                                                .child(div().w_4().when(current, |slot| {
                                                    slot.child(Icon::new(IconName::Check).small())
                                                })),
                                        )
                                        .on_click(
                                            cx.listener(move |this, _, window, cx| {
                                                this.choose_model(model.clone(), window, cx)
                                            }),
                                        ),
                                    )
                            },
                        ))
                        .when(count == 0, |list| {
                            list.child(
                                div()
                                    .px_2()
                                    .py_3()
                                    .text_color(theme.muted_foreground)
                                    .child(self.t("No matching models", "没有匹配的模型")),
                            )
                        });
                vcol()
                    .id("model-picker")
                    .gap_2()
                    .on_key_down(cx.listener(move |this, event: &KeyDownEvent, _, cx| {
                        let Some(Panel::Models(picker)) = &mut this.panel else {
                            return;
                        };
                        if count == 0 {
                            return;
                        }
                        let index = match event.keystroke.key.as_str() {
                            "up" => selected.and_then(|i| i.checked_sub(1)).unwrap_or(count - 1),
                            "down" => selected.map_or(0, |i| (i + 1) % count),
                            _ => return,
                        };
                        picker.index = Some(index);
                        picker.scroll.scroll_to_item(index);
                        cx.stop_propagation();
                        cx.notify();
                    }))
                    .child(
                        Input::new(&picker.input).aria_label(self.t("Filter models", "筛选模型")),
                    )
                    .child(rows)
                    .child(
                        hrow()
                            .gap_2()
                            .flex_wrap()
                            .border_t_1()
                            .border_color(theme.border)
                            .pt_2()
                            .when(!self.workspace.providers.is_empty(), |row| {
                                row.child(
                                    button("manual-model", self.t("Enter model ID", "输入模型 ID"))
                                        .debug_selector(|| "manual-model".into())
                                        .on_click(cx.listener(|this, _, window, cx| {
                                            this.set_manual_model(true, window, cx)
                                        })),
                                )
                            })
                            .child(
                                button("add-provider", self.t("Add provider", "添加服务商"))
                                    .on_click(cx.listener(|this, _, window, cx| {
                                        this.open_provider(None, window, cx)
                                    })),
                            ),
                    )
                    .into_any_element()
            }
            Panel::Assistants => {
                title = Some(self.t("Choose assistant", "选择助手"));
                vcol()
                    .gap_1()
                    .child(
                        option_row(
                            "default-assistant",
                            self.t("Default assistant", "默认助手"),
                            self.assistant.is_none(),
                            &theme,
                        )
                        .on_click(cx.listener(|this, _, window, cx| {
                            this.assistant = None;
                            this.close_panel(window, cx);
                        })),
                    )
                    .children(self.workspace.assistants.iter().map(|assistant| {
                        let id = assistant.id.clone();
                        let model = assistant.model.clone();
                        option_row(
                            SharedString::from(id.clone()),
                            assistant.name.clone(),
                            self.assistant.as_ref() == Some(&id),
                            &theme,
                        )
                        .on_click(cx.listener(
                            move |this, _, window, cx| {
                                this.assistant = Some(id.clone());
                                if this.model.is_none()
                                    && let Some(model) = model.clone().filter(|m| {
                                        this.models().any(|(available, _)| &available == m)
                                    })
                                {
                                    this.model = Some(model);
                                }
                                this.close_panel(window, cx);
                            },
                        ))
                    }))
                    .child(
                        button("add-assistant", self.t("Add assistant", "添加助手")).on_click(
                            cx.listener(|this, _, window, cx| {
                                this.open_assistant(None, window, cx)
                            }),
                        ),
                    )
                    .into_any_element()
            }
            Panel::Provider(form) => {
                let pending = form.operation.is_some();
                title = Some(if form.provider.name.is_empty() {
                    self.t("Add provider", "添加服务商")
                } else {
                    self.t("Edit provider", "编辑服务商")
                });
                foot = Some(
                    hrow().justify_end().child(
                        save(self.t("Save", "保存"), pending)
                            .loading(form.operation == Some(ProviderOperation::Save))
                            .on_click(
                                cx.listener(|this, _, window, cx| this.save_provider(window, cx)),
                            ),
                    ),
                );
                let protocols = [
                    (Api::Chat, "Chat Completions"),
                    (Api::Responses, "Responses"),
                    (Api::Messages, "Messages"),
                ];
                vcol()
                    .gap_3()
                    .child(form.fields.field("name", self.t("Name", "名称")))
                    .child(field(
                        self.t("Protocol", "协议"),
                        hrow()
                            .flex_wrap()
                            .gap_1()
                            .children(protocols.map(|(api, label)| {
                                Button::new(label)
                                    .small()
                                    .selected(form.provider.api == api)
                                    .disabled(pending)
                                    .label(label)
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Provider(form)) = &mut this.panel {
                                            form.provider.api = api;
                                            cx.notify();
                                        }
                                    }))
                            })),
                    ))
                    .child(form.fields.field("base", self.t("Base URL", "基础 URL")))
                    .child(
                        form.fields
                            .field("key", self.t("New API key", "新 API 密钥")),
                    )
                    .when(!form.provider.name.is_empty(), |col| {
                        col.child(
                            Checkbox::new("clear-key")
                                .label(self.t("Remove saved key", "移除已保存密钥"))
                                .checked(form.remove_key)
                                .disabled(pending)
                                .on_change(cx.listener(|this, checked, _, cx| {
                                    if let Some(Panel::Provider(form)) = &mut this.panel {
                                        form.remove_key = *checked;
                                        cx.notify();
                                    }
                                })),
                        )
                    })
                    .child(
                        hrow()
                            .justify_between()
                            .border_t_1()
                            .border_color(theme.border)
                            .pt_2()
                            .child(div().font_semibold().child(self.t("Models", "模型")))
                            .child(
                                Button::new("discover")
                                    .small()
                                    .outline()
                                    .label(self.t("Discover models", "发现模型"))
                                    .disabled(pending)
                                    .loading(form.operation == Some(ProviderOperation::Discover))
                                    .on_click(
                                        cx.listener(|this, _, window, cx| {
                                            this.discover(window, cx)
                                        }),
                                    ),
                            ),
                    )
                    .child(form.fields.field(
                        "models",
                        self.t("Model IDs, one per line", "模型 ID，每行一个"),
                    ))
                    .child(
                        form.fields
                            .field("effort", self.t("Default reasoning effort", "默认推理强度")),
                    )
                    .into_any_element()
            }
            Panel::Assistant(form) => {
                title = Some(if form.assistant.name.is_empty() {
                    self.t("Add assistant", "添加助手")
                } else {
                    self.t("Edit assistant", "编辑助手")
                });
                foot = Some(hrow().justify_end().child(
                    save(self.t("Save", "保存"), form.pending).on_click(
                        cx.listener(|this, _, window, cx| this.save_assistant(window, cx)),
                    ),
                ));
                vcol()
                    .gap_3()
                    .child(form.fields.field("name", self.t("Name", "名称")))
                    .child(
                        form.fields
                            .field("prompt", self.t("System prompt", "系统提示词")),
                    )
                    .child(field(
                        self.t("Preferred model", "首选模型"),
                        hrow()
                            .flex_wrap()
                            .gap_1()
                            .child(
                                Button::new("no-model")
                                    .small()
                                    .selected(form.assistant.model.is_none())
                                    .label(self.t("None", "无"))
                                    .on_click(cx.listener(|this, _, _, cx| {
                                        if let Some(Panel::Assistant(form)) = &mut this.panel {
                                            form.assistant.model = None;
                                            cx.notify();
                                        }
                                    })),
                            )
                            .children(self.models().enumerate().map(|(index, (model, _))| {
                                Button::new(("preferred", index))
                                    .small()
                                    .selected(form.assistant.model.as_ref() == Some(&model))
                                    .label(model.name.clone())
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Assistant(form)) = &mut this.panel {
                                            form.assistant.model = Some(model.clone());
                                            cx.notify();
                                        }
                                    }))
                            })),
                    ))
                    .child(
                        hrow()
                            .gap_3()
                            .child(
                                form.fields
                                    .field("temperature", self.t("Temperature", "温度"))
                                    .flex_1(),
                            )
                            .child(form.fields.field("top_p", "Top P").flex_1()),
                    )
                    .child(
                        hrow()
                            .gap_3()
                            .child(
                                form.fields
                                    .field("output", self.t("Max output tokens", "最大输出 Token"))
                                    .flex_1(),
                            )
                            .child(
                                form.fields
                                    .field("context", self.t("Context budget", "上下文预算"))
                                    .flex_1(),
                            ),
                    )
                    .into_any_element()
            }
            Panel::Preferences(form) => {
                title = Some(SettingsPage::Preferences.label(self.zh()));
                foot = Some(hrow().justify_end().child(
                    save(self.t("Save", "保存"), form.pending).on_click(
                        cx.listener(|this, _, window, cx| this.save_preferences(window, cx)),
                    ),
                ));
                vcol()
                    .gap_3()
                    .child(div().font_semibold().child(self.t("Appearance", "外观")))
                    .child(field(
                        self.t("Language", "语言"),
                        hrow()
                            .gap_1()
                            .children([(false, "English"), (true, "简体中文")].map(
                                |(chinese, label)| {
                                    Button::new(label)
                                        .debug_selector(move || format!("language-{label}"))
                                        .small()
                                        .selected(form.settings.chinese == chinese)
                                        .label(label)
                                        .on_click(cx.listener(move |this, _, _, cx| {
                                            if let Some(Panel::Preferences(form)) = &mut this.panel
                                            {
                                                form.settings.chinese = chinese;
                                                cx.notify();
                                            }
                                        }))
                                },
                            )),
                    ))
                    .child(field(
                        self.t("Theme", "主题"),
                        hrow().gap_1().children(
                            [
                                (Theme::System, self.t("System", "跟随系统")),
                                (Theme::Light, self.t("Light", "浅色")),
                                (Theme::Dark, self.t("Dark", "深色")),
                            ]
                            .map(|(mode, label)| {
                                Button::new(label)
                                    .small()
                                    .selected(form.settings.theme == mode)
                                    .label(label)
                                    .on_click(cx.listener(move |this, _, _, cx| {
                                        if let Some(Panel::Preferences(form)) = &mut this.panel {
                                            form.settings.theme = mode;
                                            cx.notify();
                                        }
                                    }))
                            }),
                        ),
                    ))
                    .child(
                        toggle(
                            "reduce-motion",
                            self.t("Reduce motion", "减少动态效果"),
                            form.settings.reduce_motion,
                        )
                        .on_click(cx.listener(|this, _, _, cx| {
                            if let Some(Panel::Preferences(form)) = &mut this.panel {
                                form.settings.reduce_motion = !form.settings.reduce_motion;
                                cx.notify();
                            }
                        })),
                    )
                    .child(
                        div()
                            .border_t_1()
                            .border_color(theme.border)
                            .pt_3()
                            .font_semibold()
                            .child(self.t("Integrations", "集成")),
                    )
                    .child(field(
                        self.t("Web search", "网页搜索"),
                        hrow().gap_1().children(
                            [
                                (WebSearch::Off, self.t("Off", "关闭")),
                                (WebSearch::Tavily, "Tavily"),
                                (WebSearch::Brave, "Brave"),
                            ]
                            .map(|(search, label)| {
                                Button::new(label)
                                    .small()
                                    .selected(form.settings.search == search)
                                    .label(label)
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        if let Some(Panel::Preferences(form)) = &mut this.panel {
                                            form.settings.search = search;
                                            form.fields.inputs[0].1.update(cx, |input, cx| {
                                                input.set_value("", window, cx)
                                            });
                                            cx.notify();
                                        }
                                    }))
                            }),
                        ),
                    ))
                    .when(form.settings.search != WebSearch::Off, |col| {
                        col.child(
                            form.fields
                                .field("key", self.t("New API key", "新 API 密钥")),
                        )
                    })
                    .child(
                        toggle(
                            "mcp",
                            self.t("Enable local MCP server", "启用本地 MCP 服务"),
                            form.mcp,
                        )
                        .on_click(cx.listener(|this, _, _, cx| {
                            if let Some(Panel::Preferences(form)) = &mut this.panel {
                                form.mcp = !form.mcp;
                                cx.notify();
                            }
                        })),
                    )
                    .when(form.mcp, |col| {
                        col.child(
                            form.fields
                                .field("program", self.t("Executable", "可执行程序")),
                        )
                        .child(
                            form.fields
                                .field("args", self.t("Arguments, one per line", "参数，每行一个")),
                        )
                    })
                    .into_any_element()
            }
            Panel::ChatMenu(chat) => {
                title = Some(self.t("Conversation actions", "对话操作"));
                let pin = chat.clone();
                let rename = chat.clone();
                let remove = chat.id.clone();
                let export = chat.clone();
                let project_chat = chat.id.clone();
                let summary_chat = chat.clone();
                let busy = self.chat_busy(&Some(chat.id.clone()));
                vcol()
                    .items_start()
                    .gap_1()
                    .child(
                        button(
                            "pin",
                            if chat.pinned {
                                self.t("Unpin", "取消置顶")
                            } else {
                                self.t("Pin", "置顶")
                            },
                        )
                        .on_click(
                            cx.listener(move |this, _, window, cx| {
                                this.pin(pin.clone(), window, cx)
                            }),
                        ),
                    )
                    .child(
                        button("rename", self.t("Rename", "重命名")).on_click(cx.listener(
                            move |this, _, window, cx| this.open_rename(rename.clone(), window, cx),
                        )),
                    )
                    .child(
                        button("export", self.t("Export Markdown", "导出 Markdown")).on_click(
                            cx.listener(move |this, _, window, cx| {
                                this.close_panel(window, cx);
                                this.export_chat(export.clone(), window, cx);
                            }),
                        ),
                    )
                    .child(
                        button("move-to-project", self.t("Move to project", "移到项目"))
                            .disabled(busy)
                            .on_click(cx.listener(move |this, _, _, cx| {
                                this.panel = Some(Panel::MoveToProject(project_chat.clone()));
                                cx.notify();
                            })),
                    )
                    .child(
                        button("context-summary", self.t("Context summary", "上下文摘要"))
                            .disabled(busy)
                            .on_click(cx.listener(move |this, _, window, cx| {
                                this.open_context_summary(summary_chat.clone(), window, cx);
                            })),
                    )
                    .child(
                        button("delete", self.t("Delete", "删除"))
                            .disabled(busy)
                            .on_click(cx.listener(move |this, _, _, cx| {
                                this.panel = Some(Panel::Confirm(Confirm::Chat(remove.clone())));
                                cx.notify();
                            })),
                    )
                    .into_any_element()
            }
            Panel::MessageMenu(message) => {
                title = Some(self.t("Message actions", "消息操作"));
                let seq = message.seq;
                let user = message.role == Role::User;
                let editable = !self.chat_busy(&self.chat_request) && !self.reply_limit_reached();
                let source = message.clone();
                vcol()
                    .items_start()
                    .gap_1()
                    .child(
                        button("copy-message", self.t("Copy", "复制")).on_click(cx.listener(
                            move |this, _, window, cx| {
                                cx.write_to_clipboard(ClipboardItem::new_string(source.text()));
                                this.close_panel(window, cx);
                            },
                        )),
                    )
                    .when(user, |col| {
                        let message = message.clone();
                        col.child(
                            button("edit-message", self.t("Edit", "编辑"))
                                .disabled(!editable)
                                .on_click(cx.listener(move |this, _, window, cx| {
                                    this.close_panel(window, cx);
                                    this.start_edit(&message, window, cx);
                                })),
                        )
                    })
                    .when(!user, |col| {
                        col.child(
                            button("regenerate", self.t("Regenerate", "重新生成"))
                                .disabled(!editable)
                                .on_click(cx.listener(move |this, _, window, cx| {
                                    this.close_panel(window, cx);
                                    this.send(
                                        Some(Turn::Regenerate { seq, model: None }),
                                        window,
                                        cx,
                                    );
                                })),
                        )
                        .child(
                            button(
                                "regenerate-with",
                                self.t("Retry with another model", "换模型重试"),
                            )
                            .disabled(!editable)
                            .on_click(cx.listener(
                                move |this, _, window, cx| {
                                    this.open_model_picker(Some(seq), window, cx);
                                },
                            )),
                        )
                        .child(
                            button(
                                "summarize-through",
                                self.t("Summarize through this reply", "摘要截至此回复的内容"),
                            )
                            .disabled(!editable)
                            .on_click(cx.listener(
                                move |this, _, window, cx| {
                                    this.summarize_through(seq, window, cx);
                                },
                            )),
                        )
                    })
                    .child(
                        button(
                            "branch",
                            self.t("New conversation from here", "从此处创建新对话"),
                        )
                        .on_click(cx.listener(
                            move |this, _, window, cx| {
                                this.close_panel(window, cx);
                                if let Some(chat) = &this.selected {
                                    this.fork(
                                        chat.id.clone(),
                                        seq,
                                        None,
                                        chat.title.clone(),
                                        window,
                                        cx,
                                    );
                                }
                            },
                        )),
                    )
                    .child(
                        button(
                            "truncate",
                            self.t("Delete messages after this", "删除后续消息"),
                        )
                        .disabled(!editable)
                        .on_click(cx.listener(move |this, _, _, cx| {
                            if let Some(id) = this.chat_request.clone() {
                                this.panel = Some(Panel::Confirm(Confirm::Truncate(id, seq)));
                                cx.notify();
                            }
                        })),
                    )
                    .into_any_element()
            }
            Panel::Details(message) => {
                title = Some(self.t("Reply details", "回复详情"));
                vcol()
                    .gap_3()
                    .when_some(message.parameters.as_ref(), |col, parameters| {
                        col.child(self.reply_parameters(parameters))
                    })
                    .when_some(message.source.as_ref(), |col, source| {
                        col.child(
                            div()
                                .text_color(theme.muted_foreground)
                                .child(source.to_string()),
                        )
                    })
                    .children(message.parts.iter().filter_map(|part| {
                        match part {
                            Part::Reasoning(text) => Some(field(
                                self.t("Reasoning", "推理"),
                                div().whitespace_normal().child(text.clone()),
                            )),
                            Part::Tool {
                                name,
                                arguments,
                                output,
                                ..
                            } => Some(
                                vcol()
                                    .gap_1()
                                    .child(div().font_semibold().child(name.clone()))
                                    .child(
                                        div()
                                            .font_family("Geist Mono")
                                            .whitespace_normal()
                                            .child(arguments.clone()),
                                    )
                                    .child(
                                        div()
                                            .font_family("Geist Mono")
                                            .whitespace_normal()
                                            .child(output.clone()),
                                    ),
                            ),
                            _ => None,
                        }
                    }))
                    .when(message.usage.total > 0, |col| {
                        col.child(format!(
                            "{} {} · {} {} · {} {}",
                            self.t("Input", "输入"),
                            message.usage.input,
                            self.t("Output", "输出"),
                            message.usage.output,
                            self.t("Total", "合计"),
                            message.usage.total
                        ))
                    })
                    .into_any_element()
            }
            Panel::Rename(form) => {
                title = Some(self.t("Rename conversation", "重命名对话"));
                foot =
                    Some(
                        hrow()
                            .justify_between()
                            .child(
                                button("generate-title", self.t("Generate title", "生成标题"))
                                    .disabled(form.pending)
                                    .on_click(cx.listener(|this, _, window, cx| {
                                        this.preview_title(window, cx)
                                    })),
                            )
                            .child(save(self.t("Save", "保存"), form.pending).on_click(
                                cx.listener(|this, _, window, cx| this.rename(window, cx)),
                            )),
                    );
                Input::new(&form.input)
                    .aria_label(self.t("Title", "标题"))
                    .into_any_element()
            }
            Panel::ReplaceMessages => {
                title = Some(self.t(
                    "Edit and replace subsequent messages?",
                    "编辑并替换后续消息？",
                ));
                hrow()
                    .justify_end()
                    .gap_1()
                    .child(
                        button("cancel", self.t("Cancel", "取消")).on_click(
                            cx.listener(|this, _, window, cx| this.close_panel(window, cx)),
                        ),
                    )
                    .child(
                        Button::new("confirm-replace")
                            .small()
                            .danger()
                            .label(self.t("Replace", "替换"))
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.close_panel(window, cx);
                                this.submit(None, true, window, cx);
                            })),
                    )
                    .into_any_element()
            }
            Panel::Projects => {
                title = Some(self.t("Projects", "项目"));
                self.project_picker(None, cx)
            }
            Panel::LoadingProject(_) => {
                title = Some(self.t("Projects", "项目"));
                div()
                    .child(self.t("Loading…", "正在加载…"))
                    .into_any_element()
            }
            Panel::Project(view) => {
                title = Some(view.project.name.as_str());
                self.project_view(view, cx)
            }
            Panel::EditProject(form) => {
                title = Some(if form.id.is_empty() {
                    self.t("New project", "新建项目")
                } else {
                    self.t("Edit project", "编辑项目")
                });
                self.project_form(form, cx)
            }
            Panel::MoveToProject(chat) => {
                title = Some(self.t("Move to project", "移到项目"));
                self.project_picker(Some(chat), cx)
            }
            Panel::WorkspaceFiles { pending, saved } => {
                title = Some(SettingsPage::Workspace.label(self.zh()));
                self.workspace_files(*pending, saved.as_ref(), cx)
            }
            Panel::SummaryLoading(id) => {
                title = Some(self.t("Context summary", "上下文摘要"));
                vcol()
                    .gap_2()
                    .child(if self.summary_jobs.contains_key(id) {
                        self.t("Generating summary…", "正在生成摘要…")
                    } else {
                        self.t("Loading…", "正在加载…")
                    })
                    .when_some(self.summary_jobs.get(id), |col, stop| {
                        let stop = stop.clone();
                        col.child(button("stop-summary", self.t("Stop", "停止")).on_click(
                            move |_, _, cx| {
                                stop.cancel();
                                cx.refresh_windows();
                            },
                        ))
                    })
                    .into_any_element()
            }
            Panel::ContextSummary { chat, summary } => {
                title = Some(self.t("Context summary", "上下文摘要"));
                if let Some(summary) = summary {
                    let chat = chat.clone();
                    vcol()
                        .gap_2()
                        .items_start()
                        .child(div().whitespace_normal().child(summary.text.clone()))
                        .child(
                            button("remove-summary", self.t("Remove summary", "移除摘要"))
                                .disabled(self.chat_busy(&Some(chat.id.clone())))
                                .on_click(cx.listener(move |this, _, window, cx| {
                                    this.clear_context_summary(chat.clone(), window, cx);
                                })),
                        )
                        .into_any_element()
                } else {
                    div()
                        .child(self.t("No context summary", "暂无上下文摘要"))
                        .into_any_element()
                }
            }
            Panel::Confirm(action) => {
                let label = match action {
                    Confirm::Chat(_) => self.t("Delete this conversation?", "删除这条对话？"),
                    Confirm::Truncate(..) => {
                        self.t("Delete the following messages?", "删除后续消息？")
                    }
                    Confirm::Profile(true, _) => self.t("Delete this provider?", "删除此服务商？"),
                    Confirm::Profile(false, _) => self.t("Delete this assistant?", "删除此助手？"),
                    Confirm::Project(_) => {
                        self.t("Delete the project and its files?", "删除项目及其资料？")
                    }
                };
                title = Some(label);
                let action = action.clone();
                hrow()
                    .justify_end()
                    .gap_1()
                    .child(
                        button("cancel", self.t("Cancel", "取消")).on_click(
                            cx.listener(|this, _, window, cx| this.close_panel(window, cx)),
                        ),
                    )
                    .child(
                        Button::new("confirm-delete")
                            .small()
                            .danger()
                            .label(self.t("Delete", "删除"))
                            .on_click(cx.listener(move |this, _, window, cx| {
                                this.confirm(action.clone(), window, cx)
                            })),
                    )
                    .into_any_element()
            }
        };
        if let Some(page) = settings_page {
            return Some(self.render_settings(page, title, content, foot, cx));
        }
        let panel = vcol()
            .id("panel")
            .occlude()
            .relative()
            .min_h_0()
            .gap_3()
            .bg(theme.popover)
            .p_4()
            .when_some(title, |col, title| {
                col.child(
                    hrow()
                        .justify_between()
                        .child(div().font_semibold().text_base().child(title.to_owned()))
                        .child(
                            icon_button("close-panel", IconName::Close, self.t("Close", "关闭"))
                                .on_click(
                                    cx.listener(|this, _, window, cx| this.close_panel(window, cx)),
                                ),
                        ),
                )
            })
            .child(
                vcol()
                    .id("panel-scroll")
                    .min_h_0()
                    .overflow_y_scroll()
                    .child(content),
            )
            .when_some(self.issue.as_deref(), |col, issue| {
                col.child(
                    div()
                        .text_color(theme.danger)
                        .child(i18n::issue(issue, self.zh()).into_owned()),
                )
            })
            .when_some(foot, |col, foot| col.child(foot));
        if attached_to_composer {
            let height = window.viewport_size().height;
            let available = if self.chat_request.is_none() {
                height * 0.5 - px(80.)
            } else {
                height - px(215.)
            };
            return Some(
                panel
                    .debug_selector(|| "composer-popover".into())
                    .w_full()
                    .max_h(available.clamp(px(122.), px(400.)))
                    .rounded_xl()
                    .border_1()
                    .border_color(theme.border)
                    .shadow_md()
                    .on_mouse_down_out(
                        cx.listener(|this, _, window, cx| this.close_panel(window, cx)),
                    )
                    .into_any_element(),
            );
        }
        if is_details {
            let docked = window.viewport_size().width >= px(1200.);
            return Some(
                panel
                    .w(px(330.))
                    .h_full()
                    .flex_shrink_0()
                    .border_l_1()
                    .border_color(theme.border)
                    .when(!docked, |panel| {
                        panel.absolute().right_0().top_0().shadow_lg()
                    })
                    .into_any_element(),
            );
        }
        Some(
            div()
                .absolute()
                .inset_0()
                .flex()
                .justify_center()
                .items_start()
                .pt_12()
                .px_3()
                .child(
                    div()
                        .id("modal-backdrop")
                        .occlude()
                        .absolute()
                        .inset_0()
                        .bg(theme.overlay)
                        .on_click(cx.listener(|this, _, window, cx| this.close_panel(window, cx))),
                )
                .child(
                    panel
                        .max_w(px(620.))
                        .w_full()
                        .max_h(relative(0.91))
                        .rounded_xl()
                        .border_1()
                        .border_color(theme.border)
                        .shadow_lg(),
                )
                .into_any_element(),
        )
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

fn numeric(value: Option<impl ToString>) -> String {
    value.map(|v| v.to_string()).unwrap_or_default()
}

fn parse_number<T: std::str::FromStr>(value: &str) -> Result<Option<T>> {
    let value = value.trim();
    if value.is_empty() {
        Ok(None)
    } else {
        value
            .parse()
            .map(Some)
            .map_err(|_| anyhow::anyhow!("Invalid numeric field"))
    }
}

fn field(label: &'static str, control: impl IntoElement) -> Div {
    vcol()
        .gap_1()
        .child(div().font_medium().text_xs().child(label))
        .child(control)
}

fn save(label: &'static str, pending: bool) -> Button {
    Button::new("save")
        .debug_selector(|| "panel-save".into())
        .small()
        .primary()
        .label(label)
        .disabled(pending)
}

fn toggle(id: &'static str, label: &'static str, checked: bool) -> Button {
    Button::new(id)
        .small()
        .selected(checked)
        .label(label)
        .when(checked, |button| button.icon(IconName::Check))
}

fn option_row(
    id: impl Into<ElementId>,
    label: impl Into<SharedString>,
    selected: bool,
    theme: &gpui_kit::component::Theme,
) -> Stateful<Div> {
    vcol()
        .id(id)
        .px_2()
        .py_1p5()
        .rounded_md()
        .cursor_pointer()
        .min_w_0()
        .when(selected, |row| row.bg(theme.secondary))
        .hover(|row| row.bg(theme.secondary))
        .child(div().truncate().child(label.into()))
}

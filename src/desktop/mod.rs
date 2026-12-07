mod backup;
mod drafts;
mod history;
mod i18n;
mod panels;
mod projects;
mod smoke;
mod summary;
#[cfg(all(test, feature = "desktop-test"))]
mod tests;
mod theme;
mod tools;

use std::{
    collections::{HashMap, HashSet},
    path::PathBuf,
    sync::Arc,
};

use anyhow::{Context as _, Result};
use chatquay::model::Role;
use chatquay::{
    generation::{self, Delta, Outcome, RunningReply},
    model::*,
    store::{EditNeedsConfirmation, NewConversation, Prepared, Store, Turn, Workspace},
};
use gpui::prelude::FluentBuilder;
use gpui::*;
use gpui_kit::base::{
    FocusTrapElement, ReduceMotionPreference, Selectable, StyledExt, set_reduce_motion_preference,
    text::{MarkdownExtensions, TextViewState},
};
use gpui_kit::component::{
    ActiveTheme, Disableable, Icon, IconName, Sizable, ThemeMode,
    button::{Button, ButtonVariants},
    input::{InputEvent, Textarea, TextareaState},
};
use tokio_util::sync::CancellationToken;

use self::{
    drafts::{Attachment, Draft},
    history::{History, Location},
    panels::Panel,
};

gpui_kit::actions!(
    chatquay,
    [
        NewChat,
        Search,
        ToggleSidebar,
        OpenSettings,
        SelectModel,
        ClosePanel
    ]
);

pub fn bind(cx: &mut App) {
    theme::apply(cx);
    let [new_chat, search, sidebar, settings, model] = if cfg!(target_os = "macos") {
        ["cmd-n", "cmd-k", "cmd-b", "cmd-,", "cmd-shift-m"]
    } else {
        ["ctrl-n", "ctrl-k", "ctrl-b", "ctrl-,", "ctrl-shift-m"]
    };
    cx.bind_keys([
        KeyBinding::new(new_chat, NewChat, Some("ChatQuay")),
        KeyBinding::new(search, Search, Some("ChatQuay")),
        KeyBinding::new(sidebar, ToggleSidebar, Some("ChatQuay")),
        KeyBinding::new(settings, OpenSettings, Some("ChatQuay")),
        KeyBinding::new(model, SelectModel, Some("ChatQuay")),
        KeyBinding::new("escape", ClosePanel, Some("ChatQuay")),
    ]);
}

pub use smoke::run as smoke;
pub(super) use theme::load_fonts;

struct Live {
    id: Id,
    stop: CancellationToken,
    text: String,
    reasoning: String,
    reasoning_view: Option<Entity<TextViewState>>,
    view: Entity<TextViewState>,
    extensions: Option<MarkdownExtensions>,
    preview_pending: bool,
    preview_dirty: bool,
    stopping: bool,
}

impl Live {
    fn new(stop: CancellationToken, cx: &mut Context<Desktop>) -> Self {
        Self {
            id: chatquay::model::id(),
            stop,
            text: String::new(),
            reasoning: String::new(),
            reasoning_view: None,
            view: cx.new(|cx| TextViewState::markdown("", cx)),
            extensions: None,
            preview_pending: false,
            preview_dirty: false,
            stopping: false,
        }
    }
}

const MAX_CONCURRENT_REPLIES: usize = 2;

pub(super) struct Desktop {
    runtime: tokio::runtime::Handle,
    path: Option<PathBuf>,
    composer: Entity<TextareaState>,
    draft: Draft,
    drafts: HashMap<Option<Id>, Draft>,
    draft_reading: bool,
    draft_changes: HashMap<Option<Id>, Draft>,
    draft_saving: bool,
    draft_timer: Option<Task<()>>,
    selected: Option<Chat>,
    chat_request: Option<Id>,
    new_project: Option<Id>,
    model: Option<Model>,
    assistant: Option<Id>,
    workspace: Workspace,
    history: History,
    locations: HashMap<Id, Location>,
    panel: Option<Panel>,
    panel_focus: FocusHandle,
    panel_return_focus: Option<FocusHandle>,
    settings_focus: FocusHandle,
    settings_return_focus: Option<FocusHandle>,
    sidebar_focus: FocusHandle,
    sidebar_toggle: FocusHandle,
    issue: Option<String>,
    replies: HashMap<Id, String>,
    sidebar: bool,
    sidebar_overlay: bool,
    side_loading: bool,
    preparing: HashSet<Option<Id>>,
    closing: bool,
    live: HashMap<Id, Live>,
    epoch: u64,
    title_jobs: HashMap<Id, CancellationToken>,
    summary_jobs: HashMap<Id, CancellationToken>,
}

impl Desktop {
    pub(super) fn new(
        runtime: tokio::runtime::Handle,
        profile: Option<PathBuf>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) -> Self {
        let composer = cx.new(|cx| {
            TextareaState::new(window, cx)
                .auto_grow(2, 8)
                .input_action(TextInputAction::Send)
        });
        let composer_focus = composer.read(cx).focus_handle(cx);
        cx.on_focus(&composer_focus, window, |_, _, cx| cx.notify())
            .detach();
        cx.on_blur(&composer_focus, window, |_, _, cx| cx.notify())
            .detach();
        cx.subscribe_in(
            &composer,
            window,
            |this, _, event: &InputEvent, window, cx| {
                if matches!(event, InputEvent::Change) {
                    let was_empty = this.draft.text.trim().is_empty();
                    this.draft_changed(window, cx);
                    if was_empty != this.draft.text.trim().is_empty() {
                        cx.notify();
                    }
                } else if matches!(
                    event,
                    InputEvent::PressEnter {
                        secondary: true,
                        ..
                    }
                ) && this.panel.is_none()
                {
                    this.send(None, window, cx);
                }
            },
        )
        .detach();
        cx.observe_window_appearance(window, |this, window, cx| {
            if this.workspace.settings.theme == Theme::System {
                gpui_kit::component::Theme::sync_system_appearance(Some(window), cx);
                theme::apply(cx);
                this.history.clear_rich();
                cx.notify();
            }
        })
        .detach();
        cx.observe_window_bounds(window, |this, window, cx| {
            if this.sidebar_overlay && !Self::compact(window) {
                this.close_sidebar(window, cx);
            }
        })
        .detach();
        let history = History::new(cx.weak_entity());
        let weak = cx.weak_entity();
        window.on_window_should_close(cx, move |window, cx| {
            weak.update(cx, |this, cx| {
                if this.path.is_none() {
                    return true;
                }
                if this.closing {
                    return false;
                }
                this.closing = true;
                this.draft_changed(window, cx);
                this.flush_drafts(window, cx);
                for live in this.live.values_mut() {
                    live.stopping = true;
                    live.stop.cancel();
                }
                for job in this.summary_jobs.values() {
                    job.cancel();
                }
                cx.notify();
                this.is_idle()
            })
            .unwrap_or(true)
        });
        let opening = cx.background_spawn(async move {
            let path = match profile {
                Some(path) => path,
                None => data_path()?,
            };
            let store = Store::open(&path)?;
            let workspace = store.workspace()?;
            let draft = store
                .draft(None)
                .and_then(|draft| draft.map(Draft::load).transpose());
            Ok::<_, anyhow::Error>((path, workspace, draft))
        });
        cx.spawn_in(window, async move |this, cx| {
            let result = opening.await;
            this.update_in(cx, |this, window, cx| {
                match result {
                    Ok((path, workspace, draft)) => {
                        this.path = Some(path);
                        this.workspace = workspace;
                        match draft {
                            Ok(Some(draft)) => this.set_draft(draft, window, cx),
                            Ok(None) => {}
                            Err(error) => this.issue = Some(error.to_string()),
                        }
                        this.restore_defaults();
                        this.apply_preferences(window, cx);
                    }
                    Err(error) => this.issue = Some(error.to_string()),
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
        composer.update(cx, |input, cx| input.focus(window, cx));
        Self {
            runtime,
            path: None,
            composer,
            draft: Draft::default(),
            drafts: HashMap::new(),
            draft_reading: false,
            draft_changes: HashMap::new(),
            draft_saving: false,
            draft_timer: None,
            selected: None,
            chat_request: None,
            new_project: None,
            model: None,
            assistant: None,
            workspace: Workspace {
                chats: Vec::new(),
                projects: Vec::new(),
                providers: Vec::new(),
                assistants: Vec::new(),
                settings: Settings::default(),
            },
            history,
            locations: HashMap::new(),
            panel: None,
            panel_focus: cx.focus_handle(),
            panel_return_focus: None,
            settings_focus: cx.focus_handle(),
            settings_return_focus: None,
            sidebar_focus: cx.focus_handle(),
            sidebar_toggle: cx.focus_handle().tab_stop(true),
            issue: None,
            replies: HashMap::new(),
            sidebar: true,
            sidebar_overlay: false,
            side_loading: false,
            preparing: HashSet::new(),
            closing: false,
            live: HashMap::new(),
            epoch: 0,
            title_jobs: HashMap::new(),
            summary_jobs: HashMap::new(),
        }
    }

    fn zh(&self) -> bool {
        self.workspace.settings.chinese
    }
    fn t(&self, en: &'static str, zh: &'static str) -> &'static str {
        tr(self.zh(), en, zh)
    }

    fn restore_defaults(&mut self) {
        self.model = self
            .workspace
            .settings
            .last_model
            .clone()
            .filter(|model| {
                self.workspace
                    .providers
                    .iter()
                    .any(|p| p.id == model.provider)
            })
            .or_else(|| self.models().next().map(|(model, _)| model));
        self.assistant = self
            .workspace
            .settings
            .last_assistant
            .clone()
            .filter(|id| self.workspace.assistants.iter().any(|a| &a.id == id));
    }

    fn apply_preferences(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        match self.workspace.settings.theme {
            Theme::System => gpui_kit::component::Theme::sync_system_appearance(Some(window), cx),
            Theme::Light => gpui_kit::component::Theme::change(ThemeMode::Light, Some(window), cx),
            Theme::Dark => gpui_kit::component::Theme::change(ThemeMode::Dark, Some(window), cx),
        }
        theme::apply(cx);
        let motion = if self.workspace.settings.reduce_motion {
            ReduceMotionPreference::Reduce
        } else {
            ReduceMotionPreference::System
        };
        set_reduce_motion_preference(motion, cx);
        gpui_kit::component::set_locale(if self.zh() { "zh-CN" } else { "en" });
        let hint = self.t("Write a message", "输入消息");
        self.composer
            .update(cx, |input, cx| input.set_placeholder(hint, window, cx));
        self.history.clear_rich();
    }

    fn models(&self) -> impl Iterator<Item = (Model, &str)> {
        self.workspace.providers.iter().flat_map(|provider| {
            provider.models.iter().map(|name| {
                (
                    Model {
                        provider: provider.id.clone(),
                        name: name.clone(),
                    },
                    provider.name.as_str(),
                )
            })
        })
    }

    fn db<R: Send + 'static>(
        &mut self,
        window: &Window,
        cx: &mut Context<Self>,
        job: impl FnOnce(&mut Store) -> Result<R> + Send + 'static,
        done: impl FnOnce(&mut Self, Result<R>, &mut Window, &mut Context<Self>) + 'static,
    ) {
        let Some(path) = self.path.clone() else {
            return;
        };
        let result = cx.background_spawn(async move { job(&mut Store::open(&path)?) });
        cx.spawn_in(window, async move |this, cx| {
            let result = result.await;
            this.update_in(cx, |this, window, cx| {
                done(this, result, window, cx);
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    fn refresh(&mut self, window: &Window, cx: &mut Context<Self>) {
        self.db(
            window,
            cx,
            |store| store.workspace(),
            |this, result, _, _| match result {
                Ok(workspace) => {
                    this.workspace = workspace;
                    if this.model.as_ref().is_none_or(|m| {
                        !this.workspace.providers.iter().any(|p| p.id == m.provider)
                    }) {
                        this.restore_defaults();
                    }
                    if this
                        .assistant
                        .as_ref()
                        .is_some_and(|id| !this.workspace.assistants.iter().any(|a| &a.id == id))
                    {
                        this.assistant = None;
                    }
                }
                Err(error) => this.issue = Some(error.to_string()),
            },
        );
    }

    fn more_chats(&mut self, window: &Window, cx: &mut Context<Self>) {
        if self.side_loading {
            return;
        }
        self.side_loading = true;
        let offset = self.workspace.chats.len();
        self.db(
            window,
            cx,
            move |db| db.chats(offset),
            move |this, result, _, _| {
                this.side_loading = false;
                match result {
                    Ok(rows) if this.workspace.chats.len() == offset => {
                        this.workspace.chats.extend(rows)
                    }
                    Ok(_) => {}
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
    }

    fn save_draft(&mut self, cx: &App) {
        self.draft.text = self.composer.read(cx).value();
        let draft = std::mem::take(&mut self.draft);
        self.drafts.insert(self.draft_key(), draft);
    }

    fn set_draft(&mut self, draft: Draft, window: &mut Window, cx: &mut Context<Self>) {
        let value = draft.text.clone();
        self.draft = draft;
        self.composer
            .update(cx, |input, cx| input.set_value(value, window, cx));
    }

    fn start_edit(&mut self, message: &Message, window: &mut Window, cx: &mut Context<Self>) {
        let previous = if self.draft.edit.is_some() {
            self.draft.previous.take()
        } else {
            self.draft.text = self.composer.read(cx).value();
            Some(Box::new(std::mem::take(&mut self.draft)))
        };
        self.set_draft(
            Draft {
                text: message.text().into(),
                files: Vec::new(),
                edit: Some(message.seq),
                retained: message
                    .parts
                    .iter()
                    .enumerate()
                    .filter_map(|(index, part)| {
                        part.name()
                            .map(|name| (index, SharedString::from(name.to_owned())))
                    })
                    .collect(),
                previous,
                options: ChatOptions::default(),
            },
            window,
            cx,
        );
        self.draft_changed(window, cx);
    }

    fn restore_draft(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        let previous = self.draft.previous.take().map(|draft| *draft);
        self.set_draft(previous.unwrap_or_default(), window, cx);
        self.draft_changed(window, cx);
        cx.notify();
    }

    fn open(
        &mut self,
        chat: Option<Id>,
        locate: Option<i64>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.open_route(chat, locate, None, window, cx);
    }

    fn open_route(
        &mut self,
        chat: Option<Id>,
        locate: Option<i64>,
        new_project: Option<Id>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let overlay_was_open = self.panel.is_some() || self.sidebar_overlay;
        self.panel = None;
        self.panel_return_focus = None;
        self.settings_return_focus = None;
        self.sidebar_overlay = false;
        self.issue = None;
        if self.chat_request != chat || self.new_project != new_project {
            if let Some(previous) = &self.chat_request {
                if let Some(location) = self.history.location() {
                    self.locations.insert(previous.clone(), location);
                } else {
                    self.locations.remove(previous);
                }
            }
            if !self.draft_reading {
                self.save_draft(cx);
            }
            self.draft_reading = false;
            self.chat_request = chat.clone();
            self.new_project = new_project;
            let key = self.draft_key();
            let draft = self.drafts.remove(&key);
            let load = draft.is_none() && self.path.is_some();
            self.set_draft(draft.unwrap_or_default(), window, cx);
            if load && let Some(key) = key {
                self.load_chat_draft(key, window, cx);
            }
        }
        self.chat_request = chat.clone();
        self.epoch += 1;
        self.history.reset();
        if let Some(id) = chat {
            self.selected = self
                .workspace
                .chats
                .iter()
                .find(|chat| chat.id == id)
                .cloned();
            let location = locate
                .map(Location::search)
                .or_else(|| self.locations.get(&id).copied());
            self.load_history(id, location, window, cx);
        } else {
            self.selected = None;
        }
        if self.chat_request.is_none() || overlay_was_open {
            self.composer
                .update(cx, |input, cx| input.focus(window, cx));
        }
        cx.notify();
    }

    fn load_history(
        &mut self,
        id: Id,
        locate: Option<Location>,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        let epoch = self.epoch;
        self.db(
            window,
            cx,
            move |store| {
                Ok((
                    store.chat(&id)?,
                    History::read(store, &id, locate.map(|location| location.seq))?,
                ))
            },
            move |this, result, window, cx| {
                if this.epoch != epoch {
                    return;
                }
                match result {
                    Ok((chat, page)) => {
                        let live = this.live.contains_key(&chat.id);
                        let id = chat.id.clone();
                        this.selected = Some(chat);
                        this.history.replace(page, locate, live, cx);
                        this.preview_live(&id, window, cx);
                    }
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
    }

    fn choose_model(&mut self, model: Model, window: &mut Window, cx: &mut Context<Self>) {
        let retry = match &self.panel {
            Some(Panel::Models(picker)) => picker.retry,
            _ => None,
        };
        self.panel = None;
        self.panel_return_focus = None;
        if let Some(seq) = retry {
            self.composer
                .update(cx, |input, cx| input.focus(window, cx));
            self.send(
                Some(Turn::Regenerate {
                    seq,
                    model: Some(model),
                }),
                window,
                cx,
            );
            return;
        }
        if let Some(chat) = &self.selected {
            let request = Some(chat.id.clone());
            if chat.model != model && !self.preparing.contains(&request) {
                let id = chat.id.clone();
                self.preparing.insert(request.clone());
                self.db(
                    window,
                    cx,
                    move |db| {
                        db.set_chat_model(&id, &model)?;
                        Ok((id, model))
                    },
                    move |this, result, window, _| {
                        this.preparing.remove(&request);
                        if this.close_when_idle(window) {
                            return;
                        }
                        match result {
                            Ok((id, model)) => {
                                if let Some(chat) =
                                    this.selected.as_mut().filter(|chat| chat.id == id)
                                {
                                    chat.model = model.clone();
                                }
                                if let Some(chat) =
                                    this.workspace.chats.iter_mut().find(|chat| chat.id == id)
                                {
                                    chat.model = model;
                                }
                            }
                            Err(error) => this.issue = Some(error.to_string()),
                        }
                    },
                );
            }
        } else {
            self.model = Some(model);
        }
        self.composer
            .update(cx, |input, cx| input.focus(window, cx));
        cx.notify();
    }

    fn switch_reply_path(&mut self, path: i64, seq: i64, window: &Window, cx: &mut Context<Self>) {
        let Some(id) = self.chat_request.clone() else {
            return;
        };
        if self.chat_busy(&self.chat_request) {
            return;
        }
        let request = Some(id.clone());
        self.preparing.insert(request.clone());
        self.db(
            window,
            cx,
            move |db| {
                db.switch_path(&id, path)?;
                Ok(id)
            },
            move |this, result, window, cx| {
                this.preparing.remove(&request);
                if this.close_when_idle(window) {
                    return;
                }
                match result {
                    Ok(id) if this.chat_request == request => {
                        this.locations.remove(&id);
                        this.epoch += 1;
                        this.history.reset();
                        this.load_history(id, Some(Location::at(seq)), window, cx);
                    }
                    Ok(_) => {}
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
        cx.notify();
    }

    fn is_idle(&self) -> bool {
        self.live.is_empty()
            && self.preparing.is_empty()
            && !self.draft_saving
            && self.draft_changes.is_empty()
    }

    fn close_when_idle(&self, window: &mut Window) -> bool {
        if self.closing && self.is_idle() {
            window.remove_window();
            return true;
        }
        false
    }

    fn fork(
        &mut self,
        id: Id,
        through: i64,
        model: Option<Model>,
        title: String,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        self.db(
            window,
            cx,
            move |db| db.fork(&id, through, model, &title),
            |this, result, window, cx| match result {
                Ok(chat) => {
                    this.open(Some(chat.id), None, window, cx);
                    this.refresh(window, cx);
                }
                Err(error) => this.issue = Some(error.to_string()),
            },
        );
    }

    fn send(&mut self, turn: Option<Turn>, window: &mut Window, cx: &mut Context<Self>) {
        self.submit(turn, false, window, cx);
    }

    fn current_reply(&self) -> Option<&Live> {
        self.chat_request
            .as_ref()
            .and_then(|chat| self.live.get(chat))
    }

    fn chat_busy(&self, chat: &Option<Id>) -> bool {
        self.preparing.contains(chat) || chat.as_ref().is_some_and(|id| self.live.contains_key(id))
    }

    fn reply_limit_reached(&self) -> bool {
        self.live.len() + self.preparing.len() >= MAX_CONCURRENT_REPLIES
    }

    fn stop_reply(&mut self, cx: &mut Context<Self>) {
        if let Some(live) = self
            .chat_request
            .as_ref()
            .and_then(|chat| self.live.get_mut(chat))
        {
            live.stopping = true;
            live.stop.cancel();
            cx.notify();
        }
    }

    fn submit(
        &mut self,
        turn: Option<Turn>,
        replace_following: bool,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        if self.chat_busy(&self.chat_request)
            || self.reply_limit_reached()
            || self.closing
            || self.draft_reading
            || self.path.is_none()
        {
            return;
        }
        if self.chat_request.is_some() && self.selected.is_none() {
            return;
        }
        let text = self.composer.read(cx).value();
        if turn.is_none()
            && text.trim().is_empty()
            && self.draft.files.is_empty()
            && self.draft.retained.is_empty()
        {
            return;
        }
        let model = self
            .selected
            .as_ref()
            .map(|chat| chat.model.clone())
            .or_else(|| self.model.clone());
        let Some(model) = model else {
            self.open_models(window, cx);
            return;
        };
        let assistant = self
            .workspace
            .assistants
            .iter()
            .find(|a| Some(&a.id) == self.assistant.as_ref())
            .cloned()
            .unwrap_or_default();
        let files = self.draft.files.clone();
        let edit = self.draft.edit;
        let retained = self
            .draft
            .retained
            .iter()
            .map(|(index, _)| *index)
            .collect();
        let consumed = turn.is_none();
        let id = self.chat_request.clone();
        let source = id.clone();
        let source_draft = self.draft_key();
        let project = self.new_project.clone();
        let profile = NewConversation {
            project,
            model,
            assistant,
            options: self.draft.options.clone(),
        };
        self.preparing.insert(source.clone());
        self.issue = None;
        cx.notify();
        self.db(
            window,
            cx,
            move |db| {
                let turn = match turn {
                    Some(turn) => turn,
                    None => {
                        let mut parts = Vec::new();
                        if !text.trim().is_empty() {
                            parts.push(Part::Text(text.to_string()));
                        }
                        for file in files {
                            parts.push(file.read()?);
                        }
                        if let Some(seq) = edit {
                            Turn::Edit {
                                seq,
                                parts,
                                retained,
                                replace_following,
                            }
                        } else {
                            Turn::Send(parts)
                        }
                    }
                };
                db.prepare_with(id.as_deref(), profile, turn)
            },
            move |this, result, window, cx| {
                this.preparing.remove(&source);
                let shown = this.chat_request == source && this.draft_key() == source_draft;
                match result {
                    Ok(prepared) => {
                        if shown {
                            if consumed {
                                this.restore_draft(window, cx);
                            }
                            this.chat_request = Some(prepared.chat.id.clone());
                            this.new_project = None;
                            this.selected = Some(prepared.chat.clone());
                            this.epoch += 1;
                            this.history.reset();
                            this.load_history(prepared.chat.id.clone(), None, window, cx);
                        } else if consumed {
                            let previous = this
                                .drafts
                                .remove(&source_draft)
                                .and_then(|draft| draft.previous)
                                .map(|draft| *draft)
                                .unwrap_or_default();
                            this.draft_changes
                                .insert(source_draft.clone(), previous.clone());
                            this.drafts.insert(source_draft, previous);
                        }
                        this.flush_drafts(window, cx);
                        this.begin(prepared, window, cx);
                        this.refresh(window, cx);
                    }
                    Err(error) => {
                        if this.closing {
                            this.close_when_idle(window);
                        } else if shown {
                            if error.is::<EditNeedsConfirmation>() {
                                this.show_panel(Panel::ReplaceMessages, window, cx);
                            } else {
                                this.issue = Some(error.to_string());
                            }
                        } else if let Some(chat) = source {
                            this.replies.insert(chat, error.to_string());
                        } else {
                            this.issue = Some(error.to_string());
                        }
                    }
                }
            },
        );
    }

    fn begin(&mut self, prepared: Prepared, window: &Window, cx: &mut Context<Self>) {
        let path = self.path.clone().expect("available workspace");
        let id = prepared.chat.id.clone();
        let RunningReply {
            updates,
            task,
            stop,
        } = generation::start(&self.runtime, path, &prepared);
        self.replies.remove(&id);
        if self.closing {
            stop.cancel();
        }
        let live = Live::new(stop, cx);
        let run = live.id.clone();
        self.live.insert(id.clone(), live);
        cx.spawn_in(window, async move |this, cx| {
            while let Ok(mut delta) = updates.recv().await {
                for next in std::iter::from_fn(|| updates.try_recv().ok()).take(7) {
                    delta.text.push_str(&next.text);
                    delta.reasoning.push_str(&next.reasoning);
                }
                if this
                    .update_in(cx, |this, window, cx| {
                        this.delta(&id, &run, delta, window, cx)
                    })
                    .is_err()
                {
                    return;
                }
            }
            let outcome = task
                .await
                .map_err(anyhow::Error::from)
                .and_then(|result| result);
            this.update_in(cx, |this, window, cx| {
                if this.live.get(&id).is_some_and(|live| live.id == run) {
                    this.finish(prepared, outcome, window, cx);
                }
            })
            .ok();
        })
        .detach();
    }

    fn delta(
        &mut self,
        chat: &Id,
        run: &Id,
        delta: Delta,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        if let Some(live) = self.live.get_mut(chat).filter(|live| &live.id == run) {
            live.preview_dirty |= delta.text.contains(['$', '`', '~', ']']);
            live.text.push_str(&delta.text);
            live.reasoning.push_str(&delta.reasoning);
            if let Some(view) = &live.reasoning_view
                && !delta.reasoning.is_empty()
            {
                let text = history::escape_markdown(&delta.reasoning);
                view.update(cx, |view, cx| view.push_str(&text, cx));
            }
            live.view
                .update(cx, |view, cx| view.push_str(&delta.text, cx));
            if self.chat_request.as_ref() == Some(chat) && !self.history.newer {
                self.history.invalidate_tail();
                cx.notify();
            }
        }
        self.preview_live(chat, window, cx);
    }

    fn preview_live(&mut self, chat: &Id, window: &Window, cx: &mut Context<Self>) {
        if self.chat_request.as_ref() != Some(chat) {
            return;
        }
        let Some(live) = self.live.get_mut(chat) else {
            return;
        };
        if !live.preview_dirty || live.preview_pending || live.text.len() > 256 * 1024 {
            return;
        }
        live.preview_pending = true;
        let chat = chat.clone();
        let token = live.id.clone();
        cx.spawn_in(window, async move |view, cx| {
            cx.background_executor()
                .timer(std::time::Duration::from_millis(120))
                .await;
            let Ok(Some((text, dark))) = view.update_in(cx, |this, _, cx| {
                let live = this.live.get_mut(&chat).filter(|live| live.id == token)?;
                live.preview_dirty = false;
                Some((live.text.clone(), cx.theme().is_dark()))
            }) else {
                return;
            };
            let len = text.len();
            let prepared = cx
                .background_spawn(async move { history::prepare_markdown(&text, dark) })
                .await;
            view.update_in(cx, |this, window, cx| {
                let Some(live) = this.live.get_mut(&chat).filter(|live| live.id == token) else {
                    return;
                };
                live.preview_pending = false;
                let (mut markdown, extensions, atoms, _) = prepared;
                if atoms > 0 && cx.theme().is_dark() == dark {
                    markdown.push_str(&live.text[len..]);
                    live.extensions = Some(extensions.parser_revision(len as u64));
                    live.view
                        .update(cx, |view, cx| view.set_text(&markdown, cx));
                    if this.chat_request.as_ref() == Some(&chat) {
                        this.history.invalidate_tail();
                        cx.notify();
                    }
                }
                this.preview_live(&chat, window, cx);
            })
            .ok();
        })
        .detach();
    }

    fn finish(
        &mut self,
        prepared: Prepared,
        result: Result<Outcome>,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        let id = &prepared.chat.id;
        self.live.remove(id);
        if self.closing {
            self.close_when_idle(window);
            return;
        }
        let shown = self.chat_request.as_ref() == Some(id);
        if shown
            && let Some(retry) = &prepared.retry
            && !result
                .as_ref()
                .is_ok_and(|outcome| outcome.message.is_some())
        {
            self.epoch += 1;
            self.history.reset();
            self.load_history(id.clone(), Some(Location::at(retry.seq)), window, cx);
        }
        match result {
            Ok(outcome) => {
                let completed = !outcome.cancelled && outcome.issue.is_none();
                if let Some(issue) = outcome.issue {
                    self.replies.insert(id.clone(), issue);
                }
                if let Some(message) = outcome.message {
                    if completed && let Some((previous, question)) = prepared.first_question {
                        self.auto_title(
                            prepared.chat.clone(),
                            previous,
                            question,
                            message.text(),
                            window,
                            cx,
                        );
                    }
                    if shown && !self.history.newer {
                        self.history.finish_live(Some(message));
                    }
                } else if shown {
                    self.history.finish_live(None);
                }
            }
            Err(error) => {
                self.replies.insert(id.clone(), error.to_string());
                if shown {
                    self.history.finish_live(None);
                }
            }
        }
        cx.notify();
    }

    fn auto_title(
        &mut self,
        chat: Chat,
        previous: String,
        question: String,
        answer: String,
        window: &Window,
        cx: &mut Context<Self>,
    ) {
        if answer.trim().is_empty() || self.title_jobs.len() >= 8 {
            return;
        }
        let cancel = CancellationToken::new();
        self.title_jobs.insert(chat.id.clone(), cancel.clone());
        let id = chat.id.clone();
        self.request_title(
            chat,
            question.clone(),
            answer,
            window,
            cx,
            move |this, title, window, cx| {
                this.title_jobs.remove(&id);
                if cancel.is_cancelled() {
                    return;
                }
                if let Ok(title) = title {
                    let chat_id = id.clone();
                    this.db(
                        window,
                        cx,
                        move |store| {
                            Ok(store
                                .apply_title(&chat_id, &previous, &question, &title)?
                                .then_some(title))
                        },
                        move |this, result, window, cx| {
                            if let Ok(Some(title)) = result {
                                if let Some(chat) = &mut this.selected
                                    && chat.id == id
                                {
                                    chat.title = title;
                                }
                                this.refresh(window, cx);
                            }
                        },
                    );
                }
            },
        );
    }

    fn request_title(
        &mut self,
        chat: Chat,
        question: String,
        answer: String,
        window: &Window,
        cx: &mut Context<Self>,
        done: impl FnOnce(&mut Self, Result<String>, &mut Window, &mut Context<Self>) + 'static,
    ) {
        let Some(path) = self.path.clone() else {
            return;
        };
        let chinese = self.zh();
        let thread = self.runtime.spawn(async move {
            let provider_id = chat.model.provider;
            let (provider, secret) = tokio::task::spawn_blocking(move || {
                Ok::<_, anyhow::Error>((
                    Store::open(&path)?.provider(&provider_id)?,
                    read_secret(&format!("provider:{provider_id}"))?,
                ))
            })
            .await??;
            generation::suggest_title(
                &provider,
                &chat.model.name,
                &secret,
                &question,
                &answer,
                chinese,
            )
            .await
        });
        cx.spawn_in(window, async move |this, cx| {
            let result = thread
                .await
                .map_err(anyhow::Error::from)
                .and_then(|result| result);
            this.update_in(cx, |this, window, cx| {
                done(this, result, window, cx);
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    fn attach(&mut self, window: &Window, cx: &mut Context<Self>) {
        let epoch = self.epoch;
        let picker = cx.prompt_for_paths(PathPromptOptions {
            files: true,
            directories: false,
            multiple: true,
            prompt: None,
        });
        cx.spawn_in(window, async move |this, cx| {
            let result = picker.await;
            this.update_in(cx, |this, window, cx| {
                if this.epoch != epoch {
                    return;
                }
                match result {
                    Ok(Ok(Some(files))) => {
                        this.draft
                            .files
                            .extend(files.into_iter().map(Attachment::File));
                        this.draft_changed(window, cx);
                    }
                    Ok(Err(error)) => this.issue = Some(error.to_string()),
                    _ => {}
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    fn export(&mut self, window: &Window, cx: &mut Context<Self>) {
        let Some(chat) = self.selected.clone() else {
            return;
        };
        self.export_chat(chat, window, cx);
    }

    fn export_chat(&mut self, chat: Chat, window: &Window, cx: &mut Context<Self>) {
        let id = chat.id;
        let base: String = chat
            .title
            .chars()
            .map(|c| {
                if c.is_control() || "<>:\"/\\|?*".contains(c) {
                    '_'
                } else {
                    c
                }
            })
            .collect();
        let filename = format!("{}.md", base.trim_end_matches([' ', '.']));
        let directory = directories::UserDirs::new()
            .and_then(|d| d.document_dir().map(ToOwned::to_owned))
            .unwrap_or_else(std::env::temp_dir);
        let pickup = cx.prompt_for_new_path(&directory, Some(&filename));
        cx.spawn_in(window, async move |this, cx| {
            if let Ok(Ok(Some(path))) = pickup.await {
                this.update_in(cx, |this, window, cx| {
                    this.db(
                        window,
                        cx,
                        move |db| {
                            let parent = path.parent().context("Missing export directory")?;
                            let mut file = tempfile::NamedTempFile::new_in(parent)?;
                            db.export(&id, file.as_file_mut())?;
                            file.persist(path)?;
                            Ok(())
                        },
                        |this, result, _, _| {
                            if let Err(error) = result {
                                this.issue = Some(error.to_string());
                            }
                        },
                    )
                })
                .ok();
            }
        })
        .detach();
    }

    fn toggle_sidebar(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        if Self::compact(window) {
            if self.sidebar_overlay {
                self.close_sidebar(window, cx);
                return;
            }
            self.sidebar_overlay = true;
            self.sidebar_focus.focus(window, cx);
        } else {
            self.sidebar = !self.sidebar;
        }
        cx.notify();
    }

    fn close_sidebar(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.sidebar_overlay = false;
        self.sidebar_toggle.focus(window, cx);
        cx.notify();
    }

    fn compact(window: &Window) -> bool {
        window.viewport_size().width < theme::SIDEBAR_BREAKPOINT.to_pixels(window.rem_size())
    }

    fn render_sidebar(&self, overlay: bool, cx: &mut Context<Self>) -> Div {
        let theme = cx.theme();
        let list = div()
            .id("conversations")
            .flex_1()
            .min_h_0()
            .px_2()
            .overflow_y_scroll();
        let list = list
            .children(
                self.workspace
                    .chats
                    .iter()
                    .enumerate()
                    .map(|(index, chat)| {
                        let id = chat.id.clone();
                        let selected = self.chat_request.as_ref() == Some(&id);
                        let title = if chat.title.is_empty() {
                            self.t("New conversation", "新对话").into()
                        } else {
                            chat.title.clone()
                        };
                        let chat_menu = chat.clone();
                        let replying = self.live.contains_key(&id);
                        let preparing = self.preparing.contains(&Some(id.clone()));
                        let row =
                            hrow()
                                .id(SharedString::from(id.clone()))
                                .rounded_md()
                                .when(selected, |row| row.bg(theme.sidebar_accent))
                                .child(
                                    Button::new("open")
                                        .small()
                                        .ghost()
                                        .selected(selected)
                                        .accessibility_label(title.clone())
                                        .flex_1()
                                        .min_w_0()
                                        .tooltip(title.clone())
                                        .child(
                                            hrow()
                                                .w_full()
                                                .gap_2()
                                                .child(
                                                    Icon::default()
                                                        .path(if chat.pinned {
                                                            "icons/pin.svg"
                                                        } else {
                                                            "icons/message-square.svg"
                                                        })
                                                        .small()
                                                        .text_color(theme.muted_foreground),
                                                )
                                                .child(
                                                    div()
                                                        .min_w_0()
                                                        .truncate()
                                                        .when(selected, |text| text.font_semibold())
                                                        .child(title),
                                                ),
                                        )
                                        .on_click(cx.listener(move |this, _, window, cx| {
                                            this.open(Some(id.clone()), None, window, cx)
                                        })),
                                )
                                .child(
                                    div()
                                        .text_xs()
                                        .text_color(theme.muted_foreground)
                                        .when(replying, |label| {
                                            label.child(self.t("Replying", "回复中"))
                                        })
                                        .when(!replying && preparing, |label| {
                                            label.child(self.t("Working", "处理中"))
                                        }),
                                )
                                .child(
                                    self.conversation_menu(
                                        icon_button(
                                            "chat-menu",
                                            IconName::Ellipsis,
                                            self.t("Conversation actions", "对话操作"),
                                        )
                                        .accessibility_label(format!(
                                            "{}: {}",
                                            self.t("Conversation actions", "对话操作"),
                                            chat.title,
                                        )),
                                        chat_menu,
                                        cx,
                                    ),
                                );
                        let starts_group =
                            index == 0 || self.workspace.chats[index - 1].pinned != chat.pinned;
                        vcol()
                            .when(starts_group, |col| {
                                col.child(
                                    div()
                                        .px_2()
                                        .pt_3()
                                        .pb_1()
                                        .text_xs()
                                        .font_medium()
                                        .text_color(theme.muted_foreground)
                                        .child(if chat.pinned {
                                            self.t("Pinned", "置顶")
                                        } else {
                                            self.t("Recent", "最近")
                                        }),
                                )
                            })
                            .child(row)
                    }),
            )
            .when(
                !self.workspace.chats.is_empty() && self.workspace.chats.len().is_multiple_of(64),
                |list| {
                    list.child(
                        button("more-chats", self.t("Load more", "加载更多"))
                            .disabled(self.side_loading)
                            .on_click(
                                cx.listener(|this, _, window, cx| this.more_chats(window, cx)),
                            ),
                    )
                },
            );
        vcol()
            .w(theme::SIDEBAR_WIDTH)
            .flex_shrink_0()
            .h_full()
            .border_r_1()
            .border_color(theme.sidebar_border)
            .bg(theme.sidebar)
            .child(
                hrow()
                    .h_12()
                    .px_4()
                    .flex_shrink_0()
                    .gap_2()
                    .child(div().flex_1().font_semibold().child("ChatQuay"))
                    .when(overlay, |row| {
                        row.child(
                            icon_button(
                                "close-sidebar",
                                IconName::PanelLeft,
                                self.t("Hide sidebar", "隐藏侧栏"),
                            )
                            .on_click(
                                cx.listener(|this, _, window, cx| this.toggle_sidebar(window, cx)),
                            ),
                        )
                    }),
            )
            .child(
                vcol()
                    .px_2()
                    .pb_2()
                    .gap_1()
                    .child(
                        sidebar_button("new-chat", IconName::Plus, self.t("New chat", "新对话"))
                            .outline()
                            .tooltip_with_action(self.t("New chat", "新对话"), &NewChat, None)
                            .on_click(
                                cx.listener(|this, _, window, cx| {
                                    this.open(None, None, window, cx)
                                }),
                            ),
                    )
                    .child(
                        sidebar_button("search", IconName::Search, self.t("Search", "搜索"))
                            .debug_selector(|| "sidebar-search".into())
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.open_conversation_search(window, cx)
                            })),
                    )
                    .child(
                        sidebar_button("projects", IconName::Folder, self.t("Projects", "项目"))
                            .debug_selector(|| "sidebar-projects".into())
                            .disabled(self.path.is_none())
                            .on_click(cx.listener(|this, _, window, cx| {
                                this.show_panel(Panel::Projects, window, cx);
                            })),
                    ),
            )
            .child(list)
            .child(
                hrow()
                    .border_t_1()
                    .border_color(theme.sidebar_border)
                    .p_2()
                    .child(
                        sidebar_button(
                            "settings",
                            IconName::Settings,
                            self.t("Settings…", "设置…"),
                        )
                        .flex_1()
                        .tooltip_with_action(self.t("Settings", "设置"), &OpenSettings, None)
                        .on_click(
                            cx.listener(|this, _, window, cx| this.open_settings(window, cx)),
                        ),
                    ),
            )
    }

    fn composer(
        &self,
        window: &Window,
        popover: Option<AnyElement>,
        cx: &mut Context<Self>,
    ) -> Div {
        let theme = cx.theme().clone();
        let focused = self.composer.read(cx).focus_handle(cx).is_focused(window);
        let project = self
            .selected
            .as_ref()
            .and_then(|chat| chat.project.as_ref())
            .or(self.new_project.as_ref())
            .and_then(|id| {
                self.workspace
                    .projects
                    .iter()
                    .find(|project| project.id == *id)
            });
        let preparing = self.preparing.contains(&self.chat_request)
            || self.draft_reading
            || self.path.is_none();
        let composer = Textarea::new(&self.composer)
            .appearance(false)
            .bordered(false)
            .disabled(preparing)
            .aria_label(self.t("Message", "消息"))
            .on_paste({
                let view = cx.weak_entity();
                move |clipboard, window, cx| {
                    let files: Vec<_> = clipboard
                        .entries
                        .iter()
                        .flat_map(|item| match item {
                            ClipboardEntry::Image(image) => {
                                vec![Attachment::Clipboard(Arc::new(image.clone()))]
                            }
                            ClipboardEntry::ExternalPaths(paths) => paths
                                .paths()
                                .iter()
                                .cloned()
                                .map(Attachment::File)
                                .collect(),
                            _ => Vec::new(),
                        })
                        .collect();
                    let consumed = !files.is_empty();
                    if consumed {
                        view.update(cx, |this, cx| {
                            this.draft.files.extend(files);
                            this.draft_changed(window, cx);
                            cx.notify();
                        })
                        .ok();
                    }
                    consumed
                }
            });
        let empty_providers = self.workspace.providers.is_empty();
        let model = self.current_model().and_then(|model| {
            self.workspace
                .providers
                .iter()
                .find(|provider| provider.id == model.provider)
                .map(|provider| (model, provider))
        });
        let model_label = model
            .map(|(model, _)| model.name.as_str())
            .unwrap_or_else(|| {
                if empty_providers {
                    self.t("Add provider…", "添加服务商…")
                } else {
                    self.t("Choose model", "选择模型")
                }
            })
            .to_owned();
        let model_tooltip = model
            .map(|(model, provider)| format!("{} · {}", model.name, provider.name))
            .unwrap_or_else(|| model_label.clone());
        let has_message = !self.composer.read(cx).value().trim().is_empty()
            || !self.draft.files.is_empty()
            || !self.draft.retained.is_empty();
        let send_label = if self.draft.edit.is_some() {
            self.t("Send edit", "发送修改")
        } else {
            self.t("Send", "发送")
        };
        let send = match self.current_reply() {
            Some(live) => icon("stop", IconName::Square)
                .outline()
                .label(if live.stopping {
                    self.t("Stopping…", "正在停止…")
                } else {
                    self.t("Stop", "停止")
                })
                .disabled(live.stopping)
                .on_click(cx.listener(|this, _, _, cx| this.stop_reply(cx))),
            None => Button::new("send")
                .small()
                .primary()
                .icon(IconName::ArrowUp)
                .label(send_label)
                .tooltip(if self.reply_limit_reached() {
                    self.t("Two replies are in progress", "已有两条回复正在生成")
                } else if cfg!(target_os = "macos") {
                    "⌘↵"
                } else {
                    "Ctrl+Enter"
                })
                .disabled(preparing || !has_message || self.reply_limit_reached())
                .on_click(cx.listener(|this, _, window, cx| this.send(None, window, cx))),
        };
        conversation_column()
            .pb_4()
            .gap_3()
            .when(self.chat_request.is_none() && self.path.is_some(), |col| {
                col.child(
                    hrow()
                        .justify_between()
                        .gap_3()
                        .pb_1()
                        .child(
                            div()
                                .text_2xl()
                                .font_semibold()
                                .child(self.t("New chat", "新对话")),
                        )
                        .when(!self.workspace.assistants.is_empty(), |row| {
                            let assistant = self
                                .assistant_name()
                                .unwrap_or(self.t("Default assistant", "默认助手"))
                                .to_owned();
                            row.child(
                                Button::new("assistant")
                                    .small()
                                    .ghost()
                                    .dropdown_caret(true)
                                    .icon(Icon::default().path("icons/bot.svg"))
                                    .min_w_0()
                                    .max_w(rems(15.))
                                    .accessibility_label(assistant.clone())
                                    .tooltip(self.t("Choose assistant…", "选择助手…"))
                                    .child(div().min_w_0().truncate().child(assistant))
                                    .on_click(cx.listener(|this, _, window, cx| {
                                        this.show_panel(Panel::Assistants, window, cx);
                                    })),
                            )
                        }),
                )
            })
            .when_some(
                self.issue.as_deref().or_else(|| {
                    self.chat_request
                        .as_ref()
                        .and_then(|id| self.replies.get(id))
                        .map(String::as_str)
                }),
                |col, issue| {
                    col.child(
                        div()
                            .text_color(theme.danger)
                            .text_sm()
                            .child(i18n::issue(issue, self.zh()).into_owned()),
                    )
                },
            )
            .child(
                vcol()
                    .id("composer-frame")
                    .debug_selector(|| "composer-frame".into())
                    .relative()
                    .p_3()
                    .gap_2()
                    .rounded(theme.radius_lg)
                    .border_1()
                    .border_color(if focused { theme.ring } else { theme.input })
                    .bg(theme.group_box)
                    .when_some(project, |col, project| {
                        let id = project.id.clone();
                        col.child(
                            hrow().child(
                                button("composer-project", project.name.clone())
                                    .icon(IconName::Folder)
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        this.open_project(id.clone(), window, cx);
                                    })),
                            ),
                        )
                    })
                    .when(!preparing, |col| {
                        col.on_drop(cx.listener(|this, files: &ExternalPaths, window, cx| {
                            this.draft
                                .files
                                .extend(files.paths().iter().cloned().map(Attachment::File));
                            this.draft_changed(window, cx);
                            cx.notify();
                        }))
                    })
                    .when(self.draft.edit.is_some(), |col| {
                        col.child(
                            hrow()
                                .justify_between()
                                .px_1()
                                .child(self.t("Editing message", "正在编辑消息"))
                                .child(
                                    button("cancel-edit", self.t("Cancel", "取消"))
                                        .disabled(preparing)
                                        .on_click(cx.listener(|this, _, window, cx| {
                                            this.restore_draft(window, cx)
                                        })),
                                ),
                        )
                    })
                    .when(
                        !self.draft.files.is_empty() || !self.draft.retained.is_empty(),
                        |col| {
                            col.child(
                                hrow()
                                    .id("draft-attachments")
                                    .flex_wrap()
                                    .gap_1()
                                    .max_h(rems(5.))
                                    .overflow_y_scroll()
                                    .children(self.draft.retained.iter().map(|(index, name)| {
                                        let index = *index;
                                        button(("retained", index), format!("{name} ×"))
                                            .on_click(cx.listener(move |this, _, window, cx| {
                                                this.draft.retained.retain(|(i, _)| *i != index);
                                                this.draft_changed(window, cx);
                                                cx.notify();
                                            }))
                                            .disabled(preparing)
                                    }))
                                    .children(self.draft.files.iter().enumerate().map(
                                        |(i, file)| {
                                            button(
                                                ("attachment", i),
                                                format!("{} ×", file.name(self.zh())),
                                            )
                                            .on_click(cx.listener(move |this, _, window, cx| {
                                                if i < this.draft.files.len() {
                                                    this.draft.files.remove(i);
                                                    this.draft_changed(window, cx);
                                                }
                                                cx.notify();
                                            }))
                                            .disabled(preparing)
                                        },
                                    )),
                            )
                        },
                    )
                    .child(composer)
                    .child(
                        hrow()
                            .gap_2()
                            .border_t_1()
                            .border_color(theme.border)
                            .pt_2()
                            .child(
                                hrow()
                                    .gap_1()
                                    .flex_shrink_0()
                                    .child(
                                        Button::new("attach")
                                            .small()
                                            .ghost()
                                            .icon(Icon::default().path("icons/paperclip.svg"))
                                            .accessibility_label(
                                                self.t("Attach files…", "添加附件…"),
                                            )
                                            .tooltip(self.t("Attach files…", "添加附件…"))
                                            .disabled(preparing)
                                            .on_click(cx.listener(|this, _, window, cx| {
                                                this.attach(window, cx)
                                            })),
                                    )
                                    .child(
                                        button("chat-tools", self.tools_label())
                                            .icon(
                                                Icon::default()
                                                    .path("icons/sliders-horizontal.svg"),
                                            )
                                            .aria_expanded(matches!(
                                                self.panel,
                                                Some(Panel::Tools(_))
                                            ))
                                            .selected(matches!(self.panel, Some(Panel::Tools(_))))
                                            .disabled(preparing)
                                            .on_click(cx.listener(|this, _, window, cx| {
                                                this.show_panel(
                                                    Panel::Tools(
                                                        this.conversation_options().clone(),
                                                    ),
                                                    window,
                                                    cx,
                                                );
                                            })),
                                    ),
                            )
                            .child(
                                hrow()
                                    .gap_1()
                                    .flex_1()
                                    .min_w_0()
                                    .justify_end()
                                    .child(
                                        Button::new("model")
                                            .small()
                                            .ghost()
                                            .when(empty_providers, |button| {
                                                button.outline().icon(IconName::Plus)
                                            })
                                            .dropdown_caret(!empty_providers)
                                            .min_w_0()
                                            .max_w(rems(16.))
                                            .tooltip_with_action(
                                                model_tooltip.clone(),
                                                &SelectModel,
                                                Some("ChatQuay"),
                                            )
                                            .accessibility_label(model_tooltip)
                                            .child(div().min_w_0().truncate().child(model_label))
                                            .aria_expanded(matches!(
                                                self.panel,
                                                Some(Panel::Models(_))
                                            ))
                                            .selected(matches!(self.panel, Some(Panel::Models(_))))
                                            .disabled(preparing)
                                            .debug_selector(|| "composer-model".into())
                                            .on_click(cx.listener(|this, _, window, cx| {
                                                this.open_models(window, cx)
                                            })),
                                    )
                                    .child(send.flex_shrink_0()),
                            ),
                    )
                    .when_some(popover, |col, panel| {
                        col.child(
                            div()
                                .absolute()
                                .bottom(relative(1.))
                                .right_0()
                                .mb_2()
                                .w_full()
                                .max_w(rems(27.))
                                .child(panel),
                        )
                    }),
            )
    }
}

impl Render for Desktop {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let theme = cx.theme().clone();
        let compact = Self::compact(window);
        let docked_sidebar = !compact && self.sidebar;
        let overlay_sidebar = compact && self.sidebar_overlay;
        let starting_chat = self.chat_request.is_none();
        let attached_to_composer = matches!(self.panel, Some(Panel::Tools(_) | Panel::Models(_)));
        let panel = self.render_panel(window, cx);
        let (popover, overlay) = if attached_to_composer {
            (panel, None)
        } else {
            (None, panel)
        };
        let title = self
            .selected
            .as_ref()
            .map(|c| c.title.as_str())
            .filter(|s| !s.is_empty())
            .unwrap_or_else(|| {
                if self.path.is_none() && self.issue.is_none() {
                    self.t("Opening workspace…", "正在打开工作区…")
                } else {
                    self.t("New conversation", "新对话")
                }
            })
            .to_owned();
        let chat = self.selected.clone();
        let header = hrow()
            .h_12()
            .px_4()
            .gap_2()
            .flex_shrink_0()
            .border_b_1()
            .border_color(theme.border)
            .child(
                icon_button(
                    "sidebar-toggle",
                    IconName::PanelLeft,
                    self.t("Toggle sidebar", "切换侧栏"),
                )
                .track_focus(&self.sidebar_toggle)
                .tooltip_with_action(self.t("Toggle sidebar", "切换侧栏"), &ToggleSidebar, None)
                .debug_selector(|| "sidebar-toggle".into())
                .on_click(cx.listener(|this, _, window, cx| this.toggle_sidebar(window, cx))),
            )
            .when(!docked_sidebar, |row| {
                row.child(
                    icon_button("header-search", IconName::Search, self.t("Search", "搜索"))
                        .on_click(cx.listener(|this, _, window, cx| {
                            this.open_conversation_search(window, cx)
                        })),
                )
            })
            .child(
                div()
                    .flex_1()
                    .min_w_0()
                    .truncate()
                    .font_semibold()
                    .when(!starting_chat || self.path.is_none(), |text| {
                        text.child(title)
                    }),
            )
            .when_some(chat, |row, chat| {
                row.child(
                    self.conversation_menu(
                        icon_button(
                            "chat-actions",
                            IconName::Ellipsis,
                            self.t("Conversation actions", "对话操作"),
                        )
                        .debug_selector(|| "chat-actions".into()),
                        chat,
                        cx,
                    ),
                )
            });
        hrow()
            .relative()
            .size_full()
            .items_stretch()
            .bg(theme.background)
            .text_color(theme.foreground)
            .font_family(theme.font_family.clone())
            .text_sm()
            .key_context("ChatQuay")
            .on_action(
                cx.listener(|this, _: &NewChat, window, cx| this.open(None, None, window, cx)),
            )
            .on_action(cx.listener(|this, _: &Search, window, cx| this.open_search(window, cx)))
            .on_action(cx.listener(|this, _: &ToggleSidebar, window, cx| {
                this.toggle_sidebar(window, cx);
            }))
            .on_action(cx.listener(|this, _: &OpenSettings, window, cx| {
                this.open_settings(window, cx);
            }))
            .on_action(cx.listener(|this, _: &SelectModel, window, cx| {
                if this.panel.is_none() || matches!(this.panel, Some(Panel::Models(_))) {
                    this.open_models(window, cx);
                }
            }))
            .on_action(cx.listener(|this, _: &ClosePanel, window, cx| {
                if this.panel.is_some() {
                    this.close_panel(window, cx);
                } else if this.sidebar_overlay {
                    this.close_sidebar(window, cx);
                }
            }))
            .when(docked_sidebar, |row| {
                row.child(self.render_sidebar(false, cx))
            })
            .child(
                vcol()
                    .size_full()
                    .min_w_0()
                    .flex_1()
                    .child(header)
                    .when(!starting_chat, |col| col.child(self.render_history(cx)))
                    .when(
                        !self.chat_busy(&self.chat_request)
                            && !self.reply_limit_reached()
                            && self.history.awaits_answer(),
                        |col| {
                            col.child(
                                hrow().justify_center().pb_2().child(
                                    button(
                                        "continue",
                                        self.t("Answer with selected model", "用所选模型回答"),
                                    )
                                    .on_click(cx.listener(
                                        |this, _, window, cx| {
                                            this.send(Some(Turn::Continue), window, cx)
                                        },
                                    )),
                                ),
                            )
                        },
                    )
                    .child(
                        vcol()
                            .when(starting_chat, |col| col.flex_1().justify_center())
                            .child(self.composer(window, popover, cx)),
                    ),
            )
            .when(overlay_sidebar, |row| {
                row.child(
                    hrow()
                        .absolute()
                        .inset_0()
                        .items_stretch()
                        .occlude()
                        .bg(theme.overlay)
                        .child(
                            self.render_sidebar(true, cx)
                                .occlude()
                                .track_focus(&self.sidebar_focus)
                                .focus_trap("sidebar-overlay", &self.sidebar_focus),
                        )
                        .child(div().id("sidebar-backdrop").flex_1().on_click(
                            cx.listener(|this, _, window, cx| this.close_sidebar(window, cx)),
                        )),
                )
            })
            .when_some(overlay, |row, panel| row.child(panel))
    }
}

fn tr(chinese: bool, en: &'static str, zh: &'static str) -> &'static str {
    if chinese { zh } else { en }
}

fn hrow() -> Div {
    div().flex().items_center()
}
fn vcol() -> Div {
    div().flex().flex_col()
}

fn conversation_column() -> Div {
    vcol().w_full().max_w(theme::READING_WIDTH).mx_auto().px_5()
}

fn button(id: impl Into<ElementId>, label: impl Into<SharedString>) -> Button {
    Button::new(id).small().ghost().label(label)
}

fn sidebar_button(id: &'static str, glyph: IconName, name: &'static str) -> Button {
    Button::new(id).ghost().accessibility_label(name).child(
        hrow()
            .w_full()
            .gap_2()
            .child(Icon::new(glyph).small())
            .child(div().child(name)),
    )
}

fn icon(id: impl Into<ElementId>, icon: IconName) -> Button {
    Button::new(id).small().ghost().icon(icon)
}

fn icon_button(id: impl Into<ElementId>, glyph: IconName, name: &'static str) -> Button {
    icon(id, glyph).accessibility_label(name).tooltip(name)
}

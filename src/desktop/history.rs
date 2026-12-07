use std::{
    collections::{HashMap, HashSet},
    ops::Range,
    time::Duration,
};

use chatquay::{rich, store::PAGE};
use gpui_kit::{
    base::text::{
        InlineElement, InlineRenderContext, MarkdownNode, MarkdownParseContext, MarkdownPlugin,
        SelectionFormat, markdown_ast,
    },
    component::text::TextView,
};

use super::*;

const HISTORY_WINDOW: usize = 256;
const RICH_ROWS: usize = 40;
const RICH_WORKERS: usize = 2;
const RICH_BYTES: usize = 64 * 1024 * 1024;

pub struct History {
    pub list: ListState,
    rows: Vec<Arc<Message>>,
    older: bool,
    pub newer: bool,
    paging: bool,
    loading: bool,
    live: bool,
    visible: Range<usize>,
    rich: HashMap<i64, RowBody>,
    pending: HashSet<(u64, i64)>,
    failed: HashSet<i64>,
    revision: u64,
    render_queue: HashSet<usize>,
    render_scheduled: bool,
    pending_answer: Option<Message>,
    highlighted: Option<(i64, Task<()>)>,
}

pub struct Page {
    rows: Vec<Message>,
    older: bool,
    newer: bool,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub(super) struct Location {
    pub seq: i64,
    offset: Pixels,
    highlight: bool,
}

impl Location {
    pub(super) fn at(seq: i64) -> Self {
        Self {
            seq,
            offset: px(0.),
            highlight: false,
        }
    }

    pub(super) fn search(seq: i64) -> Self {
        Self {
            seq,
            offset: px(0.),
            highlight: true,
        }
    }
}

impl History {
    pub fn new(view: WeakEntity<Desktop>) -> Self {
        let list = ListState::new(0, ListAlignment::Bottom, px(400.));
        list.set_scroll_handler(move |event, window, cx| {
            let view = view.clone();
            let visible = event.visible_range.clone();
            window.defer(cx, move |window, cx| {
                view.update(cx, |view, cx| view.scrolled(visible, window, cx))
                    .ok();
            });
        });
        Self {
            list,
            rows: Vec::new(),
            older: false,
            newer: false,
            paging: false,
            loading: false,
            live: false,
            visible: 0..0,
            rich: HashMap::new(),
            pending: HashSet::new(),
            failed: HashSet::new(),
            revision: 0,
            render_queue: HashSet::new(),
            render_scheduled: false,
            pending_answer: None,
            highlighted: None,
        }
    }

    pub fn read(store: &Store, id: &str, locate: Option<i64>) -> Result<Page> {
        let boundary = locate.unwrap_or(i64::MAX);
        let mut rows = store.timeline(id, boundary, false, PAGE + 1)?;
        let older = rows.len() > PAGE;
        if older {
            rows.remove(0);
        }
        let mut newer = false;
        if let Some(seq) = locate {
            let mut tail = store.timeline(id, seq.saturating_sub(1), true, PAGE + 1)?;
            newer = tail.len() > PAGE;
            tail.truncate(PAGE);
            rows.extend(tail);
        }
        Ok(Page { rows, older, newer })
    }

    pub fn clear_rich(&mut self) {
        self.revision += 1;
        self.rich.clear();
        self.failed.clear();
        self.list.remeasure();
    }

    pub fn reset(&mut self) {
        self.list.reset(0);
        self.rows.clear();
        self.older = false;
        self.newer = false;
        self.live = false;
        self.paging = false;
        self.loading = true;
        self.visible = 0..0;
        self.render_queue.clear();
        self.pending_answer = None;
        self.highlighted = None;
        self.clear_rich();
    }

    pub fn replace(
        &mut self,
        page: Page,
        locate: Option<Location>,
        live: bool,
        cx: &mut Context<Desktop>,
    ) {
        self.rows = page.rows.into_iter().map(Arc::new).collect();
        self.older = page.older;
        self.newer = page.newer;
        self.loading = false;
        if let Some(answer) = self.pending_answer.take()
            && !self.newer
            && self.rows.last().is_none_or(|last| last.seq < answer.seq)
        {
            self.rows.push(Arc::new(answer));
        }
        self.live = live && !self.newer;
        self.list.reset(self.rows.len() + usize::from(self.live));
        if let Some(location) = locate
            && let Some(index) = self
                .rows
                .iter()
                .position(|message| message.seq == location.seq)
        {
            self.list.set_follow_mode(FollowMode::Normal);
            self.list.scroll_to(ListOffset {
                item_ix: index,
                offset_in_item: location.offset,
            });
            if location.highlight {
                self.highlighted = Some((
                    location.seq,
                    cx.spawn(async move |view, cx| {
                        cx.background_executor().timer(Duration::from_secs(2)).await;
                        view.update(cx, |view, cx| {
                            view.history.highlighted = None;
                            cx.notify();
                        })
                        .ok();
                    }),
                ));
            }
        } else {
            self.list.set_follow_mode(FollowMode::Tail);
        }
    }

    pub(super) fn location(&self) -> Option<Location> {
        if self.loading || self.list.is_following_tail() {
            return None;
        }
        let anchor = self.list.logical_scroll_top();
        self.rows.get(anchor.item_ix).map(|row| Location {
            seq: row.seq,
            offset: anchor.offset_in_item,
            highlight: false,
        })
    }

    pub(super) fn highlights(&self, seq: i64) -> bool {
        self.highlighted
            .as_ref()
            .is_some_and(|(target, _)| *target == seq)
    }

    pub fn finish_live(&mut self, message: Option<Message>) {
        if self.loading {
            self.pending_answer = message;
            return;
        }
        let last = self.rows.len();
        let insert = message.is_some();
        if let Some(message) = message {
            if self.rows.last().is_some_and(|last| last.seq >= message.seq) {
                return;
            }
            self.rows.push(Arc::new(message));
        }
        // Replacing the live row keeps its logical position, including when
        // the user has scrolled away from the tail.
        if self.live && insert {
            self.list.remeasure_items(last..last + 1);
        } else {
            self.list
                .splice(last..last + usize::from(self.live), usize::from(insert));
        }
        self.live = false;
    }

    pub fn invalidate_tail(&self) {
        if self.live {
            let last = self.rows.len();
            self.list.remeasure_items(last..last + 1);
        }
    }

    pub fn awaits_answer(&self) -> bool {
        !self.loading
            && !self.newer
            && !self.live
            && self.rows.last().is_some_and(|row| row.role == Role::User)
    }

    fn integrate(&mut self, mut page: Vec<Message>, newer: bool, live: bool) {
        let more = page.len() > PAGE;
        if more {
            if newer {
                page.pop();
            } else {
                page.remove(0);
            }
        }
        let count = page.len();
        if newer {
            self.newer = more;
            let start = self.rows.len();
            self.live = live && !more;
            self.list
                .splice(start..start, count + usize::from(self.live));
            self.rows.extend(page.into_iter().map(Arc::new));
        } else {
            self.older = more;
            self.list.splice(0..0, count);
            self.rows.splice(0..0, page.into_iter().map(Arc::new));
            self.visible = self.visible.start + count..self.visible.end + count;
        }
        let excess = self.rows.len().saturating_sub(HISTORY_WINDOW);
        if excess > 0 {
            if newer {
                self.rows.drain(..excess);
                self.list.splice(0..excess, 0);
                self.visible = self.visible.start.saturating_sub(excess)
                    ..self.visible.end.saturating_sub(excess);
                self.older = true;
            } else {
                let end = self.rows.len() - excess;
                self.list.set_follow_mode(FollowMode::Normal);
                self.list
                    .splice(end..self.rows.len() + usize::from(self.live), 0);
                self.rows.truncate(end);
                self.newer = true;
                self.live = false;
            }
        }
        let rows = &self.rows;
        self.rich
            .retain(|seq, _| rows.binary_search_by_key(seq, |m| m.seq).is_ok());
        self.failed
            .retain(|seq| rows.binary_search_by_key(seq, |m| m.seq).is_ok());
    }
}

impl Desktop {
    fn scrolled(&mut self, visible: Range<usize>, window: &Window, cx: &mut Context<Self>) {
        if self.history.visible == visible && self.history.paging {
            return;
        }
        self.history.visible = visible.clone();
        if self.history.older && visible.start < 6 {
            self.page(false, window, cx);
        } else if self.history.newer && visible.end + 6 >= self.history.rows.len() {
            self.page(true, window, cx);
        }
        cx.notify();
    }

    pub(super) fn page(&mut self, newer: bool, window: &Window, cx: &mut Context<Self>) {
        if self.history.paging || self.history.loading {
            return;
        }
        let edge = if newer {
            self.history.rows.last()
        } else {
            self.history.rows.first()
        };
        let Some((id, boundary)) = self.chat_request.clone().zip(edge.map(|m| m.seq)) else {
            return;
        };
        self.history.paging = true;
        let epoch = self.epoch;
        let chat = id.clone();
        self.db(
            window,
            cx,
            move |store| store.timeline(&id, boundary, newer, PAGE + 1),
            move |this, result, _, _| {
                if this.epoch != epoch {
                    return;
                }
                this.history.paging = false;
                match result {
                    Ok(page) => this
                        .history
                        .integrate(page, newer, this.live.contains_key(&chat)),
                    Err(error) => this.issue = Some(error.to_string()),
                }
            },
        );
    }

    fn request_rich(&mut self, row: Arc<Message>, window: &Window, cx: &mut Context<Self>) {
        let revision = self.history.revision;
        let seq = row.seq;
        if self.history.pending.len() >= RICH_WORKERS
            || self.history.rich.contains_key(&seq)
            || self.history.failed.contains(&seq)
            || !self.history.pending.insert((revision, seq))
        {
            return;
        }
        let dark = cx.theme().is_dark();
        let workspace = self.path.clone().zip(self.chat_request.clone());
        let work = cx.background_spawn(async move {
            if row
                .parts
                .iter()
                .any(|part| matches!(part, Part::Image { .. }))
                && let Some((path, id)) = workspace
            {
                return Ok::<_, anyhow::Error>(RowBody::prepare(
                    &Store::open(&path)?.message(&id, seq)?,
                    dark,
                ));
            }
            Ok(RowBody::prepare(&row, dark))
        });
        cx.spawn_in(window, async move |this, cx| {
            let body = work.await;
            this.update_in(cx, |this, _, cx| {
                this.history.pending.remove(&(revision, seq));
                if this.history.revision == revision
                    && let Ok(pos) = this
                        .history
                        .rows
                        .binary_search_by_key(&seq, |message| message.seq)
                {
                    let body = match body {
                        Ok(body) => body,
                        Err(error) => {
                            this.history.failed.insert(seq);
                            this.issue = Some(error.to_string());
                            cx.notify();
                            return;
                        }
                    };
                    let mut bytes = this
                        .history
                        .rich
                        .values()
                        .map(|body| body.bytes)
                        .sum::<usize>()
                        + body.bytes;
                    while this.history.rich.len() >= RICH_ROWS || bytes > RICH_BYTES {
                        let rows = &this.history.rows;
                        let anchor = this.history.list.logical_scroll_top().item_ix;
                        let Some(key) = this.history.rich.keys().copied().max_by_key(|key| {
                            rows.binary_search_by_key(key, |m| m.seq)
                                .unwrap_or(0)
                                .abs_diff(anchor)
                        }) else {
                            break;
                        };
                        bytes -= this.history.rich.remove(&key).expect("cached row").bytes;
                    }
                    this.history.rich.insert(seq, body);
                    this.history.list.remeasure_items(pos..pos + 1);
                }
                cx.notify();
            })
            .ok();
        })
        .detach();
    }

    pub(super) fn render_history(&mut self, cx: &mut Context<Self>) -> AnyElement {
        if self.history.rows.is_empty() && !self.history.live {
            return div().flex_1().into_any_element();
        }
        let view = cx.weak_entity();
        let list = list(self.history.list.clone(), move |index, window, cx| {
            view.update(cx, |this, cx| this.row(index, window, cx))
                .unwrap_or_else(|_| div().into_any_element())
        })
        .size_full();
        let newer = self.history.newer || !self.history.list.is_following_tail();
        vcol()
            .relative()
            .flex_1()
            .min_h_0()
            .min_w_0()
            .child(list)
            .when(self.history.older, |col| {
                col.child(
                    div()
                        .absolute()
                        .left_0()
                        .right_0()
                        .top_1()
                        .flex()
                        .justify_center()
                        .child(
                            button("older", self.t("Earlier messages", "更早消息"))
                                .outline()
                                .on_click(
                                    cx.listener(|this, _, window, cx| this.page(false, window, cx)),
                                ),
                        ),
                )
            })
            .when(newer, |col| {
                col.child(
                    div()
                        .absolute()
                        .left_0()
                        .right_0()
                        .bottom_2()
                        .flex()
                        .justify_center()
                        .child(
                            icon("latest", IconName::ArrowDown)
                                .outline()
                                .label(self.t("Latest", "最新消息"))
                                .on_click(cx.listener(|this, _, window, cx| {
                                    if this.history.newer {
                                        if let Some(id) = this.chat_request.clone() {
                                            this.locations.remove(&id);
                                            this.open(Some(id), None, window, cx);
                                        }
                                    } else {
                                        this.history.list.set_follow_mode(FollowMode::Tail);
                                        cx.notify();
                                    }
                                })),
                        ),
                )
            })
            .into_any_element()
    }

    fn row(&mut self, index: usize, window: &mut Window, cx: &mut Context<Self>) -> AnyElement {
        let theme = cx.theme().clone();
        let Some(message) = self.history.rows.get(index).cloned() else {
            let Some(live) = self.current_reply() else {
                return div().into_any_element();
            };
            let content = conversation_column()
                .py_5()
                .gap_3()
                .child(
                    hrow()
                        .gap_2()
                        .text_sm()
                        .font_semibold()
                        .child(
                            Icon::default()
                                .path("icons/bot.svg")
                                .small()
                                .text_color(theme.muted_foreground),
                        )
                        .child(self.t("Assistant", "助手")),
                )
                .when(!live.reasoning.is_empty(), |col| {
                    let expanded = live.reasoning_view.is_some();
                    col.child(
                        hrow().child(
                            button("live-reasoning", self.t("Reasoning", "推理"))
                                .debug_selector(|| "live-reasoning".into())
                                .ghost()
                                .icon(if expanded {
                                    IconName::ChevronDown
                                } else {
                                    IconName::ChevronRight
                                })
                                .aria_expanded(expanded)
                                .on_click(
                                    cx.listener(|this, _, _, cx| this.toggle_live_reasoning(cx)),
                                ),
                        ),
                    )
                    .when_some(live.reasoning_view.as_ref(), |col, view| {
                        col.child(
                            div().rounded_md().bg(theme.secondary).p_3().child(
                                TextView::new(view)
                                    .selectable(true)
                                    .selection_format(SelectionFormat::Plain)
                                    .markdown_extensions(markdown_extensions())
                                    .image_source(|_| ImageSource::Custom(Arc::new(|_, _| None))),
                            ),
                        )
                    })
                })
                .when(live.text.is_empty() && live.reasoning.is_empty(), |col| {
                    col.child(
                        div()
                            .text_sm()
                            .text_color(theme.muted_foreground)
                            .child(self.t("Waiting for reply…", "等待回复…")),
                    )
                })
                .child(
                    styled_markdown(&live.view, self.zh(), true)
                        .when_some(live.extensions.clone(), |view, extensions| {
                            view.markdown_extensions(extensions)
                        })
                        .stream_fade(!self.workspace.settings.reduce_motion && !cx.reduce_motion()),
                );
            return hrow()
                .w_full()
                .justify_center()
                .child(content)
                .into_any_element();
        };
        let seq = message.seq;
        let role = message.role;
        let compact = role == Role::User;
        // Schedule at the next safe point. The list may lay out the same row
        // more than once in a frame; request_rich deduplicates it.
        if !self.history.rich.contains_key(&seq)
            && !self.history.failed.contains(&seq)
            && !self.history.pending.contains(&(self.history.revision, seq))
        {
            self.history.render_queue.insert(index);
            if !self.history.render_scheduled {
                self.history.render_scheduled = true;
                let view = cx.weak_entity();
                window.defer(cx, move |window, cx| {
                    view.update(cx, |this, cx| {
                        this.history.render_scheduled = false;
                        let offset = this.history.list.logical_scroll_top().item_ix;
                        let mut queued: Vec<_> = this.history.render_queue.drain().collect();
                        queued.sort_unstable_by_key(|index| index.abs_diff(offset));
                        for index in queued.into_iter().filter(|index| {
                            *index >= offset.saturating_sub(6) && *index <= offset + 26
                        }) {
                            if this.history.pending.len() >= RICH_WORKERS {
                                break;
                            }
                            if let Some(row) = this.history.rows.get(index).cloned() {
                                this.request_rich(row, window, cx);
                            }
                        }
                    })
                    .ok();
                });
            }
        }
        let chinese = self.zh();
        let body = if let Some(body) = self.history.rich.get_mut(&seq) {
            let content = body.markdown.clone();
            let state = body.state.get_or_insert_with(|| {
                let state = cx.new(|cx| TextViewState::markdown("", cx));
                state.update(cx, |view, cx| view.push_str(&content, cx));
                state
            });
            let extensions = body.extensions.clone();
            let pictures = body.pictures.clone();
            vcol()
                .gap_2()
                .when(!content.is_empty(), |col| {
                    col.child(
                        styled_markdown(state, chinese, !compact).markdown_extensions(extensions),
                    )
                })
                .children(
                    pictures
                        .iter()
                        .map(|attachment| picture(attachment, false, false)),
                )
        } else {
            let plain = message
                .parts
                .iter()
                .find_map(|part| match part {
                    Part::Text(text) => Some(text.as_str()),
                    _ => None,
                })
                .unwrap_or_default();
            let end = plain.floor_char_boundary(8 * 1024);
            vcol().child(
                div()
                    .whitespace_normal()
                    .text_base()
                    .line_height(rems(1.625))
                    .child(plain[..end].to_owned()),
            )
        };
        let row_message = message.clone();
        let attachments = message
            .parts
            .iter()
            .filter_map(|part| part.name().map(str::to_owned));
        let details = message
            .parts
            .iter()
            .any(|part| matches!(part, Part::Reasoning(_) | Part::Tool { .. }))
            || message.usage.total > 0
            || message.parameters.is_some();
        let details_message = message.clone();
        let copy_message = message.clone();
        let versions = message
            .versions
            .as_ref()
            .filter(|_| !compact || self.history.awaits_answer());
        let reply_position = seq + i64::from(compact);
        let content = conversation_column()
            .id(("message", seq as u64))
            .py_5()
            .gap_3()
            .when(self.history.highlights(seq), |row| {
                row.rounded_md().bg(theme.secondary)
            })
            .when(!compact, |col| {
                let source = message.source.as_ref();
                let label = source.map_or(self.t("Assistant", "助手"), |source| {
                    source.model.as_str()
                });
                col.child(
                    hrow()
                        .gap_2()
                        .min_w_0()
                        .child(
                            Icon::default()
                                .path("icons/bot.svg")
                                .small()
                                .text_color(theme.muted_foreground),
                        )
                        .child(
                            div()
                                .min_w_0()
                                .truncate()
                                .text_sm()
                                .font_semibold()
                                .child(label.to_owned()),
                        )
                        .when_some(source, |row, source| {
                            row.child(
                                div()
                                    .min_w_0()
                                    .truncate()
                                    .text_xs()
                                    .text_color(theme.muted_foreground)
                                    .child(source.provider.clone()),
                            )
                        }),
                )
            })
            .child(
                hrow().when(compact, |row| row.justify_end()).child(
                    body.when(!compact, |col| col.w_full())
                        .when(compact, |col| {
                            col.max_w(relative(0.88))
                                .rounded(theme.radius_lg)
                                .bg(theme.muted)
                                .px_4()
                                .py_2()
                        }),
                ),
            )
            .children(attachments.map(|name| {
                div()
                    .when(compact, |label| label.text_right())
                    .text_xs()
                    .text_color(theme.muted_foreground)
                    .child(name)
            }))
            .child(
                hrow()
                    .gap_1()
                    .when(compact, |row| row.justify_end())
                    .child(
                        icon_button("copy-message", IconName::Copy, self.t("Copy", "复制"))
                            .debug_selector(move || {
                                if compact {
                                    "copy-question"
                                } else {
                                    "copy-reply"
                                }
                                .into()
                            })
                            .on_click(move |_, _, cx| {
                                cx.write_to_clipboard(ClipboardItem::new_string(
                                    copy_message.text(),
                                ));
                            }),
                    )
                    .when(details, |row| {
                        row.child(
                            button("details", self.t("Details", "详情"))
                                .ghost()
                                .on_click(cx.listener(move |this, _, window, cx| {
                                    this.details_return_focus = window.focused(cx);
                                    this.panel = Some(Panel::Details(details_message.clone()));
                                    cx.notify();
                                })),
                        )
                    })
                    .when_some(versions, |row, versions| {
                        let index = versions.selected;
                        let previous = index
                            .checked_sub(1)
                            .and_then(|i| versions.paths.get(i))
                            .copied();
                        let next = versions.paths.get(index + 1).copied();
                        let busy = self.chat_busy(&self.chat_request);
                        row.child(
                            hrow()
                                .child(
                                    icon_button(
                                        "previous-version",
                                        IconName::ChevronLeft,
                                        self.t("Previous reply version", "上一版回复"),
                                    )
                                    .disabled(busy || previous.is_none())
                                    .on_click(cx.listener(
                                        move |this, _, window, cx| {
                                            if let Some(path) = previous {
                                                this.switch_reply_path(
                                                    path,
                                                    reply_position,
                                                    window,
                                                    cx,
                                                );
                                            }
                                        },
                                    )),
                                )
                                .child(
                                    div()
                                        .text_xs()
                                        .text_color(theme.muted_foreground)
                                        .child(format!("{} / {}", index + 1, versions.paths.len())),
                                )
                                .child(
                                    icon_button(
                                        "next-version",
                                        IconName::ChevronRight,
                                        self.t("Next reply version", "下一版回复"),
                                    )
                                    .disabled(busy || next.is_none())
                                    .on_click(cx.listener(
                                        move |this, _, window, cx| {
                                            if let Some(path) = next {
                                                this.switch_reply_path(
                                                    path,
                                                    reply_position,
                                                    window,
                                                    cx,
                                                );
                                            }
                                        },
                                    )),
                                ),
                        )
                    })
                    .child(
                        icon_button(
                            "message-actions",
                            IconName::Ellipsis,
                            self.t("Actions", "操作"),
                        )
                        .on_click(cx.listener(move |this, _, _, cx| {
                            this.panel = Some(Panel::MessageMenu(row_message.clone()));
                            cx.notify();
                        })),
                    ),
            );
        hrow()
            .w_full()
            .justify_center()
            .child(content)
            .into_any_element()
    }

    fn toggle_live_reasoning(&mut self, cx: &mut Context<Self>) {
        if let Some(live) = self
            .chat_request
            .as_ref()
            .and_then(|chat| self.live.get_mut(chat))
        {
            if live.reasoning_view.take().is_none() {
                let text = escape_markdown(&live.reasoning);
                live.reasoning_view = Some(cx.new(|cx| TextViewState::markdown(&text, cx)));
            }
            self.history.invalidate_tail();
            cx.notify();
        }
    }
}

struct RowBody {
    markdown: Arc<str>,
    state: Option<Entity<TextViewState>>,
    extensions: MarkdownExtensions,
    pictures: Arc<Vec<Picture>>,
    bytes: usize,
}

impl RowBody {
    fn prepare(row: &Message, dark: bool) -> Self {
        let text = row.text();
        let (markdown, extensions, _, rich_bytes) = if row.role == Role::Assistant {
            prepare_markdown(&text, dark)
        } else {
            (escape_markdown(&text), markdown_extensions(), 0, 0)
        };
        let images = row.parts.iter().filter_map(|part| match part {
            Part::Image { data, name, .. } => Some((data, name)),
            _ => None,
        });
        let count = images.clone().count().max(1);
        let edge = (1600. / (count as f32).sqrt()).clamp(32., 640.) as u32;
        let pictures: Vec<_> = images
            .filter_map(|(data, name)| {
                rich::attachment(data, edge)
                    .map(|rgba| Picture::from_pixels(name.clone().into(), rgba, 2.))
            })
            .collect();
        let bytes =
            markdown.len() + rich_bytes + pictures.iter().map(Picture::bytes).sum::<usize>();
        Self {
            markdown: markdown.into(),
            state: None,
            extensions,
            pictures: Arc::new(pictures),
            bytes,
        }
    }
}

pub(super) fn prepare_markdown(
    text: &str,
    dark: bool,
) -> (String, MarkdownExtensions, usize, usize) {
    let rich::Document { markdown, atoms } = rich::prepare(text, dark);
    let count = atoms.len();
    if count == 0 {
        return (markdown, markdown_extensions(), 0, 0);
    }
    let assets = Arc::new(
        atoms
            .into_iter()
            .map(|atom| {
                let mut picture = Picture::from_pixels(atom.source.into(), atom.pixels, atom.scale);
                picture.baseline = atom.baseline;
                picture
            })
            .collect::<Vec<_>>(),
    );
    let bytes = assets.iter().map(Picture::bytes).sum();
    let extensions = markdown_extensions()
        .plugin(RichInline(assets.clone()))
        .plugin(RichBlock(assets));
    (markdown, extensions, count, bytes)
}

pub(super) fn escape_markdown(text: &str) -> String {
    let mut escaped = String::with_capacity(text.len());
    for character in text.chars() {
        if "\\`*_{}[]<>#+-.!|~$".contains(character) {
            escaped.push('\\');
        }
        if character == '\n' {
            escaped.push_str("  ");
        }
        escaped.push(character);
    }
    escaped
}

fn markdown_extensions() -> MarkdownExtensions {
    MarkdownExtensions::default().raw_html(false)
}

fn styled_markdown(state: &Entity<TextViewState>, chinese: bool, reply: bool) -> TextView {
    TextView::new(state)
        .text_base()
        .line_height(rems(1.625))
        .when(reply && !chinese, |view| view.font_family("Source Serif 4"))
        .selectable(true)
        .markdown_extensions(markdown_extensions())
        .image_source(|_| ImageSource::Custom(Arc::new(|_, _| None)))
        .on_link_click(|url, _, _, cx| {
            if let Ok(url) = url::Url::parse(url)
                && matches!(url.scheme(), "http" | "https")
                && url.host().is_some()
            {
                cx.open_url(url.as_str());
            }
        })
        .code_block_actions(move |block, _, _| {
            let code = block.code();
            button("copy-code", tr(chinese, "Copy", "复制")).on_click(move |_, _, cx| {
                cx.write_to_clipboard(ClipboardItem::new_string(code.to_string()))
            })
        })
}

#[derive(Clone)]
struct Picture {
    label: SharedString,
    data: Arc<RenderImage>,
    width: f32,
    height: f32,
    baseline: f32,
}

impl Picture {
    fn bytes(&self) -> usize {
        self.data.as_bytes(0).map_or(0, <[u8]>::len)
    }

    fn from_pixels(label: SharedString, mut rgba: image::RgbaImage, scale: f32) -> Self {
        let (width, height) = rgba.dimensions();
        for color in rgba.as_chunks_mut::<4>().0 {
            color.swap(0, 2);
        }
        let data = Arc::new(RenderImage::new(smallvec::smallvec![image::Frame::new(
            rgba
        )]));
        Self {
            label,
            data,
            width: width as f32 / scale,
            height: height as f32 / scale,
            baseline: 0.,
        }
    }
}

fn picture(asset: &Picture, copy: bool, inline: bool) -> AnyElement {
    let width = if inline {
        asset.width
    } else {
        asset.width.min(680.)
    };
    let source = asset.label.clone();
    let element = img(asset.data.clone())
        .w(px(width))
        .h(px(asset.height * width / asset.width))
        .max_w_full()
        .object_fit(ObjectFit::Contain);
    if copy {
        div()
            .id(("copy-source", asset.data.id.0 as u64))
            .w(px(width))
            .max_w_full()
            .child(element)
            .on_mouse_down(MouseButton::Right, move |_, _, cx| {
                cx.write_to_clipboard(ClipboardItem::new_string(source.to_string()))
            })
            .into_any_element()
    } else {
        element.into_any_element()
    }
}

struct RichBlock(Arc<Vec<Picture>>);
struct RichInline(Arc<Vec<Picture>>);

impl MarkdownPlugin for RichBlock {
    fn is_block(&self) -> bool {
        true
    }
    fn name(&self) -> &str {
        "chatquay-render"
    }
    fn parse(
        &self,
        node: &markdown_ast::Node,
        _: &MarkdownParseContext<'_>,
    ) -> Option<MarkdownNode> {
        let markdown_ast::Node::Code(code) = node else {
            return None;
        };
        if code.lang.as_deref() != Some(self.name()) {
            return None;
        }
        let asset = self
            .0
            .get(code.value.trim().parse::<usize>().ok()?)?
            .clone();
        Some(
            MarkdownNode::new(self.name(), asset.clone())
                .text(asset.label.clone())
                .markdown(asset.label),
        )
    }
    fn render(&self, node: &MarkdownNode, _: &mut Window, _: &mut App) -> impl IntoElement {
        node.data::<Picture>()
            .map(|asset| picture(asset, true, false))
            .unwrap_or_else(|| div().into_any_element())
    }
}

impl MarkdownPlugin for RichInline {
    fn name(&self) -> &str {
        "chatquay-inline"
    }
    fn parse(
        &self,
        node: &markdown_ast::Node,
        _: &MarkdownParseContext<'_>,
    ) -> Option<MarkdownNode> {
        let markdown_ast::Node::InlineCode(code) = node else {
            return None;
        };
        let asset = self
            .0
            .get(
                code.value
                    .strip_prefix("chatquay-inline-")?
                    .parse::<usize>()
                    .ok()?,
            )?
            .clone();
        Some(
            MarkdownNode::new(self.name(), asset.clone())
                .text(asset.label.clone())
                .markdown(asset.label),
        )
    }
    fn render_inline(
        &self,
        node: &MarkdownNode,
        _: &InlineRenderContext,
        _: &mut Window,
        _: &mut App,
    ) -> Option<InlineElement> {
        let asset = node.data::<Picture>()?;
        Some(InlineElement::new(picture(asset, true, true)).with_baseline(px(asset.baseline)))
    }
}

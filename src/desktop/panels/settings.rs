use gpui_kit::base::FocusTrapElement;

use super::*;

#[derive(Clone, Copy, PartialEq, Eq)]
pub(in crate::desktop) enum SettingsPage {
    Providers,
    Assistants,
    Preferences,
    Workspace,
}

impl SettingsPage {
    const ALL: [Self; 4] = [
        Self::Providers,
        Self::Assistants,
        Self::Preferences,
        Self::Workspace,
    ];

    pub(super) fn label(self, chinese: bool) -> &'static str {
        match self {
            Self::Providers => tr(chinese, "Providers", "服务商"),
            Self::Assistants => tr(chinese, "Assistants", "助手"),
            Self::Preferences => tr(chinese, "Preferences", "偏好设置"),
            Self::Workspace => tr(chinese, "Workspace files", "工作区文件"),
        }
    }

    fn id(self) -> &'static str {
        match self {
            Self::Providers => "settings-providers",
            Self::Assistants => "settings-assistants",
            Self::Preferences => "settings-preferences",
            Self::Workspace => "settings-workspace",
        }
    }

    fn glyph(self) -> &'static str {
        match self {
            Self::Providers => "icons/server.svg",
            Self::Assistants => "icons/bot.svg",
            Self::Preferences => "icons/sliders-horizontal.svg",
            Self::Workspace => "icons/hard-drive.svg",
        }
    }
}

impl Panel {
    pub(super) fn settings_page(&self) -> Option<SettingsPage> {
        Some(match self {
            Self::Settings(page) => *page,
            Self::Provider(form) if form.in_settings => SettingsPage::Providers,
            Self::Assistant(_) => SettingsPage::Assistants,
            Self::Preferences(_) => SettingsPage::Preferences,
            Self::WorkspaceFiles { .. } => SettingsPage::Workspace,
            Self::Confirm(Confirm::Profile(true, _)) => SettingsPage::Providers,
            Self::Confirm(Confirm::Profile(false, _)) => SettingsPage::Assistants,
            _ => return None,
        })
    }
}

impl Desktop {
    pub(in crate::desktop) fn open_settings(
        &mut self,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        if self.panel.as_ref().and_then(Panel::settings_page).is_some() {
            self.leave_settings(window, cx);
            return;
        }
        self.settings_return_focus = (!self.sidebar_overlay)
            .then(|| window.focused(cx))
            .flatten();
        self.sidebar_overlay = false;
        self.navigate_settings(SettingsPage::Providers, window, cx);
    }

    pub(super) fn leave_settings(&mut self, window: &mut Window, cx: &mut Context<Self>) {
        self.panel = None;
        self.issue = None;
        if let Some(focus) = self.settings_return_focus.take() {
            focus.focus(window, cx);
        } else {
            self.composer
                .update(cx, |input, cx| input.focus(window, cx));
        }
        cx.notify();
    }

    pub(super) fn navigate_settings(
        &mut self,
        page: SettingsPage,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        if matches!(
            self.panel,
            Some(Panel::WorkspaceFiles { pending: true, .. })
        ) {
            return;
        }
        self.issue = None;
        self.settings_focus.focus(window, cx);
        match page {
            SettingsPage::Providers | SettingsPage::Assistants => {
                self.panel = Some(Panel::Settings(page));
            }
            SettingsPage::Preferences => {
                if !matches!(self.panel, Some(Panel::Preferences(_))) {
                    self.open_preferences(window, cx);
                }
            }
            SettingsPage::Workspace => {
                if !matches!(self.panel, Some(Panel::WorkspaceFiles { .. })) {
                    self.panel = Some(Panel::WorkspaceFiles {
                        pending: false,
                        saved: None,
                    });
                }
            }
        }
        cx.notify();
    }

    pub(super) fn render_settings(
        &self,
        page: SettingsPage,
        title: Option<&str>,
        content: AnyElement,
        footer: Option<Div>,
        cx: &mut Context<Self>,
    ) -> AnyElement {
        let theme = cx.theme().clone();
        let working = matches!(
            self.panel,
            Some(Panel::WorkspaceFiles { pending: true, .. })
        );
        let collection = matches!(self.panel, Some(Panel::Settings(_)));
        vcol()
            .absolute()
            .inset_0()
            .occlude()
            .bg(theme.background)
            .track_focus(&self.settings_focus)
            .child(
                hrow()
                    .h_12()
                    .px_4()
                    .gap_3()
                    .border_b_1()
                    .border_color(theme.border)
                    .child(
                        button("back-to-chat", self.t("Back to chat", "返回聊天"))
                            .icon(IconName::ArrowLeft)
                            .disabled(working)
                            .on_click(
                                cx.listener(|this, _, window, cx| this.leave_settings(window, cx)),
                            ),
                    )
                    .child(div().font_semibold().child(self.t("Settings", "设置"))),
            )
            .child(
                hrow()
                    .items_stretch()
                    .min_h_0()
                    .flex_1()
                    .child(
                        vcol()
                            .w_40()
                            .flex_shrink_0()
                            .gap_1()
                            .p_2()
                            .border_r_1()
                            .border_color(theme.sidebar_border)
                            .bg(theme.sidebar)
                            .children(SettingsPage::ALL.map(|item| {
                                Button::new(item.id())
                                    .debug_selector(move || item.id().into())
                                    .ghost()
                                    .selected(item == page)
                                    .disabled(
                                        working
                                            || item == SettingsPage::Workspace
                                                && self.path.is_none(),
                                    )
                                    .accessibility_label(item.label(self.zh()))
                                    .child(
                                        hrow()
                                            .w_full()
                                            .gap_2()
                                            .child(Icon::default().path(item.glyph()).small())
                                            .child(item.label(self.zh())),
                                    )
                                    .on_click(cx.listener(move |this, _, window, cx| {
                                        this.navigate_settings(item, window, cx)
                                    }))
                            })),
                    )
                    .child(
                        vcol()
                            .flex_1()
                            .min_w_0()
                            .child(
                                vcol()
                                    .id(page.id())
                                    .flex_1()
                                    .min_h_0()
                                    .overflow_y_scroll()
                                    .child(
                                        vcol()
                                            .w_full()
                                            .max_w(rems(43.))
                                            .mx_auto()
                                            .p_6()
                                            .gap_4()
                                            .when_some(title, |col, title| {
                                                col.child(
                                                    hrow()
                                                        .justify_between()
                                                        .gap_3()
                                                        .child(
                                                            div()
                                                                .text_lg()
                                                                .font_semibold()
                                                                .child(title.to_owned()),
                                                        )
                                                        .when(collection, |row| {
                                                            row.child(
                                                                self.add_profile_button(page, cx),
                                                            )
                                                        }),
                                                )
                                            })
                                            .child(content)
                                            .when_some(self.issue.as_deref(), |col, issue| {
                                                col.child(div().text_color(theme.danger).child(
                                                    i18n::issue(issue, self.zh()).into_owned(),
                                                ))
                                            }),
                                    ),
                            )
                            .when_some(footer, |col, footer| {
                                col.child(div().border_t_1().border_color(theme.border).child(
                                    div().max_w(rems(43.)).mx_auto().px_6().py_3().child(footer),
                                ))
                            }),
                    ),
            )
            .focus_trap("settings", &self.settings_focus)
            .into_any_element()
    }

    fn add_profile_button(&self, page: SettingsPage, cx: &Context<Self>) -> Button {
        let providers = page == SettingsPage::Providers;
        let add = if providers {
            self.t("Add provider", "添加服务商")
        } else {
            self.t("Add assistant", "添加助手")
        };
        Button::new("add-profile")
            .outline()
            .icon(IconName::Plus)
            .label(add)
            .debug_selector(move || {
                if providers {
                    "settings-add-provider"
                } else {
                    "settings-add-assistant"
                }
                .into()
            })
            .on_click(cx.listener(move |this, _, window, cx| {
                if providers {
                    this.open_provider(None, window, cx);
                } else {
                    this.open_assistant(None, window, cx);
                }
            }))
    }

    pub(super) fn settings_collection(
        &self,
        page: SettingsPage,
        cx: &mut Context<Self>,
    ) -> AnyElement {
        let theme = cx.theme().clone();
        let providers = page == SettingsPage::Providers;
        let rows: Vec<_> = if providers {
            self.workspace
                .providers
                .iter()
                .map(|provider| {
                    let profile = provider.clone();
                    let api = match provider.api {
                        Api::Chat => "Chat Completions",
                        Api::Responses => "Responses",
                        Api::Messages => "Messages",
                    };
                    let count = provider.models.len();
                    let metadata = if self.zh() {
                        format!("{api} · {count} 个模型")
                    } else if count == 1 {
                        format!("{api} · 1 model")
                    } else {
                        format!("{api} · {count} models")
                    };
                    self.settings_profile_row(
                        provider.id.clone(),
                        provider.name.clone(),
                        metadata,
                        true,
                        &theme,
                        cx.listener(move |this, _, window, cx| {
                            this.open_provider(Some(profile.clone()), window, cx)
                        }),
                        cx,
                    )
                })
                .collect()
        } else {
            self.workspace
                .assistants
                .iter()
                .map(|assistant| {
                    let profile = assistant.clone();
                    self.settings_profile_row(
                        assistant.id.clone(),
                        assistant.name.clone(),
                        assistant
                            .model
                            .as_ref()
                            .map(|model| model.name.clone())
                            .unwrap_or_default(),
                        false,
                        &theme,
                        cx.listener(move |this, _, window, cx| {
                            this.open_assistant(Some(profile.clone()), window, cx)
                        }),
                        cx,
                    )
                })
                .collect()
        };
        vcol()
            .when(rows.is_empty(), |col| {
                col.child(
                    div()
                        .border_t_1()
                        .border_color(theme.border)
                        .py_4()
                        .text_color(theme.muted_foreground)
                        .child(if providers {
                            self.t("No providers", "暂无服务商")
                        } else {
                            self.t("No assistants", "暂无助手")
                        }),
                )
            })
            .children(rows)
            .into_any_element()
    }

    fn settings_profile_row(
        &self,
        id: Id,
        name: String,
        metadata: String,
        providers: bool,
        theme: &gpui_kit::component::Theme,
        edit: impl Fn(&ClickEvent, &mut Window, &mut App) + 'static,
        cx: &Context<Self>,
    ) -> Stateful<Div> {
        hrow()
            .id(SharedString::from(id.clone()))
            .py_2()
            .gap_2()
            .border_t_1()
            .border_color(theme.border)
            .child(
                Button::new("edit-profile")
                    .ghost()
                    .flex_1()
                    .min_w_0()
                    .accessibility_label(name.clone())
                    .tooltip(name.clone())
                    .child(
                        hrow()
                            .w_full()
                            .min_w_0()
                            .gap_3()
                            .child(
                                div()
                                    .flex_1()
                                    .min_w_0()
                                    .truncate()
                                    .font_medium()
                                    .child(name),
                            )
                            .child(
                                div()
                                    .min_w_0()
                                    .truncate()
                                    .text_xs()
                                    .text_color(theme.muted_foreground)
                                    .child(metadata),
                            )
                            .child(
                                Icon::new(IconName::ChevronRight)
                                    .small()
                                    .text_color(theme.muted_foreground),
                            ),
                    )
                    .on_click(edit),
            )
            .child(
                icon_button(
                    "delete-profile",
                    IconName::Delete,
                    self.t("Delete…", "删除…"),
                )
                .on_click(cx.listener(move |this, _, window, cx| {
                    this.panel = Some(Panel::Confirm(Confirm::Profile(providers, id.clone())));
                    this.settings_focus.focus(window, cx);
                    cx.notify();
                })),
            )
    }
}

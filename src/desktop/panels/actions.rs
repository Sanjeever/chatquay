use gpui_kit::component::menu::{DropdownMenu, PopupMenuItem};

use super::*;

#[derive(Clone, Copy)]
enum ConversationAction {
    Pin,
    Rename,
    Export,
    Move,
    Summary,
    Delete,
}

#[derive(Clone, Copy)]
enum MessageAction {
    Edit,
    Regenerate,
    Retry,
    Summarize,
    Branch,
    Truncate,
}

impl Desktop {
    pub(in crate::desktop) fn conversation_menu(
        &self,
        trigger: Button,
        chat: Chat,
        cx: &Context<Self>,
    ) -> impl IntoElement + use<> {
        let view = cx.weak_entity();
        trigger.dropdown_menu_with_anchor(Anchor::TopRight, move |menu, _, cx| {
            let Some(entity) = view.upgrade() else {
                return menu;
            };
            let this = entity.read(cx);
            let busy = this.chat_busy(&Some(chat.id.clone()));
            let item = |label, action, disabled| {
                let target = chat.clone();
                let view = view.clone();
                PopupMenuItem::new(label)
                    .disabled(disabled)
                    .on_click(move |_, window, cx| {
                        let target = target.clone();
                        let view = view.clone();
                        // The menu restores its trigger's focus when dismissed.
                        window.defer(cx, move |window, cx| {
                            view.update(cx, |this, cx| {
                                this.conversation_action(action, target, window, cx);
                            })
                            .ok();
                        });
                    })
            };
            menu.item(item(
                if chat.pinned {
                    this.t("Unpin", "取消置顶")
                } else {
                    this.t("Pin", "置顶")
                },
                ConversationAction::Pin,
                false,
            ))
            .item(item(
                this.t("Rename…", "重命名…"),
                ConversationAction::Rename,
                false,
            ))
            .item(item(
                this.t("Move to project…", "移到项目…"),
                ConversationAction::Move,
                busy,
            ))
            .item(item(
                this.t("Context summary…", "上下文摘要…"),
                ConversationAction::Summary,
                busy,
            ))
            .item(item(
                this.t("Export Markdown…", "导出 Markdown…"),
                ConversationAction::Export,
                false,
            ))
            .separator()
            .item(
                item(
                    this.t("Delete conversation…", "删除对话…"),
                    ConversationAction::Delete,
                    busy,
                )
                .danger(),
            )
        })
    }

    fn conversation_action(
        &mut self,
        action: ConversationAction,
        chat: Chat,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        if matches!(
            action,
            ConversationAction::Move | ConversationAction::Summary | ConversationAction::Delete
        ) {
            if self.chat_busy(&Some(chat.id.clone())) {
                return;
            }
        }
        match action {
            ConversationAction::Pin => self.pin(chat, window, cx),
            ConversationAction::Export => self.export_chat(chat, window, cx),
            ConversationAction::Rename => self.open_rename(chat, window, cx),
            ConversationAction::Summary => self.open_context_summary(chat, window, cx),
            ConversationAction::Move => self.show_panel(Panel::MoveToProject(chat.id), window, cx),
            ConversationAction::Delete => {
                self.show_panel(Panel::Confirm(Confirm::Chat(chat.id)), window, cx)
            }
        }
    }

    pub(in crate::desktop) fn message_menu(
        &self,
        message: Arc<Message>,
        cx: &Context<Self>,
    ) -> impl IntoElement + use<> {
        let view = cx.weak_entity();
        let request = self.chat_request.clone();
        icon_button(
            "message-actions",
            IconName::Ellipsis,
            self.t("Message actions", "消息操作"),
        )
        .dropdown_menu_with_anchor(Anchor::TopLeft, move |mut menu, _, cx| {
            let Some(entity) = view.upgrade() else {
                return menu;
            };
            let this = entity.read(cx);
            let blocked = this.chat_busy(&request) || this.reply_limit_reached();
            let item = |label, action, disabled| {
                let target = message.clone();
                let request = request.clone();
                let view = view.clone();
                PopupMenuItem::new(label)
                    .disabled(disabled)
                    .on_click(move |_, window, cx| {
                        let (target, request, view) =
                            (target.clone(), request.clone(), view.clone());
                        window.defer(cx, move |window, cx| {
                            view.update(cx, |this, cx| {
                                if this.chat_request == request {
                                    this.message_action(action, &target, window, cx);
                                }
                            })
                            .ok();
                        });
                    })
            };
            if message.role == Role::User {
                menu = menu.item(item(
                    this.t("Edit message", "编辑消息"),
                    MessageAction::Edit,
                    blocked,
                ));
            } else {
                menu = menu
                    .item(item(
                        this.t("Regenerate", "重新生成"),
                        MessageAction::Regenerate,
                        blocked,
                    ))
                    .item(item(
                        this.t("Retry with another model…", "换模型重试…"),
                        MessageAction::Retry,
                        blocked,
                    ))
                    .item(item(
                        this.t("Summarize through this reply", "摘要截至此回复的内容"),
                        MessageAction::Summarize,
                        blocked,
                    ));
            }
            menu.item(item(
                this.t("New chat from here", "从此处创建新对话"),
                MessageAction::Branch,
                false,
            ))
            .separator()
            .item(
                item(
                    this.t("Delete later messages…", "删除后续消息…"),
                    MessageAction::Truncate,
                    blocked,
                )
                .danger(),
            )
        })
    }

    fn message_action(
        &mut self,
        action: MessageAction,
        message: &Message,
        window: &mut Window,
        cx: &mut Context<Self>,
    ) {
        if !matches!(action, MessageAction::Branch)
            && (self.chat_busy(&self.chat_request) || self.reply_limit_reached())
        {
            return;
        }
        let seq = message.seq;
        match action {
            MessageAction::Edit => self.start_edit(message, window, cx),
            MessageAction::Regenerate => {
                self.send(Some(Turn::Regenerate { seq, model: None }), window, cx)
            }
            MessageAction::Retry => self.open_model_picker(Some(seq), window, cx),
            MessageAction::Summarize => self.summarize_through(seq, window, cx),
            MessageAction::Branch => {
                if let Some(chat) = &self.selected {
                    self.fork(chat.id.clone(), seq, None, chat.title.clone(), window, cx);
                }
            }
            MessageAction::Truncate => {
                if let Some(id) = self.chat_request.clone() {
                    self.show_panel(Panel::Confirm(Confirm::Truncate(id, seq)), window, cx);
                }
            }
        }
    }
}

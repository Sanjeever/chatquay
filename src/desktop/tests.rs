use std::path::PathBuf;

use chatquay::model::{Api, Assistant, Model, Part, Provider, ReplySource, Usage, id};
use chatquay::store::{PAGE, Store, Turn};
use gpui::{
    AppContext, Entity, EntityInputHandler, FollowMode, ListOffset, TestAppContext,
    VisualTestContext, WindowOptions, px,
};
use gpui_kit::component::Root;

use super::{Desktop, bind};

fn with_desktop(
    cx: &mut TestAppContext,
    path: PathBuf,
    run: impl FnOnce(Entity<Desktop>, &mut VisualTestContext),
) {
    let runtime = tokio::runtime::Builder::new_multi_thread()
        .enable_all()
        .worker_threads(2)
        .build()
        .unwrap();
    let (view, window) = cx.update(|app| {
        gpui_kit::init(app);
        super::load_fonts(app).unwrap();
        bind(app);
        let mut view = None;
        let window = app
            .open_window(WindowOptions::default(), |window, cx| {
                let desktop =
                    cx.new(|cx| Desktop::new(runtime.handle().clone(), Some(path), window, cx));
                view = Some(desktop.clone());
                cx.new(|cx| Root::new(desktop, window, cx))
            })
            .unwrap();
        (view.unwrap(), window)
    });
    let mut visual = VisualTestContext::from_window(window.into(), cx);
    visual.run_until_parked();
    run(view, &mut visual);
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn chat_layout_aligns_the_reply_and_places_models_above_the_composer(cx: &mut TestAppContext) {
    use gpui::{Modifiers, size};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    db.append_answer(
        &chat.id,
        vec![Part::Text("A short reply.".into())],
        Usage::default(),
        ReplySource {
            provider: "Fixture".into(),
            model: "fixture".into(),
        },
    )
    .unwrap();
    with_desktop(cx, path, move |view, cx| {
        cx.simulate_resize(size(px(1170.), px(790.)));
        cx.update(|window, cx| {
            view.update(cx, |view, cx| view.open(Some(chat.id), None, window, cx))
        });
        cx.run_until_parked();
        let composer = cx.debug_bounds("composer-frame").unwrap();
        let reply = cx.debug_bounds("copy-reply").unwrap();
        assert!((reply.origin.x - composer.origin.x).abs() < px(2.));

        let model = cx.debug_bounds("composer-model").unwrap().center();
        cx.simulate_click(model, Modifiers::none());
        cx.run_until_parked();
        let picker = cx.debug_bounds("composer-popover").unwrap();
        assert!(picker.origin.y > px(0.));
        assert!(picker.origin.y + picker.size.height < composer.origin.y);
        assert!(
            (picker.origin.x + picker.size.width - composer.origin.x - composer.size.width).abs()
                < px(2.)
        );
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("composer-popover").is_none());
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn sidebar_search_opens_the_recent_conversation_without_running_a_command(cx: &mut TestAppContext) {
    use gpui::{Modifiers, size};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("A conversation to find".into())]),
        )
        .unwrap()
        .chat;
    with_desktop(cx, path, |view, cx| {
        cx.simulate_resize(size(px(1180.), px(790.)));
        cx.run_until_parked();
        let search = cx.debug_bounds("sidebar-search").unwrap().center();
        cx.simulate_click(search, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        cx.update(|_, cx| {
            assert_eq!(view.read(cx).chat_request.as_ref(), Some(&chat.id));
        });
        cx.dispatch_action(super::NewChat);
        cx.simulate_keystrokes(if cfg!(target_os = "macos") {
            "cmd-k"
        } else {
            "ctrl-k"
        });
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        cx.update(|_, cx| {
            assert_eq!(view.read(cx).chat_request.as_ref(), Some(&chat.id));
        });
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn compact_sidebar_and_composer_follow_the_window_and_conversation(cx: &mut TestAppContext) {
    use gpui::{Modifiers, size};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    with_desktop(cx, path, move |view, cx| {
        cx.simulate_resize(size(px(720.), px(620.)));
        cx.run_until_parked();
        assert!(cx.debug_bounds("sidebar-projects").is_none());
        let compose = cx.debug_bounds("composer-model").unwrap().center();
        assert!(compose.y > px(200.) && compose.y < px(480.));
        let toggle = cx.debug_bounds("sidebar-toggle").unwrap().center();
        cx.simulate_click(toggle, Modifiers::none());
        cx.run_until_parked();
        assert!(cx.debug_bounds("sidebar-projects").is_some());
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        assert!(cx.debug_bounds("sidebar-projects").is_none());
        cx.update(|window, cx| {
            view.update(cx, |view, cx| view.open(Some(chat.id), None, window, cx))
        });
        cx.run_until_parked();
        let reply = cx.debug_bounds("composer-model").unwrap().center();
        assert!(reply.y > px(500.));
        cx.simulate_resize(size(px(1_260.), px(620.)));
        cx.run_until_parked();
        assert!(cx.debug_bounds("sidebar-projects").is_some());
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn conversation_menu_can_pin_and_cancel_deletion_with_the_keyboard(cx: &mut TestAppContext) {
    use gpui::{Modifiers, size};
    use gpui_kit::component::WindowExt;

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Pin this chat".into())]),
        )
        .unwrap()
        .chat;
    with_desktop(cx, path.clone(), |view, cx| {
        cx.simulate_resize(size(px(1080.), px(700.)));
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                view.open(Some(chat.id.clone()), None, window, cx)
            })
        });
        cx.run_until_parked();
        let trigger = cx.debug_bounds("chat-actions").unwrap().center();
        cx.simulate_click(trigger, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_keystrokes("down enter");
        cx.run_until_parked();
        assert!(Store::open(&path).unwrap().chat(&chat.id).unwrap().pinned);

        cx.simulate_click(trigger, Modifiers::none());
        cx.run_until_parked();
        cx.simulate_keystrokes("up enter");
        cx.run_until_parked();
        cx.update(|window, cx| assert!(window.has_active_dialog(cx)));
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        cx.update(|window, cx| assert!(!window.has_active_dialog(cx)));
        assert!(Store::open(&path).unwrap().chat(&chat.id).is_ok());
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn language_preference_applies_and_persists(cx: &mut TestAppContext) {
    use gpui::{Focusable, Modifiers, size};
    use gpui_kit::component::ActiveTheme;

    use super::OpenSettings;

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    with_desktop(cx, path.clone(), |view, cx| {
        cx.simulate_resize(size(px(620.), px(480.)));
        cx.update(|_, cx| assert!(!view.read(cx).zh()));
        cx.dispatch_action(OpenSettings);
        cx.simulate_keystrokes("tab shift-tab");
        cx.update(|window, cx| {
            assert!(view.read(cx).settings_focus.contains_focused(window, cx));
        });
        for selector in ["settings-preferences", "theme-light", "panel-save"] {
            let button = cx.debug_bounds(selector).unwrap();
            assert!(button.right() <= px(620.) && button.bottom() <= px(480.));
            cx.simulate_click(button.center(), Modifiers::none());
        }
        cx.run_until_parked();
        cx.update(|_, cx| assert!(!cx.theme().is_dark()));
        for selector in [
            "theme-dark",
            "reduce-motion",
            "language-简体中文",
            "panel-save",
        ] {
            let button = cx.debug_bounds(selector).unwrap().center();
            cx.simulate_click(button, Modifiers::none());
        }
        cx.run_until_parked();
        cx.update(|_, cx| {
            assert!(view.read(cx).zh());
            assert!(cx.theme().is_dark());
            assert!(cx.reduce_motion());
            assert!(matches!(
                view.read(cx).panel,
                Some(super::Panel::Preferences(_))
            ));
        });
        cx.simulate_keystrokes("escape");
        cx.update(|window, cx| {
            let view = view.read(cx);
            assert!(view.panel.is_none());
            assert!(view.composer.read(cx).focus_handle(cx).is_focused(window));
        });
    });
    with_desktop(cx, path, |view, cx| {
        cx.update(|_, cx| {
            assert!(view.read(cx).zh());
            assert!(cx.theme().is_dark());
            assert!(cx.reduce_motion());
        });
    });
    assert_eq!(
        super::i18n::issue("Authentication failed", true),
        "身份验证失败，请检查 API 密钥。"
    );
}

#[gpui_kit::test]
fn chinese_composer_ime_and_draft_restore(cx: &mut TestAppContext) {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let provider = db_provider(&db);
    let chat = db
        .prepare(
            None,
            provider,
            Assistant::default(),
            Turn::Send(vec![Part::Text("第一页".into())]),
        )
        .unwrap()
        .chat;
    with_desktop(cx, path, move |view, cx| {
        cx.update(|window, cx| {
            let composer = view.read(cx).composer.clone();
            composer.update(cx, |input, cx| {
                input.replace_and_mark_text_in_range(None, "n", Some(1..1), window, cx);
                input.replace_and_mark_text_in_range(None, "ni", Some(2..2), window, cx);
                input.replace_text_in_range(None, "你", window, cx);
                input.replace_and_mark_text_in_range(None, "hao", Some(3..3), window, cx);
                input.replace_text_in_range(None, "好", window, cx);
                assert_eq!(input.value(), "你好");
            });
            view.update(cx, |view, cx| {
                view.open(Some(chat.id.clone()), None, window, cx)
            });
        });
        cx.run_until_parked();
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                assert!(view.composer.read(cx).value().is_empty());
                view.open(None, None, window, cx);
                assert_eq!(view.composer.read(cx).value(), "你好");
            })
        });
    });
}

#[gpui_kit::test]
fn saved_drafts_restore_and_auto_save_for_each_conversation(cx: &mut TestAppContext) {
    use chatquay::store::{StoredAttachment, StoredDraft};
    use std::time::Duration;

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    let attachment = dir.path().join("notes.txt");
    db.save_drafts(vec![
        (
            None,
            StoredDraft {
                text: "新对话草稿".into(),
                ..Default::default()
            },
        ),
        (
            Some(chat.id.clone()),
            StoredDraft {
                text: "原草稿".into(),
                files: vec![StoredAttachment::File(attachment.clone())],
                ..Default::default()
            },
        ),
    ])
    .unwrap();
    with_desktop(cx, path.clone(), |view, cx| {
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                assert_eq!(view.composer.read(cx).value(), "新对话草稿");
                view.open(Some(chat.id.clone()), None, window, cx);
            });
        });
        cx.run_until_parked();
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                assert_eq!(view.composer.read(cx).value(), "原草稿");
                assert!(matches!(&view.draft.files[0], super::Attachment::File(path) if *path == attachment));
                view.composer.update(cx, |input, cx| input.set_value("更新后的草稿", window, cx));
                view.draft_changed(window, cx);
            });
        });
        cx.run_until_parked();
        cx.executor().advance_clock(Duration::from_millis(300));
        cx.run_until_parked();
        let saved = Store::open(&path)
            .unwrap()
            .draft(Some(&chat.id))
            .unwrap()
            .unwrap();
        assert_eq!(saved.text, "更新后的草稿");
        assert_eq!(db.draft(None).unwrap().unwrap().text, "新对话草稿");
    });
}

#[gpui_kit::test]
fn editing_requires_confirmation_and_restores_the_unsent_draft(cx: &mut TestAppContext) {
    use super::{Attachment, panels::Panel};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let assistant = Assistant::default();
    let chat = db
        .prepare(
            None,
            model.clone(),
            assistant.clone(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    db.prepare(
        Some(&chat.id),
        model,
        assistant,
        Turn::Send(vec![Part::Text("Follow-up".into())]),
    )
    .unwrap();
    let original = db.message(&chat.id, 1).unwrap();
    let attachment = dir.path().join("draft.txt");
    with_desktop(cx, path, |view, cx| {
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                view.open(Some(chat.id.clone()), None, window, cx);
            });
        });
        cx.run_until_parked();
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                view.set_draft(
                    super::Draft {
                        text: "Unsent draft".into(),
                        files: vec![Attachment::File(attachment.clone())],
                        ..Default::default()
                    },
                    window,
                    cx,
                );
                view.start_edit(&original, window, cx);
                view.send(None, window, cx);
            });
        });
        cx.run_until_parked();
        assert_eq!(db.message(&chat.id, 2).unwrap().text(), "Follow-up");
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                assert!(matches!(view.panel, Some(Panel::ReplaceMessages)));
                view.close_panel(window, cx);
                assert_eq!(view.composer.read(cx).value(), "Question");
                view.restore_draft(window, cx);
                assert_eq!(view.composer.read(cx).value(), "Unsent draft");
                assert!(
                    matches!(&view.draft.files[..], [Attachment::File(path)] if path == &attachment)
                );
            });
        });
    });
}

#[gpui_kit::test]
fn opening_a_message_search_result_highlights_it_temporarily(cx: &mut TestAppContext) {
    use std::time::Duration;

    use super::Search;

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let mut chat_id = None;
    for seq in 1..=48 {
        let text = if seq == 5 {
            "Search needle"
        } else {
            "Other message"
        };
        let chat = db
            .prepare(
                chat_id.as_deref(),
                model.clone(),
                Assistant::default(),
                Turn::Send(vec![Part::Text(text.into())]),
            )
            .unwrap()
            .chat;
        chat_id = Some(chat.id);
    }
    with_desktop(cx, path, |view, cx| {
        cx.dispatch_action(Search);
        cx.simulate_input("Search needle");
        cx.run_until_parked();
        cx.executor().advance_clock(Duration::from_millis(120));
        cx.run_until_parked();
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        cx.update(|_, cx| {
            assert!(view.read(cx).history.highlights(5));
            assert!(!view.read(cx).history.highlights(6));
            assert!(!view.read(cx).history.list.is_following_tail());
        });
        cx.executor().advance_clock(Duration::from_secs(2));
        cx.run_until_parked();
        cx.update(|_, cx| assert!(!view.read(cx).history.highlights(5)));
    });
}

#[gpui_kit::test]
fn mixed_height_history_keeps_anchor_when_prepending(cx: &mut TestAppContext) {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let provider = db_provider(&db);
    let chat = db
        .prepare(
            None,
            provider,
            Assistant::default(),
            Turn::Send(vec![Part::Text("起点".into())]),
        )
        .unwrap()
        .chat;
    for seq in 2..=2_048 {
        let text = format!(
            "回复 {seq}\n\n{}",
            "中文和 variable height.\n\n".repeat(seq % 9)
        );
        db.append_answer(
            &chat.id,
            vec![Part::Text(text)],
            Usage::default(),
            ReplySource {
                provider: "Fixture".into(),
                model: "fixture".into(),
            },
        )
        .unwrap();
    }
    with_desktop(cx, path, move |view, cx| {
        let id = chat.id;
        cx.update(|window, cx| {
            view.update(cx, |view, cx| view.open(Some(id.clone()), None, window, cx))
        });
        cx.run_until_parked();
        cx.update(|_, cx| {
            view.update(cx, |view, _| {
                assert_eq!(view.history.list.item_count(), PAGE);
                view.history.list.set_follow_mode(FollowMode::Normal);
                view.history.list.scroll_to(ListOffset {
                    item_ix: 7,
                    offset_in_item: px(12.),
                });
            })
        });
        cx.update(|window, cx| view.update(cx, |view, cx| view.page(false, window, cx)));
        cx.run_until_parked();
        cx.update(|_, cx| {
            let view = view.read(cx);
            assert_eq!(view.history.list.item_count(), 2 * PAGE);
            let anchor = view.history.list.logical_scroll_top();
            assert_eq!(anchor.item_ix, 7 + PAGE);
            assert_eq!(anchor.offset_in_item, px(12.));
            assert!(view.history.list.bounds_for_item(anchor.item_ix).is_some());
        });
        let start = std::time::Instant::now();
        for _ in 0..10 {
            cx.update(|window, cx| {
                view.update(cx, |view, cx| {
                    view.history.list.scroll_to(ListOffset {
                        item_ix: 7,
                        offset_in_item: px(12.),
                    });
                    view.page(false, window, cx);
                })
            });
            cx.run_until_parked();
            cx.update(|_, cx| {
                let view = view.read(cx);
                assert!(view.history.list.item_count() <= 256);
                assert_eq!(view.history.list.logical_scroll_top().item_ix, 7 + PAGE);
            });
        }
        cx.update(|_, cx| {
            let view = view.read(cx);
            assert!(view.history.newer);
            assert!(!view.history.list.is_following_tail());
        });
        let before = cx.update(|_, cx| view.read(cx).history.location().unwrap());
        cx.update(|window, cx| view.update(cx, |view, cx| view.open(None, None, window, cx)));
        cx.update(|window, cx| view.update(cx, |view, cx| view.open(Some(id), None, window, cx)));
        cx.run_until_parked();
        cx.update(|_, cx| assert_eq!(view.read(cx).history.location(), Some(before)));
        println!("10 offscreen history prepends: {:?}", start.elapsed());
    });
}

fn db_provider(db: &Store) -> Model {
    let mut provider = Provider {
        id: id(),
        name: "Fixture".into(),
        api: Api::Chat,
        base_url: "http://127.0.0.1/v1".into(),
        models: vec!["fixture".into()],
        effort: String::new(),
    };
    db.save_provider(&mut provider).unwrap();
    Model {
        provider: provider.id,
        name: "fixture".into(),
    }
}

#[gpui_kit::test]
fn composer_keeps_newlines_and_keyboard_model_filter_selects(cx: &mut TestAppContext) {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let mut provider = db.provider(&model.provider).unwrap();
    provider.models.push("second-model".into());
    db.save_provider(&mut provider).unwrap();
    with_desktop(cx, path, move |view, cx| {
        cx.simulate_input("hi");
        cx.simulate_keystrokes("enter");
        cx.simulate_input("world");
        cx.update(|_, cx| {
            let view = view.read(cx);
            assert_eq!(view.composer.read(cx).value(), "hi\nworld");
            assert!(view.preparing.is_empty());
        });
        cx.simulate_keystrokes(if cfg!(target_os = "macos") {
            "cmd-shift-m"
        } else {
            "ctrl-shift-m"
        });
        cx.run_until_parked();
        cx.simulate_input("second");
        cx.simulate_keystrokes("enter");
        cx.update(|_, cx| {
            let state = view.read(cx);
            assert_eq!(state.model.as_ref().unwrap().name, "second-model");
            assert!(state.panel.is_none());
            assert_eq!(state.composer.read(cx).value(), "hi\nworld");
        });
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn live_reasoning_can_expand_copy_and_receive_more_text(cx: &mut TestAppContext) {
    use gpui::Modifiers;

    use super::{CancellationToken, Delta, Live};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    let chat = chat.id;
    with_desktop(cx, path, |view, cx| {
        let mut run = String::new();
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                let reply = Live::new(CancellationToken::new(), cx);
                run = reply.id.clone();
                view.live.insert(chat.clone(), reply);
                view.open(Some(chat.clone()), None, window, cx);
                view.delta(
                    &chat,
                    &run,
                    Delta {
                        reasoning: "First **literal**".into(),
                        ..Default::default()
                    },
                    window,
                    cx,
                );
                assert!(view.current_reply().unwrap().reasoning_view.is_none());
            });
        });
        cx.run_until_parked();
        let toggle = cx.debug_bounds("live-reasoning").unwrap().center();
        cx.simulate_click(toggle, Modifiers::none());
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                assert!(view.current_reply().unwrap().reasoning_view.is_some());
                view.delta(
                    &chat,
                    &run,
                    Delta {
                        reasoning: " and <b>next</b>.".into(),
                        text: "Answer".into(),
                    },
                    window,
                    cx,
                );
            });
        });
        cx.run_until_parked();
        cx.update(|_, cx| {
            let reasoning = view
                .read(cx)
                .current_reply()
                .unwrap()
                .reasoning_view
                .clone()
                .unwrap();
            reasoning.update(cx, |view, cx| {
                view.select_all(cx);
                assert_eq!(view.selected_text(), "First **literal** and <b>next</b>.\n");
            });
            assert!(view.read(cx).history.list.is_following_tail());
        });
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn temporary_model_updates_the_conversation_without_changing_the_provider(cx: &mut TestAppContext) {
    use gpui::Modifiers;

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let mut db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let chat = db
        .prepare(
            None,
            model.clone(),
            Assistant::default(),
            Turn::Send(vec![Part::Text("Question".into())]),
        )
        .unwrap()
        .chat;
    with_desktop(cx, path, |view, cx| {
        cx.update(|window, cx| {
            view.update(cx, |view, cx| {
                view.open(Some(chat.id.clone()), None, window, cx)
            });
        });
        cx.run_until_parked();
        cx.update(|window, cx| {
            view.update(cx, |view, cx| view.open_models(window, cx));
        });
        cx.simulate_input("temporary/model");
        let manual = cx.debug_bounds("manual-model").unwrap().center();
        cx.simulate_click(manual, Modifiers::none());
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        let selected = cx.update(|_, cx| view.read(cx).selected.as_ref().unwrap().clone());
        assert_eq!(selected.id, chat.id);
        assert_eq!(selected.model.name, "temporary/model");
        assert_eq!(selected.model.provider, model.provider);
        assert_eq!(db.message(&chat.id, 1).unwrap().text(), "Question");
        assert_eq!(db.provider(&model.provider).unwrap().models, ["fixture"]);
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn assistant_preferred_model_distinguishes_providers(cx: &mut TestAppContext) {
    use gpui::{Modifiers, point};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    let db = Store::open(&path).unwrap();
    let model = db_provider(&db);
    let mut second = db.provider(&model.provider).unwrap();
    second.id = id();
    second.name = "Second provider".into();
    db.save_provider(&mut second).unwrap();
    with_desktop(cx, path.clone(), |_, cx| {
        cx.dispatch_action(super::OpenSettings);
        for selector in ["settings-assistants", "settings-add-assistant"] {
            let position = cx.debug_bounds(selector).unwrap().center();
            cx.simulate_click(position, Modifiers::none());
        }
        cx.simulate_input("Reviewer");
        let model_picker = cx.debug_bounds("assistant-preferred-model").unwrap();
        cx.simulate_click(
            point(model_picker.center().x, model_picker.bottom() - px(8.)),
            Modifiers::none(),
        );
        cx.run_until_parked();
        cx.simulate_input("Second provider");
        cx.simulate_keystrokes("down enter");
        cx.run_until_parked();
        let save = cx.debug_bounds("panel-save").unwrap().center();
        cx.simulate_click(save, Modifiers::none());
        cx.run_until_parked();

        let workspace = Store::open(&path).unwrap().workspace().unwrap();
        assert_eq!(workspace.assistants[0].name, "Reviewer");
        assert_eq!(
            workspace.assistants[0].model.as_ref().unwrap().provider,
            second.id
        );
    });
}

#[cfg(debug_assertions)]
#[gpui_kit::test]
fn add_provider_is_editable_from_composer_and_settings(cx: &mut TestAppContext) {
    use gpui::{Modifiers, point};

    use super::{OpenSettings, panels::Panel};

    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("workspace.sqlite");
    with_desktop(cx, path.clone(), |view, cx| {
        let composer_model = cx.debug_bounds("composer-model").unwrap().center();
        cx.simulate_click(composer_model, Modifiers::none());
        cx.update(|_, cx| assert!(matches!(view.read(cx).panel, Some(Panel::Provider(_)))));
        let name = cx.debug_bounds("profile-name").unwrap();
        cx.simulate_click(
            point(name.center().x, name.bottom() - px(8.)),
            Modifiers::none(),
        );
        cx.update(|_, cx| assert!(matches!(view.read(cx).panel, Some(Panel::Provider(_)))));

        cx.simulate_click(point(px(5.), px(5.)), Modifiers::none());
        cx.update(|_, cx| assert!(view.read(cx).panel.is_none()));

        cx.dispatch_action(OpenSettings);
        let add_provider = cx.debug_bounds("settings-add-provider").unwrap().center();
        cx.simulate_click(add_provider, Modifiers::none());
        cx.update(|_, cx| assert!(matches!(view.read(cx).panel, Some(Panel::Provider(_)))));

        for (field, value) in [
            ("profile-name", "Local fixture"),
            ("profile-base", "http://127.0.0.1:12345/v1"),
            ("profile-models", "demo"),
        ] {
            let bounds = cx.debug_bounds(field).unwrap();
            cx.simulate_click(
                point(bounds.center().x, bounds.bottom() - px(8.)),
                Modifiers::none(),
            );
            cx.simulate_input(value);
        }
        let save = cx.debug_bounds("panel-save").unwrap().center();
        cx.simulate_click(save, Modifiers::none());
        cx.run_until_parked();
        assert!(cx.debug_bounds("settings-add-provider").is_some());
        cx.simulate_keystrokes("escape");
        cx.update(|_, cx| assert!(view.read(cx).panel.is_none()));
        let workspace = Store::open(&path).unwrap().workspace().unwrap();
        assert_eq!(workspace.providers.len(), 1);
        assert_eq!(workspace.providers[0].name, "Local fixture");
        assert_eq!(workspace.providers[0].models, ["demo"]);
    });
}

use std::borrow::Cow;

use gpui::{App, Hsla, Pixels, px, rgb};
use gpui_kit::component::{ActiveTheme, Theme};

pub(super) const READING_WIDTH: Pixels = px(744.);
pub(super) const SIDEBAR_WIDTH: Pixels = px(224.);
pub(super) const COLLAPSE_SIDEBAR_AT: Pixels = px(920.);

pub(crate) fn load_fonts(cx: &App) -> anyhow::Result<()> {
    cx.text_system().add_fonts(vec![
        Cow::Borrowed(include_bytes!("../../assets/Geist.ttf").as_slice()),
        Cow::Borrowed(include_bytes!("../../assets/GeistMono.ttf").as_slice()),
        Cow::Borrowed(include_bytes!("../../assets/SourceSerif4-Regular.ttf").as_slice()),
    ])
}

pub(super) fn apply(cx: &mut App) {
    let dark = cx.theme().is_dark();
    let [
        paper,
        surface,
        sidebar,
        tint,
        border,
        ink,
        muted,
        clay,
        hover,
        danger,
    ] = if dark {
        [
            0x1e1b18, 0x2b2621, 0x25211d, 0x36302a, 0x4a4138, 0xf0e9de, 0xb8ada0, 0xe5a184,
            0xd6ccbc, 0xffaca3,
        ]
    } else {
        [
            0xf8f5ef, 0xfffcf7, 0xf0ebe2, 0xece5da, 0xd9d0c3, 0x28241f, 0x665e55, 0x9d5035,
            0x443a30, 0x9d3029,
        ]
    }
    .map(|value| Hsla::from(rgb(value)));
    let control_outline = Hsla::from(rgb(if dark { 0x8f8074 } else { 0x8a7a6b }));

    Theme::update(cx, |theme| {
        theme.font_family = "Geist".into();
        theme.mono_font_family = "Geist Mono".into();
        theme.radius = px(8.);
        theme.radius_lg = px(16.);
        theme.background = paper;
        theme.foreground = ink;
        theme.sidebar = sidebar;
        theme.sidebar_foreground = ink;
        theme.popover = surface;
        theme.popover_foreground = ink;
        theme.border = border;
        theme.input = control_outline;
        theme.secondary = tint;
        theme.secondary_foreground = ink;
        theme.muted = tint;
        theme.muted_foreground = muted;
        theme.accent = tint;
        theme.accent_foreground = ink;
        theme.primary = ink;
        theme.primary_foreground = paper;
        theme.primary_hover = hover;
        theme.primary_active = hover;
        theme.ring = clay;
        theme.caret = clay;
        theme.link = clay;
        theme.danger = danger;
        theme.danger_foreground = paper;
    });
}

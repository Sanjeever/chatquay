use std::borrow::Cow;

use gpui::{App, Hsla, Pixels, Rems, px, rems, rgb};
use gpui_kit::component::{ActiveTheme, Theme};

pub(super) const READING_WIDTH: Pixels = px(744.);
pub(super) const SIDEBAR_WIDTH: Rems = rems(15.5);
pub(super) const SIDEBAR_BREAKPOINT: Rems = rems(54.);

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
        canvas,
        surface,
        sidebar,
        selection,
        border,
        ink,
        muted,
        accent,
        accent_ink,
        hover,
        active,
        outline,
        danger,
    ] = if dark {
        [
            0x191b20, 0x21242b, 0x15171b, 0x292f3a, 0x323741, 0xe8ecf3, 0xa6afbf, 0x9bb8fc,
            0x17233a, 0xb1c8ff, 0xc3d4ff, 0x606d82, 0xffabae,
        ]
    } else {
        [
            0xfcfcfd, 0xffffff, 0xf2f4f7, 0xe6ebf3, 0xd9dee7, 0x202630, 0x505e72, 0x315fbb,
            0xffffff, 0x2853a8, 0x234992, 0x8794a8, 0xa12736,
        ]
    }
    .map(|value| Hsla::from(rgb(value)));
    Theme::update(cx, |theme| {
        theme.font_family = ".SystemUIFont".into();
        theme.mono_font_family = "Geist Mono".into();
        theme.radius = px(6.);
        theme.radius_lg = px(10.);
        theme.background = canvas;
        theme.foreground = ink;
        theme.sidebar = sidebar;
        theme.sidebar_foreground = ink;
        theme.sidebar_border = border;
        theme.sidebar_accent = selection;
        theme.sidebar_accent_foreground = ink;
        theme.popover = surface;
        theme.popover_foreground = ink;
        theme.group_box = surface;
        theme.border = border;
        theme.input = outline;
        theme.secondary = selection;
        theme.secondary_foreground = ink;
        theme.muted = selection;
        theme.muted_foreground = muted;
        theme.accent = selection;
        theme.accent_foreground = ink;
        theme.primary = accent;
        theme.primary_foreground = accent_ink;
        theme.primary_hover = hover;
        theme.primary_active = active;
        theme.ring = accent;
        theme.caret = accent;
        theme.link = accent;
        theme.danger = danger;
        theme.danger_foreground = canvas;
    });
}

use std::borrow::Cow;

use gpui::{App, Hsla, Rems, px, rems, rgb};
use gpui_kit::component::{ActiveTheme, Colorize, Theme};

pub(super) const READING_WIDTH: Rems = rems(46.5);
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
        quiet,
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
            0x191b20, 0x21242b, 0x15171b, 0x292f3a, 0x33415a, 0x323741, 0xe8ecf3, 0xa6afbf,
            0x9bb8fc, 0x17233a, 0xb1c8ff, 0xc3d4ff, 0x606d82, 0xffabae,
        ]
    } else {
        [
            0xfcfcfd, 0xffffff, 0xf2f4f7, 0xe6ebf3, 0xdbe6fa, 0xd9dee7, 0x202630, 0x505e72,
            0x315fbb, 0xffffff, 0x2853a8, 0x234992, 0x8794a8, 0xa12736,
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
        theme.group_box_foreground = ink;
        theme.border = border;
        theme.input = outline;
        theme.secondary = quiet;
        theme.secondary_hover = quiet;
        theme.secondary_active = selection;
        theme.secondary_foreground = ink;
        theme.muted = quiet;
        theme.muted_foreground = muted;
        theme.accent = quiet;
        theme.accent_foreground = ink;
        theme.selection = selection;
        theme.colors.list = surface;
        theme.list_hover = quiet;
        theme.list_active = selection;
        theme.primary = accent;
        theme.primary_foreground = accent_ink;
        theme.primary_hover = hover;
        theme.primary_active = active;
        theme.ring = accent;
        theme.caret = accent;
        theme.link = accent;
        theme.link_hover = hover;
        theme.link_active = active;
        theme.danger = danger;
        theme.danger_foreground = canvas;
        theme.danger_hover = danger.mix_oklab(ink, 0.08);
        theme.danger_active = danger.mix_oklab(ink, 0.16);
        theme.button = surface;
        theme.button_foreground = ink;
        theme.button_hover = quiet;
        theme.button_active = selection;
        theme.button_primary = theme.primary;
        theme.button_primary_foreground = theme.primary_foreground;
        theme.button_primary_hover = theme.primary_hover;
        theme.button_primary_active = theme.primary_active;
        theme.button_secondary = theme.secondary;
        theme.button_secondary_foreground = theme.secondary_foreground;
        theme.button_secondary_hover = theme.secondary_hover;
        theme.button_secondary_active = theme.secondary_active;
        theme.button_danger = theme.danger;
        theme.button_danger_foreground = theme.danger_foreground;
        theme.button_danger_hover = theme.danger_hover;
        theme.button_danger_active = theme.danger_active;
    });
}

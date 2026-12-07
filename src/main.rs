#![cfg_attr(all(windows, not(debug_assertions)), windows_subsystem = "windows")]

extern crate gpui_kit as gpui;

mod desktop;

use gpui::{AppContext, Bounds, WindowBounds, WindowOptions, px, size};
use gpui_kit::component::Root;

fn run() -> anyhow::Result<()> {
    let runtime = tokio::runtime::Builder::new_multi_thread()
        .worker_threads(2)
        .enable_all()
        .build()?;
    let handle = runtime.handle().clone();
    if std::env::args_os()
        .nth(1)
        .is_some_and(|arg| arg == "--smoke-test")
    {
        return desktop::smoke(&handle);
    }
    launch(handle);
    Ok(())
}

fn launch(handle: tokio::runtime::Handle) {
    gpui_kit::application()
        .with_assets(gpui_kit::assets::Assets)
        .run(move |cx| {
            gpui_kit::init(cx);
            desktop::bind(cx);
            let fonts: Vec<std::borrow::Cow<'static, [u8]>> = vec![
                include_bytes!("../assets/Geist.ttf").as_slice().into(),
                include_bytes!("../assets/GeistMono.ttf").as_slice().into(),
            ];
            if let Err(error) = cx.text_system().add_fonts(fonts) {
                eprintln!("ChatQuay could not load bundled fonts: {error}");
            }
            cx.on_window_closed(|cx, _| {
                if cx.windows().is_empty() {
                    cx.quit();
                }
            })
            .detach();
            let bounds = Bounds::centered(None, size(px(1160.), px(790.)), cx);
            let result = gpui_kit::open_window(
                WindowOptions {
                    window_bounds: Some(WindowBounds::Windowed(bounds)),
                    window_min_size: Some(size(px(620.), px(480.))),
                    app_id: Some("com.chatquay.desktop".into()),
                    ..Default::default()
                },
                cx,
                move |window, cx| {
                    window.set_window_title("ChatQuay");
                    let view = cx.new(|cx| desktop::Desktop::new(handle, None, window, cx));
                    cx.new(|cx| Root::new(view, window, cx))
                },
            );
            if result.is_ok() {
                cx.activate(true);
            } else {
                eprintln!("ChatQuay could not open its window");
                cx.quit();
            }
        });
}

fn main() -> std::process::ExitCode {
    match run() {
        Ok(()) => std::process::ExitCode::SUCCESS,
        Err(error) => {
            eprintln!("ChatQuay: {error}");
            std::process::ExitCode::FAILURE
        }
    }
}

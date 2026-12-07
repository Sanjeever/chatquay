use std::{
    io::Cursor,
    ops::Range,
    sync::{Arc, LazyLock},
};

use base64::{Engine, engine::general_purpose::STANDARD};
use image::{ImageReader, RgbaImage};
use mermaid_rs_renderer::{
    DiagramKind, RenderOptions, Theme, compute_layout, parse_mermaid, render_svg,
};
use pulldown_cmark::{CodeBlockKind, Event, Options, Parser, Tag, TagEnd};
use ratex_layout::{LayoutOptions, layout, to_display_list, validate_layout};
use ratex_types::{color::Color, math_style::MathStyle};
use regex::Regex;

pub enum Kind {
    Inline,
    Display,
    Diagram,
}

pub struct Atom {
    pub kind: Kind,
    pub source: String,
    pub pixels: RgbaImage,
    pub scale: f32,
    pub baseline: f32,
}

pub struct Document {
    pub markdown: String,
    pub atoms: Vec<Atom>,
}

struct Fragment {
    range: Range<usize>,
    kind: Kind,
    source: String,
}

pub fn prepare(markdown: &str, dark: bool) -> Document {
    let mut fragments = Vec::new();
    let mut protected = Vec::new();
    let mut code = None;
    let options = Options::ENABLE_MATH | Options::ENABLE_TABLES | Options::ENABLE_STRIKETHROUGH;
    for (event, range) in Parser::new_ext(markdown, options).into_offset_iter() {
        match event {
            Event::Start(Tag::CodeBlock(kind)) => {
                let diagram = matches!(&kind,CodeBlockKind::Fenced(label) if label.split_whitespace().next().is_some_and(|s| s.eq_ignore_ascii_case("mermaid")));
                code = Some((range, diagram, String::new()));
            }
            Event::End(TagEnd::CodeBlock) => {
                if let Some((start, diagram, source)) = code.take() {
                    let range = start.start..range.end;
                    protected.push(range.clone());
                    let closed = markdown[range.clone()]
                        .trim_end()
                        .lines()
                        .last()
                        .is_some_and(|line| {
                            let fence = markdown[start.start..].chars().next();
                            fence.is_some_and(|c| {
                                matches!(c, '`' | '~')
                                    && line.trim().len() >= 3
                                    && line.trim().chars().all(|ch| ch == c)
                            })
                        });
                    if diagram && closed {
                        fragments.push(Fragment {
                            range,
                            kind: Kind::Diagram,
                            source,
                        });
                    }
                }
            }
            Event::Text(text) => {
                if let Some((_, true, source)) = &mut code
                    && source.len() <= 16_384
                {
                    source.push_str(&text[..text.floor_char_boundary(16_385 - source.len())]);
                }
            }
            Event::InlineMath(text) => fragments.push(Fragment {
                range,
                kind: Kind::Inline,
                source: text.into_string(),
            }),
            Event::DisplayMath(text) => fragments.push(Fragment {
                range,
                kind: Kind::Display,
                source: text.into_string(),
            }),
            Event::Code(_) | Event::Html(_) | Event::InlineHtml(_) => protected.push(range),
            _ => {}
        }
    }
    static BRACKETS: LazyLock<Regex> =
        LazyLock::new(|| Regex::new(r"(?ms)^[\t ]*\\\[(.*?)\\\][\t ]*$").unwrap());
    for matched in BRACKETS.captures_iter(markdown) {
        let range = matched.get(0).unwrap().range();
        let overlaps = |other: &Range<usize>| range.start < other.end && other.start < range.end;
        if protected.iter().any(overlaps) || fragments.iter().any(|f| overlaps(&f.range)) {
            continue;
        }
        fragments.push(Fragment {
            range,
            kind: Kind::Display,
            source: matched[1].to_owned(),
        });
    }
    fragments.sort_unstable_by_key(|f| f.range.start);
    let mut document = Document {
        markdown: String::with_capacity(markdown.len()),
        atoms: Vec::new(),
    };
    let mut end = 0;
    let mut image_budget = 4_000_000;
    for fragment in fragments.into_iter().take(96) {
        if fragment.range.start < end || image_budget < 1024 {
            continue;
        }
        let Some(atom) = render(fragment.kind, fragment.source, dark) else {
            continue;
        };
        let pixels = atom.pixels.width() * atom.pixels.height();
        if pixels > image_budget {
            continue;
        }
        image_budget -= pixels;
        document
            .markdown
            .push_str(&markdown[end..fragment.range.start]);
        let index = document.atoms.len();
        if matches!(atom.kind, Kind::Inline) {
            document
                .markdown
                .push_str(&format!("`chatquay-inline-{index}`"));
        } else {
            document
                .markdown
                .push_str(&format!("\n\n````chatquay-render\n{index}\n````\n\n"));
        }
        end = fragment.range.end;
        document.atoms.push(atom);
    }
    document.markdown.push_str(&markdown[end..]);
    document
}

fn render(kind: Kind, source: String, dark: bool) -> Option<Atom> {
    match kind {
        Kind::Diagram => Some(Atom {
            pixels: diagram(&source, dark)?,
            source,
            kind,
            scale: 1.5,
            baseline: 0.,
        }),
        Kind::Inline | Kind::Display => {
            if source.len() > 4096 {
                return None;
            }
            let nodes = ratex_parser::parse(&source).ok()?;
            let mut options =
                LayoutOptions::default().with_color(if dark { Color::WHITE } else { Color::BLACK });
            if matches!(kind, Kind::Inline) {
                options.style = MathStyle::Text;
            }
            let layout = layout(&nodes, &options);
            validate_layout(&layout).ok()?;
            let list = to_display_list(&layout);
            if (list.width * (list.height + list.depth)) > 1800.0 || list.width > 100.0 {
                return None;
            }
            let options = ratex_render::RenderOptions {
                font_size: 16.0,
                padding: 1.0,
                device_pixel_ratio: 2.0,
                background_color: Color::new(0., 0., 0., 0.),
                ..Default::default()
            };
            let png = ratex_render::render_to_png(&list, &options).ok()?;
            let pixels = image::load_from_memory_with_format(&png, image::ImageFormat::Png)
                .ok()?
                .into_rgba8();
            Some(Atom {
                pixels,
                source,
                kind,
                scale: 2.,
                baseline: (list.height as f32 * 16.) + 1.,
            })
        }
    }
}

static FONTS: LazyLock<Arc<resvg::usvg::fontdb::Database>> = LazyLock::new(|| {
    let mut fonts = resvg::usvg::fontdb::Database::new();
    fonts.load_system_fonts();
    fonts.set_sans_serif_family(if cfg!(windows) {
        "Segoe UI"
    } else {
        "Helvetica Neue"
    });
    Arc::new(fonts)
});

fn diagram(source: &str, dark: bool) -> Option<RgbaImage> {
    if source.len() > 16_384 {
        return None;
    }
    let graph = parse_mermaid(source).ok()?.graph;
    if graph.nodes.len() > 64 || graph.edges.len() > 96 {
        return None;
    }
    let mut options = RenderOptions::default();
    if dark {
        options.theme = Theme::dark();
    }
    options.theme.font_family = if cfg!(windows) {
        "Segoe UI"
    } else {
        "Helvetica Neue"
    }
    .into();
    if matches!(graph.kind, DiagramKind::State | DiagramKind::Er) {
        options.layout.flowchart.auto_spacing.enabled = false;
        options.layout.node_spacing = 120.0;
    }
    let layout = compute_layout(&graph, &options.theme, &options.layout);
    let svg = render_svg(&layout, &options.theme, &options.layout);
    if svg.len() > 2 * 1024 * 1024 {
        return None;
    }
    let options = resvg::usvg::Options {
        fontdb: FONTS.clone(),
        image_href_resolver: resvg::usvg::ImageHrefResolver {
            resolve_data: Box::new(|_, _, _| None),
            resolve_string: Box::new(|_, _| None),
        },
        ..Default::default()
    };
    let tree = resvg::usvg::Tree::from_str(&svg, &options).ok()?;
    let size = tree.size();
    let scale = 1.5f32.min(1600. / size.width().max(size.height()));
    let width = (size.width() * scale).ceil() as u32;
    let height = (size.height() * scale).ceil() as u32;
    let mut pixmap = resvg::tiny_skia::Pixmap::new(width, height)?;
    resvg::render(
        &tree,
        resvg::tiny_skia::Transform::from_scale(scale, scale),
        &mut pixmap.as_mut(),
    );
    let data = pixmap
        .pixels()
        .iter()
        .flat_map(|pixel| {
            let color = pixel.demultiply();
            [color.red(), color.green(), color.blue(), color.alpha()]
        })
        .collect();
    RgbaImage::from_raw(width, height, data)
}

pub fn attachment(data: &str, edge: u32) -> Option<RgbaImage> {
    let bytes = STANDARD.decode(data).ok()?;
    let mut reader = ImageReader::new(Cursor::new(bytes))
        .with_guessed_format()
        .ok()?;
    let mut limits = image::Limits::default();
    limits.max_image_width = Some(4096);
    limits.max_image_height = Some(4096);
    limits.max_alloc = Some(64 * 1024 * 1024);
    reader.limits(limits);
    let image = reader.decode().ok()?;
    Some(image.thumbnail(edge, edge).into_rgba8())
}

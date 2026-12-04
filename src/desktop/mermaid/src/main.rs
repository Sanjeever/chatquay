use mermaid_rs_renderer::{
    DiagramKind, RenderOptions, Theme, compute_layout, parse_mermaid, render_svg,
};
use std::io::{self, Read, Write};
use std::process::ExitCode;

fn render() -> Option<()> {
    let mut source = String::new();
    io::stdin().take(16385).read_to_string(&mut source).ok()?;
    if source.len() > 16384 {
        return None;
    }
    let mut options = RenderOptions::default();
    let mut args = std::env::args().skip(1);
    if args.next().as_deref() == Some("dark") {
        options.theme = Theme::dark();
    }
    options.theme.font_family = args.next()?;
    // Parse with the diagram grammar. The generic preflight treats class
    // stereotypes such as <<abstract>> as arrows without a source node.
    let graph = parse_mermaid(&source).ok()?.graph;
    if graph.nodes.len() > 64 || graph.edges.len() > 96 {
        return None;
    }
    // Leave space for transition labels and for entity tables with attributes.
    if matches!(graph.kind, DiagramKind::State | DiagramKind::Er) {
        options.layout.flowchart.auto_spacing.enabled = false;
        options.layout.node_spacing = 120.0;
    }
    let layout = compute_layout(&graph, &options.theme, &options.layout);
    let svg = render_svg(&layout, &options.theme, &options.layout);
    if svg.len() > 2 * 1024 * 1024 {
        return None;
    }
    io::stdout().lock().write_all(svg.as_bytes()).ok()
}

fn main() -> ExitCode {
    if render().is_some() {
        ExitCode::SUCCESS
    } else {
        ExitCode::FAILURE
    }
}

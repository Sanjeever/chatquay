use chatquay::rich::{Kind, prepare};

#[test]
fn markdown_inline_and_display_math_and_mermaid_render_offline() {
    let source = concat![
        "# 中文标题\n\n",
        "| 左 | 右 |\n|---|---|\n| α | β |\n\n",
        r"周长 $2\pi r$，`$literal$` 保持原样。",
        "\n\n",
        "$$\\frac{1}{\\sqrt{x}}$$\n\n",
        "\\[\n\\begin{pmatrix} a & b \\\\ c & d \\end{pmatrix}\n\\]\n\n",
        "```mermaid\nflowchart LR\nA[开始] --> B[结束]\n```\n",
    ];
    let rendered = prepare(source, false);
    assert_eq!(rendered.atoms.len(), 4);
    assert!(matches!(rendered.atoms[0].kind, Kind::Inline));
    assert!(matches!(rendered.atoms[1].kind, Kind::Display));
    assert!(matches!(rendered.atoms[2].kind, Kind::Display));
    assert!(matches!(rendered.atoms[3].kind, Kind::Diagram));
    assert!(rendered.markdown.contains("| α | β |"));
    assert!(rendered.markdown.contains("`$literal$`"));
    for atom in rendered.atoms {
        assert!(atom.pixels.width() > 5 && atom.pixels.height() > 5);
        assert!(atom.pixels.pixels().any(|pixel| pixel[3] > 0));
    }
}

#[test]
fn mermaid_gallery_and_incomplete_fences() {
    let gallery = include_str!("fixtures/mermaid-gallery.md");
    let complete = gallery.matches("```mermaid").count();
    let rendered = prepare(gallery, true);
    assert_eq!(rendered.atoms.len(), complete);
    assert_eq!(
        prepare("```mermaid\nflowchart LR\nA --> B\n", false)
            .atoms
            .len(),
        0
    );
}

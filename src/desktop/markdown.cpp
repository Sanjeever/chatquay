#include "markdown.h"
#include <QFontDatabase>
#include <QImage>
#include <QRegularExpression>
#include <QSyntaxHighlighter>
#include <QTextBlock>
#include <QTextDocument>
#include <QTextCursor>
#include <QUuid>

static bool codeBlock(const QTextBlock &block) {
    const auto format = block.blockFormat();
    return block.isValid() && (format.hasProperty(QTextFormat::BlockCodeFence) ||
                               format.hasProperty(QTextFormat::BlockCodeLanguage));
}
class CodeColors final : public QSyntaxHighlighter {
public:
    using QSyntaxHighlighter::QSyntaxHighlighter;
    bool dark = false;
    void highlightBlock(const QString &line) override {
        if (!codeBlock(currentBlock()))
            return;
        static const QRegularExpression token(QStringLiteral(
            R"rx(("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(//.*$|\#.*$)|\b(if|else|for|while|return|def|class|struct|const|auto|int|let|var|function|fn|import|from|true|false|null|SELECT|FROM|WHERE)\b|\b(\d+(?:\.\d+)?)\b)rx"));
        auto hits = token.globalMatch(line);
        while (hits.hasNext()) {
            auto m = hits.next();
            auto color = m.hasCaptured(1)   ? QColor(dark ? "#9fd5b4" : "#26744e")
                         : m.hasCaptured(2) ? QColor(dark ? "#a6b2ac" : "#596962")
                         : m.hasCaptured(3) ? QColor(dark ? "#c5a6e9" : "#74509a")
                                            : QColor(dark ? "#e7bc90" : "#92591d");
            setFormat(m.capturedStart(), m.capturedLength(), color);
        }
    }
};
class MessageDocument final : public QTextDocument {
public:
    explicit MessageDocument(QObject *parent) : QTextDocument(parent), colors(this) {}
    CodeColors colors;
    QString source;

protected:
    QVariant loadResource(int, const QUrl &) override { return QImage(); }
};

void Markdown::render(QQuickTextDocument *view, const QString &source, bool dark) {
    if (!view)
        return;
    auto doc = dynamic_cast<MessageDocument *>(view->textDocument());
    if (!doc) {
        doc = new MessageDocument(view);
        doc->setDefaultFont(view->textDocument()->defaultFont());
        doc->setUndoRedoEnabled(false);
        doc->setDocumentMargin(0);
        view->setTextDocument(doc);
    }
    doc->colors.dark = dark;
    doc->source = source;
    doc->setLayoutEnabled(false);
    doc->setIndentWidth(22);
    doc->setMarkdown(source, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
    const auto fixed = QFontDatabase::systemFont(QFontDatabase::FixedFont).family();
    QTextCursor cursor(doc);
    cursor.beginEditBlock();
    for (auto block = doc->begin(); block.isValid(); block = block.next()) {
        cursor.setPosition(block.position());
        auto format = block.blockFormat();
        const bool code = codeBlock(block);
        format.setLineHeight(code ? 134 : 141, QTextBlockFormat::ProportionalHeight);
        format.setTopMargin(block == doc->begin() ? 0 : code || block.textList() ? 2 : 8);
        format.setBottomMargin(format.headingLevel() ? 5 : 0);
        if (code) {
            format.setLeftMargin(10);
            format.setBackground(QColor(dark ? "#263034" : "#edf1ec"));
        }
        cursor.setBlockFormat(format);
        if (code && block.length() > 1) {
            cursor.movePosition(QTextCursor::EndOfBlock, QTextCursor::KeepAnchor);
            QTextCharFormat monospace;
            monospace.setFontFamilies({fixed});
            cursor.mergeCharFormat(monospace);
        }
    }
    cursor.endEditBlock();
    doc->setLayoutEnabled(true);
}
QString Markdown::codeAt(QQuickTextDocument *view, int position) const {
    auto *doc = view ? dynamic_cast<MessageDocument *>(view->textDocument()) : nullptr;
    if (!doc) return {};
    auto block = doc->findBlock(position);
    if (!codeBlock(block)) return {};
    auto language = block.blockFormat().stringProperty(QTextFormat::BlockCodeLanguage);
    const auto fence = block.blockFormat().stringProperty(QTextFormat::BlockCodeFence);
    // Qt records the language on every paragraph. Tag the opening fence in a scratch
    // document to distinguish consecutive snippets, including two with the same language.
    MessageDocument probe(nullptr);
    probe.setLayoutEnabled(false);
    if (!fence.isEmpty()) {
        const QRegularExpression delimiter(QRegularExpression::escape(fence) + "{3,}([^\r\n]*)");
        auto candidates = delimiter.globalMatch(doc->source);
        const QString tag = QStringLiteral("cq-") + QUuid::createUuid().toString(QUuid::WithoutBraces);
        while (candidates.hasNext()) {
            const auto hit = candidates.next();
            const auto info = hit.captured(1).simplified().section(' ', 0, 0);
            if (info != language) continue;
            QString marked = doc->source;
            marked.insert(hit.capturedStart(1), tag + ' ');
            probe.setMarkdown(marked, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
            auto tagged = probe.findBlock(position);
            if (tagged.blockFormat().stringProperty(QTextFormat::BlockCodeLanguage) == tag) {
                block = tagged;
                language = tag;
                break;
            }
        }
    }
    const auto same = [&](const QTextBlock &other) {
        return codeBlock(other) && other.blockFormat().stringProperty(QTextFormat::BlockCodeFence) == fence &&
               other.blockFormat().stringProperty(QTextFormat::BlockCodeLanguage) == language;
    };
    while (same(block.previous())) block = block.previous();
    QStringList lines;
    do {
        lines.append(block.text());
        block = block.next();
    } while (same(block));
    return lines.join('\n').replace(QChar::LineSeparator, u'\n');
}

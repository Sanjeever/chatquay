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
bool Markdown::isCodePosition(QQuickTextDocument *view, int position) const {
    return view && position >= 0 && codeBlock(view->textDocument()->findBlock(position));
}
QString Markdown::codeAt(QQuickTextDocument *view, int position) const {
    auto *doc = view ? dynamic_cast<MessageDocument *>(view->textDocument()) : nullptr;
    if (!doc) return {};
    auto block = doc->findBlock(position);
    if (!codeBlock(block)) return {};
    int target = 0;
    for (auto prior = block.previous(); prior.isValid(); prior = prior.previous())
        if (codeBlock(prior)) ++target;

    // Qt flattens adjacent fences with the same language. In a scratch document, put
    // a marker after each possible closing fence. Qt treats it as prose after a real
    // close, and as a disposable code line if the fence was an opener or literal.
    const QString marker = QStringLiteral("cq") + QUuid::createUuid().toString(QUuid::Id128);
    static const QRegularExpression fenceLine(QStringLiteral(R"((^|\n)([ \t>]*)(?:`{3,}|~{3,})[ \t]*\r?(?=\n|$))"));
    auto fences = fenceLine.globalMatch(doc->source);
    const QStringView source(doc->source);
    QString marked;
    qsizetype start = 0;
    while (fences.hasNext()) {
        const auto match = fences.next();
        const auto end = match.capturedEnd();
        marked += source.sliced(start, end - start);
        marked += '\n';
        marked += match.capturedView(2);
        marked += marker;
        start = end;
    }
    marked += source.sliced(start);
    MessageDocument probe(nullptr);
    probe.setLayoutEnabled(false);
    probe.setMarkdown(marked, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
    QStringList lines;
    int ordinal = 0;
    bool selected = false;
    for (auto part = probe.begin(); part.isValid(); part = part.next()) {
        if (!codeBlock(part)) {
            if (selected) break;
            lines.clear();
        } else if (part.text().trimmed() != marker) {
            lines.append(part.text());
            if (ordinal++ == target) selected = true;
        }
    }
    return selected ? lines.join('\n').replace(QChar::LineSeparator, u'\n') : QString{};
}

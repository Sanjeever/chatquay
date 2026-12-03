#include "markdown.h"
#include <QFontDatabase>
#include <QImage>
#include <QRegularExpression>
#include <QSyntaxHighlighter>
#include <QTextBlock>
#include <QTextDocument>
#include <QTextCursor>

class CodeColors final : public QSyntaxHighlighter {
public:
    using QSyntaxHighlighter::QSyntaxHighlighter;
    bool dark = false;
    void highlightBlock(const QString &line) override {
        auto format = currentBlock().blockFormat();
        if (!format.hasProperty(QTextFormat::BlockCodeFence) &&
            !format.hasProperty(QTextFormat::BlockCodeLanguage))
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
    doc->setLayoutEnabled(false);
    doc->setIndentWidth(22);
    doc->setMarkdown(source, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
    const auto fixed = QFontDatabase::systemFont(QFontDatabase::FixedFont).family();
    QTextCursor cursor(doc);
    cursor.beginEditBlock();
    for (auto block = doc->begin(); block.isValid(); block = block.next()) {
        cursor.setPosition(block.position());
        auto format = block.blockFormat();
        const bool code = format.hasProperty(QTextFormat::BlockCodeFence) ||
                          format.hasProperty(QTextFormat::BlockCodeLanguage);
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

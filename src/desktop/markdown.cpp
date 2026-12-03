#include "markdown.h"
#include <QImage>
#include <QRegularExpression>
#include <QSyntaxHighlighter>
#include <QTextBlock>
#include <QTextDocument>

class MessageDocument final : public QTextDocument {
public:
    using QTextDocument::QTextDocument;

protected:
    QVariant loadResource(int, const QUrl &) override { return QImage(); }
};
class CodeColors final : public QSyntaxHighlighter {
public:
    using QSyntaxHighlighter::QSyntaxHighlighter;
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
            auto color = m.hasCaptured(1)   ? QColor("#388554")
                         : m.hasCaptured(2) ? QColor("#85888d")
                         : m.hasCaptured(3) ? QColor("#9771c7")
                                            : QColor("#ad7434");
            setFormat(m.capturedStart(), m.capturedLength(), color);
        }
    }
};
void Markdown::render(QQuickTextDocument *view, const QString &source) {
    if (!view)
        return;
    auto doc = dynamic_cast<MessageDocument *>(view->textDocument());
    if (!doc) {
        doc = new MessageDocument(view);
        doc->setDefaultFont(view->textDocument()->defaultFont());
        doc->setUndoRedoEnabled(false);
        doc->setDocumentMargin(0);
        view->setTextDocument(doc);
        new CodeColors(doc);
    }
    doc->setMarkdown(source, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
}

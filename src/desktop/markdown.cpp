#include "markdown.h"
#include "richblocks.h"
#include <QAccessible>
#include <QtConcurrentRun>
#include <QFutureWatcher>
#include <QPointer>
#include <QThreadPool>
#include <QImage>
#include <QCache>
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
            auto color = m.hasCaptured(1)   ? QColor(dark ? "#62c073" : "#297a3a")
                         : m.hasCaptured(2) ? QColor(dark ? "#878787" : "#666666")
                         : m.hasCaptured(3) ? QColor(dark ? "#bf7af0" : "#7820bc")
                                            : QColor(dark ? "#52a8ff" : "#0068d6");
            setFormat(m.capturedStart(), m.capturedLength(), color);
        }
    }
};
class MessageDocument final : public QTextDocument {
public:
    explicit MessageDocument(QObject *parent) : QTextDocument(parent), colors(this) {}
    CodeColors colors;
    QString source;
    QString liveText;
    QString requestedText;
    bool renderedDark = false;
    bool live = false;
    QHash<QUrl, QImage> images;

protected:
    QVariant loadResource(int type, const QUrl &url) override {
        return type == ImageResource ? images.value(url) : QImage();
    }
};

static MessageDocument *document(QQuickTextDocument *view) {
    auto doc = dynamic_cast<MessageDocument *>(view->textDocument());
    if (!doc) {
        doc = new MessageDocument(view);
        doc->setDefaultFont(view->textDocument()->defaultFont());
        doc->setUndoRedoEnabled(false);
        doc->setDocumentMargin(0);
        // Qt Quick's accessible text interface caches the document pointer at construction.
        if (auto *accessible = QAccessible::queryAccessibleInterface(view->parent()))
            QAccessible::deleteAccessibleInterface(QAccessible::uniqueId(accessible));
        view->setTextDocument(doc);
    }
    return doc;
}

static void formatDocument(MessageDocument *doc, const QString &source, bool dark) {
    // Keep layout notifications enabled so TextEdit invalidates the old glyphs in its viewport.
    doc->colors.dark = dark;
    doc->renderedDark = dark;
    doc->source = source;
    doc->setIndentWidth(22);
    doc->setMarkdown(source, {QTextDocument::MarkdownDialectGitHub, QTextDocument::MarkdownNoHTML});
    const QColor linkColor(dark ? "#52a8ff" : "#0068d6");
    const QColor codeBackground(dark ? "#111111" : "#f5f5f5");
    const QColor inlineCodeBackground(dark ? "#1a1a1a" : "#f2f2f2");
    QTextCursor cursor(doc);
    cursor.beginEditBlock();
    for (auto block = doc->begin(); block.isValid(); block = block.next()) {
        cursor.setPosition(block.position());
        auto format = block.blockFormat();
        const bool code = codeBlock(block);
        format.setLineHeight(code ? 138 : 155, QTextBlockFormat::ProportionalHeight);
        format.setTopMargin(block == doc->begin() ? 0 : code || block.textList() ? 3 : 8);
        format.setBottomMargin(format.headingLevel() ? 6 : 0);
        if (code) {
            format.setNonBreakableLines(false);
            format.setLeftMargin(12);
            format.setRightMargin(8);
            format.setBackground(codeBackground);
        }
        cursor.setBlockFormat(format);
        if (code && block.length() > 1) {
            cursor.movePosition(QTextCursor::EndOfBlock, QTextCursor::KeepAnchor);
            QTextCharFormat monospace;
            monospace.setFontFamilies({QStringLiteral("Geist Mono")});
            cursor.mergeCharFormat(monospace);
        } else if (!code) {
            for (auto it = block.begin(); !it.atEnd(); ++it) {
                const auto fragment = it.fragment();
                if (!fragment.isValid()) continue;
                const auto charFormat = fragment.charFormat();
                if (charFormat.isAnchor()) {
                    cursor.setPosition(fragment.position());
                    cursor.setPosition(fragment.position() + fragment.length(), QTextCursor::KeepAnchor);
                    QTextCharFormat linkFormat;
                    linkFormat.setForeground(linkColor);
                    cursor.mergeCharFormat(linkFormat);
                } else if (charFormat.fontFixedPitch()) {
                    cursor.setPosition(fragment.position());
                    cursor.setPosition(fragment.position() + fragment.length(), QTextCursor::KeepAnchor);
                    QTextCharFormat inlineCode;
                    inlineCode.setFontFamilies({QStringLiteral("Geist Mono")});
                    inlineCode.setBackground(inlineCodeBackground);
                    cursor.mergeCharFormat(inlineCode);
                }
            }
        }
    }
    cursor.endEditBlock();
}
void Markdown::pause() {
    ++revision;
    ticket.reset();
    pending = {};
}

void Markdown::appendLive(QQuickTextDocument *view, const QString &source) {
    if (!view) return;
    auto *doc = document(view);
    if (doc->live && doc->liveText == source) return;
    if (!doc->live || !source.startsWith(doc->liveText)) {
        pause();
        doc->clear();
        doc->liveText.clear();
        doc->requestedText.clear();
        doc->images.clear();
        doc->live = true;
    }
    QTextCursor cursor(doc);
    cursor.movePosition(QTextCursor::End);
    cursor.insertText(source.mid(doc->liveText.size()), QTextCharFormat());
    doc->liveText = source;
}

static bool formatRichDocument(MessageDocument *doc, const QByteArray &utf8, const QList<RichBlock> &ready,
                               bool dark, qreal width, bool live) {
    const auto prefix = QUuid::createUuid().toString(QUuid::Id128);
    QByteArray markdown;
    qsizetype end = 0;
    QHash<QString, QString> originals;
    doc->images.clear();
    for (const auto &block : ready) {
        if (block.image.isNull()) continue;
        const auto url = "chatquay-render:" + prefix + QString::number(block.start);
        originals.insert(url, QString::fromUtf8(utf8.sliced(block.start, block.end - block.start)));
        doc->images.insert(QUrl(url), block.image);
        markdown += QByteArrayView(utf8).sliced(end, block.start - end);
        if (block.kind != RichBlock::InlineMath) markdown += "\n\n";
        markdown += "![rendered](" + url.toLatin1() + ")";
        if (block.kind != RichBlock::InlineMath) markdown += "\n\n";
        end = block.end;
    }
    if (!live) markdown += QByteArrayView(utf8).sliced(end);
    if (!originals.isEmpty()) {
        formatDocument(doc, QString::fromUtf8(markdown), dark);
        for (auto b = doc->begin(); b.isValid(); b = b.next()) {
            for (auto it = b.begin(); !it.atEnd(); ++it) {
                const auto fragment = it.fragment();
                if (!fragment.charFormat().isImageFormat()) continue;
                auto image = fragment.charFormat().toImageFormat();
                if (!originals.contains(image.name())) continue;
                const auto size = doc->images.value(QUrl(image.name())).deviceIndependentSize();
                const qreal scale = qMin(1., qMax(1., width) / size.width());
                image.setWidth(size.width() * scale);
                image.setHeight(size.height() * scale);
                image.setVerticalAlignment(QTextCharFormat::AlignMiddle);
                image.setProperty(QTextFormat::ImageAltText, originals.value(image.name()));
                QTextCursor c(doc);
                c.setPosition(fragment.position());
                c.movePosition(QTextCursor::NextCharacter, QTextCursor::KeepAnchor);
                c.setCharFormat(image);
            }
        }
        if (live) {
            QTextCursor tail(doc);
            tail.movePosition(QTextCursor::End);
            tail.insertText(doc->liveText.mid(QString::fromUtf8(utf8.first(end)).size()), QTextCharFormat());
        }
        return true;
    }
    return false;
}

void Markdown::render(QQuickTextDocument *view, const QString &source, bool dark, qreal width, qreal dpr, bool live) {
    if (!view) return;
    auto *doc = document(view);
    const auto utf8 = source.toUtf8();
    auto blocks = richBlocks(utf8);
    if (live && blocks.isEmpty()) return;
    pause();
    const auto version = revision;
    // Recreate visible editors from finished blocks without waiting for the worker.
    static QCache<QString, QList<RichBlock>> finishedReplies(24 * 1024);
    QString cacheKey;
    if (!live) {
        const bool retain = !doc->live && !doc->images.isEmpty() && doc->requestedText == source && doc->renderedDark == dark;
        doc->live = false;
        doc->liveText.clear();
        doc->requestedText = source;
        if (!blocks.isEmpty()) {
            cacheKey = QString::number(dpr) + '/' + QString::number(dark) + '/' + doc->defaultFont().key() + '/' + source;
            if (const auto hit = finishedReplies.object(cacheKey)) {
                formatRichDocument(doc, utf8, *hit, dark, width, false);
                emit formatted();
                emit layoutReady();
                return;
            }
        }
        if (!retain) {
            doc->images.clear();
            formatDocument(doc, source, dark);
            emit formatted();
        }
    }
    if (blocks.isEmpty()) {
        emit layoutReady();
        return;
    }
    ticket = std::make_shared<int>(0);
    auto start = [this, version, doc = QPointer<MessageDocument>(doc), utf8, blocks = std::move(blocks),
                  dark, width, dpr, live, cacheKey]() mutable {
        if (!doc) return;
        working = true;
        auto *watch = new QFutureWatcher<QList<RichBlock>>(this);
        connect(watch, &QFutureWatcherBase::finished, this, [=, this] {
            if (doc && version == revision) {
                const auto ready = watch->result();
                if (formatRichDocument(doc, utf8, ready, dark, width, live)) {
                    if (!live) {
                        qsizetype bytes = cacheKey.size() * 2;
                        for (const auto &block : ready)
                            bytes += block.image.sizeInBytes() + block.expression.size() * 2 + sizeof(RichBlock);
                        finishedReplies.insert(cacheKey, new QList<RichBlock>(ready), 1 + bytes / 1024);
                    }
                    emit formatted();
                }
                emit layoutReady();
            }
            watch->deleteLater();
            working = false;
            if (auto next = std::exchange(pending, {})) next();
        });
        static QThreadPool pool;
        pool.setMaxThreadCount(1);
        watch->setFuture(QtConcurrent::run(&pool, [blocks = std::move(blocks), font = doc->defaultFont(), dark, dpr,
                                                   current = std::weak_ptr(ticket)]() mutable {
            drawRichBlocks(blocks, font, dark, qBound(1., dpr, 3.), [&current] { return current.expired(); });
            return blocks;
        }));
    };
    if (working) pending = std::move(start);
    else start();
}

QString Markdown::renderedSourceAt(QQuickTextDocument *view, int position) const {
    auto *doc = view ? dynamic_cast<MessageDocument *>(view->textDocument()) : nullptr;
    if (!doc || doc->images.isEmpty() || position < 0 || position >= doc->characterCount()) return {};
    QTextCursor c(doc);
    if (doc->characterAt(position) == QChar::ObjectReplacementCharacter) ++position;
    c.setPosition(position);
    const auto format = c.charFormat().toImageFormat();
    return doc->images.contains(QUrl(format.name())) ? format.property(QTextFormat::ImageAltText).toString() : QString{};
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

#pragma once
#include <QFont>
#include <QImage>
#include <QList>
#include <functional>

struct RichBlock {
    enum Kind { InlineMath, DisplayMath, Mermaid } kind;
    qsizetype start, end; // UTF-8 byte offsets in the original Markdown.
    QString expression;
    QImage image;
};

QList<RichBlock> richBlocks(const QByteArray &source);
void drawRichBlocks(QList<RichBlock> &blocks, const QFont &font, bool dark, qreal dpr,
                    const std::function<bool()> &cancelled = {});

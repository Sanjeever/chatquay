#include "richblocks.h"
#include "flowchart.h"
#include "mermaiddiagram.h"
#include <jkqtmathtext/jkqtmathtext.h>
#include <md4c.h>
#include <QCache>
#include <QPainter>
#include <QtMath>

namespace {
struct Scan {
    const QByteArray &source;
    const QByteArray &input;
    QList<RichBlock> blocks;
    int dollars = 0;
    qsizetype first = -1, last = -1;
    QByteArray content;
    qsizetype fenceStart = -1;
    int fenceLength = 0;
    qsizetype bracketStart = -1;

    qsizetype offset(const char *p) const {
        const auto distance = quintptr(p) - quintptr(input.constData());
        return distance < quintptr(input.size()) ? qsizetype(distance) : -1;
    }

    void bracket(qsizetype pos) {
        auto slash = pos;
        while (slash > 0 && input[slash - 1] == '\\') --slash;
        if ((pos - slash) % 2 == 0) return;
        if (input[pos] == '[') {
            bracketStart = pos - 1;
            return;
        }
        const auto start = std::exchange(bracketStart, -1);
        if (start < 0 || blocks.size() >= 128) return;
        const auto bodyStart = start + 2;
        const auto body = QByteArrayView(source).sliced(bodyStart, pos - 1 - bodyStart);
        if (body.size() > 4096) return;
        const auto expression = body.trimmed();
        if (!expression.isEmpty())
            blocks.append({RichBlock::DisplayMath, start, pos + 1, QString::fromUtf8(expression), {}});
    }
};

int enterSpan(MD_SPANTYPE type, void *, void *data) {
    auto &s = *static_cast<Scan *>(data);
    if (type == MD_SPAN_LATEXMATH || type == MD_SPAN_LATEXMATH_DISPLAY) {
        s.bracketStart = -1;
        s.dollars = type == MD_SPAN_LATEXMATH ? 1 : 2;
        s.first = s.last = -1;
        s.content.clear();
    }
    return 0;
}
int text(MD_TEXTTYPE type, const char *p, MD_SIZE size, void *data) {
    auto &s = *static_cast<Scan *>(data);
    // MD4C emits an escaped punctuation character as its own normal-text event.
    if (type == MD_TEXT_NORMAL && size == 1 && (*p == '[' || *p == ']'))
        s.bracket(s.offset(p));
    if (type == MD_TEXT_CODE && s.fenceStart >= 0 && s.content.size() <= 16384) {
        const auto offset = s.offset(p);
        s.content.append(offset < 0 ? p : s.source.constData() + offset, qMin<qsizetype>(size, 16385));
        if (offset >= 0) s.last = offset + size;
    }
    if (type == MD_TEXT_LATEXMATH && s.dollars && s.content.size() <= 4096) {
        const auto offset = s.offset(p);
        if (offset >= 0) {
            if (s.first < 0) s.first = offset;
            s.last = offset + size;
        }
        s.content.append(offset < 0 ? p : s.source.constData() + offset, qMin<qsizetype>(size, 4097));
    }
    return 0;
}
int leaveSpan(MD_SPANTYPE type, void *, void *data) {
    auto &s = *static_cast<Scan *>(data);
    if (type != MD_SPAN_LATEXMATH && type != MD_SPAN_LATEXMATH_DISPLAY) return 0;
    const auto count = std::exchange(s.dollars, 0);
    if (s.first <= 0 || s.content.size() > 4096 || s.blocks.size() >= 128) return 0;
    const QByteArray delimiter(count, '$');
    const auto start = s.input.lastIndexOf(delimiter, s.first - 1);
    const auto close = s.input.indexOf(delimiter, s.last);
    if (start < 0 || close < 0 || start + count >= close) return 0;
    const auto body = QString::fromUtf8(s.content);
    if (count == 1 && (body.front().isSpace() || body.back().isSpace())) return 0;
    s.blocks.append({count == 1 ? RichBlock::InlineMath : RichBlock::DisplayMath, start, close + count, body, {}});
    return 0;
}
int enterBlock(MD_BLOCKTYPE type, void *detail, void *data) {
    if (type != MD_BLOCK_CODE) return 0;
    auto &s = *static_cast<Scan *>(data);
    const auto &code = *static_cast<MD_BLOCK_CODE_DETAIL *>(detail);
    if (QByteArrayView(code.lang.text, code.lang.size) != "mermaid") return 0;
    auto pos = s.offset(code.lang.text);
    if (pos < 0) return 0;
    while (pos && (s.input[pos-1] == ' ' || s.input[pos-1] == '\t')) --pos;
    const auto end = pos;
    while (pos && s.input[pos-1] == code.fence_char) --pos;
    if (end - pos < 3) return 0;
    s.fenceStart = pos;
    s.fenceLength = end - pos;
    s.last = end;
    s.content.clear();
    return 0;
}
int leaveBlock(MD_BLOCKTYPE type, void *, void *data) {
    auto &s = *static_cast<Scan *>(data);
    s.bracketStart = -1;
    if (type != MD_BLOCK_CODE || s.fenceStart < 0) return 0;
    const auto start = std::exchange(s.fenceStart, -1);
    if (s.blocks.size() >= 128 || s.content.size() > 16384) return 0;
    const auto newline = s.input.indexOf('\n', s.last);
    if (newline < 0) return 0;
    auto pos = newline + 1;
    while (pos < s.input.size() && (s.input[pos] == ' ' || s.input[pos] == '\t' || s.input[pos] == '>' ||
                                   s.input[pos] == '\r' || s.input[pos] == '\n')) ++pos;
    const auto first = pos;
    while (pos < s.input.size() && s.input[pos] == s.input[start]) ++pos;
    auto rest = pos;
    while (rest < s.input.size() && (s.input[rest] == ' ' || s.input[rest] == '\t' || s.input[rest] == '\r')) ++rest;
    if (pos - first >= s.fenceLength && (rest == s.input.size() || s.input[rest] == '\n'))
        s.blocks.append({RichBlock::Mermaid, start, pos, QString::fromUtf8(s.content), {}});
    return 0;
}

QImage formula(const RichBlock &block, const QFont &font, bool dark, qreal dpr) {
    int depth = 0;
    for (const auto ch : block.expression) {
        if (ch == '{' && ++depth > 64) return {};
        if (ch == '}') depth = qMax(0, depth - 1);
    }
    JKQTMathText math;
    math.useXITS();
    math.setFontColor(dark ? QColor("#ededed") : QColor("#171717"));
    math.setFontSizePixels(qMax(15, font.pixelSize()) + (block.kind == RichBlock::DisplayMath ? 3 : 0));
    if (!math.parse(block.expression, JKQTMathText::LatexParser, JKQTMathText::StartWithMathMode) ||
        !math.getErrorList().isEmpty()) return {};
    QImage measure(1, 1, QImage::Format_ARGB32_Premultiplied);
    QPainter metrics(&measure);
    double width, ascent, descent, strike;
    math.getSizeDetail(metrics, width, ascent, descent, strike);
    // Center an inline image on the surrounding text's math axis.
    const qreal axis = QFontMetricsF(font).xHeight() / 2;
    const qreal half = qMax(ascent - axis, descent + axis);
    const QSizeF size(qCeil(width) + 4, qCeil(2 * half) + 4);
    if (!size.isValid() || size.width() * size.height() * dpr * dpr > 2000000 ||
        size.width() > 4096 || size.height() > 2048) return {};
    QImage image((size * dpr).toSize(), QImage::Format_ARGB32_Premultiplied);
    image.setDevicePixelRatio(dpr);
    image.fill(Qt::transparent);
    QPainter painter(&image);
    painter.setRenderHints(QPainter::Antialiasing | QPainter::TextAntialiasing);
    math.draw(painter, 2, 2 + half + axis);
    return image;
}
}

QList<RichBlock> richBlocks(const QByteArray &source) {
    if (!source.contains('$') && !source.contains("\\[") && !source.contains("mermaid")) return {};
    QByteArray input = source;
    // Hide standalone currency amounts from the math extension, retaining byte offsets.
    for (qsizetype i = 0; i + 1 < input.size(); ++i) {
        if (input[i] != '$' || (i && input[i-1] == '$') || input[i+1] < '0' || input[i+1] > '9') continue;
        const auto next = input.indexOf('$', i + 1);
        if (next < 0 || input[next-1] == ' ' || input[next-1] == '\t' ||
            QByteArrayView(input).sliced(i, next - i).contains('\n'))
            input[i] = ' ';
    }
    Scan scan{source, input};
    MD_PARSER parser{};
    parser.flags = MD_DIALECT_GITHUB | MD_FLAG_NOHTML | MD_FLAG_LATEXMATHSPANS;
    parser.enter_block = enterBlock;
    parser.leave_block = leaveBlock;
    parser.enter_span = enterSpan;
    parser.leave_span = leaveSpan;
    parser.text = text;
    if (md_parse(input.constData(), input.size(), &parser, &scan) != 0) return {};
    return scan.blocks;
}

void drawRichBlocks(QList<RichBlock> &blocks, const QFont &font, bool dark, qreal dpr,
                    const std::function<bool()> &cancelled) {
    // Jobs run on a single rendering thread. Costs are in KiB.
    thread_local QCache<QString, QImage> cache(24 * 1024);
    const qsizetype pixelBudget = (4 * 1024 * 1024) / qMax<qsizetype>(1, blocks.size());
    for (auto &block : blocks) {
        if (cancelled && cancelled()) break;
        const auto key = QString::number(block.kind) + '/' + QString::number(dpr) + '/' +
                         QString::number(pixelBudget) + '/' + QString::number(dark) + '/' + font.toString() + '/' + block.expression;
        if (auto *hit = cache.object(key)) block.image = *hit;
        else {
            if (block.kind == RichBlock::Mermaid) {
                block.image = drawFlowchart(block.expression, font, dark, dpr);
                if (block.image.isNull())
                    block.image = drawMermaidDiagram(block.expression, font, dark, dpr, pixelBudget);
            } else {
                block.image = formula(block, font, dark, dpr);
            }
            const auto pixels = qsizetype(block.image.width()) * block.image.height();
            if (pixels > pixelBudget) {
                const auto scale = qSqrt(qreal(pixelBudget) / pixels);
                block.image = block.image.scaled(qMax(1, qFloor(block.image.width() * scale)),
                                                 qMax(1, qFloor(block.image.height() * scale)),
                                                 Qt::IgnoreAspectRatio, Qt::SmoothTransformation);
                block.image.setDevicePixelRatio(dpr * scale);
            }
            cache.insert(key, new QImage(block.image), 1 + (block.image.sizeInBytes() + key.size() * 2) / 1024);
        }
    }
}

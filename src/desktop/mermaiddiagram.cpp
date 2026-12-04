#include "mermaiddiagram.h"
#include <QCache>
#include <QCoreApplication>
#include <QFontDatabase>
#include <QFontInfo>
#include <QPainter>
#include <QProcess>
#include <QRegularExpression>
#include <QSvgRenderer>
#include <QXmlStreamReader>
#include <QtMath>

namespace {
QString diagramFont(const QString &source, const QFont &font) {
    static const QRegularExpression han(QStringLiteral(R"(\p{Han})"));
    if (source.contains(han)) {
        const auto available = QFontDatabase::families(QFontDatabase::SimplifiedChinese);
        for (const auto &family : {"Microsoft YaHei UI", "PingFang SC", "Noto Sans CJK SC", "Microsoft YaHei"})
            if (available.contains(family)) return family;
        if (!available.isEmpty()) return available.first();
    }
    return QFontInfo(font).family();
}

QByteArray layoutDiagram(const QString &source, const QString &family, bool dark) {
    QProcess renderer;
    auto program = QCoreApplication::applicationDirPath() + "/chatquay-mermaid";
#ifdef Q_OS_WIN
    program += ".exe";
#endif
    renderer.setStandardErrorFile(QProcess::nullDevice());
    renderer.start(program, {dark ? "dark" : "light", family});
    if (!renderer.waitForStarted(3000)) return {};
    renderer.write(source.toUtf8());
    renderer.closeWriteChannel();
    if (!renderer.waitForFinished(5000)) {
        renderer.kill();
        renderer.waitForFinished();
        return {};
    }
    if (renderer.exitStatus() != QProcess::NormalExit || renderer.exitCode() != 0) return {};
    return renderer.readAllStandardOutput();
}

// Qt SVG 6.8 accepts hex paints for the HSL colors emitted by the layout engine.
QString svgPaint(QStringView value) {
    static const QRegularExpression hsl(QStringLiteral(R"(^hsl\(([\d.]+),\s*([\d.]+)%,\s*([\d.]+)%\)$)"));
    const auto color = hsl.matchView(value);
    if (!color.hasMatch()) return value.toString();
    return QColor::fromHslF(color.capturedView(1).toDouble() / 360.,
                            color.capturedView(2).toDouble() / 100.,
                            color.capturedView(3).toDouble() / 100.).name();
}

QByteArray staticSvg(const QByteArray &svg) {
    QXmlStreamReader xml(svg);
    QByteArray result;
    QXmlStreamWriter output(&result);
    QXmlStreamAttributes textAttributes;
    qreal baseline = 0;
    while (!xml.atEnd()) {
        xml.readNext();
        if (xml.isDTD() || xml.isProcessingInstruction() || xml.hasError()) return {};
        if (!xml.isStartElement()) {
            output.writeCurrentToken(xml);
            continue;
        }
        const auto name = xml.name();
        if (name == u"image" || name == u"foreignObject" || name == u"script" || name == u"style") return {};
        auto attributes = xml.attributes();
        if (name == u"text") {
            textAttributes = attributes;
            baseline = attributes.value("y").toDouble();
        }
        // Qt SVG 6.8 lays positioned tspans on one line. Emit each line at
        // the baseline specified by the layout engine, retaining its styling.
        if (name == u"tspan" && attributes.hasAttribute("dy") && attributes.hasAttribute("x")) {
            baseline += attributes.value("dy").toDouble();
            output.writeEndElement();
            output.writeStartElement("text");
            for (const auto &attr : textAttributes)
                if (attr.name() != u"x" && attr.name() != u"y") output.writeAttribute(attr);
            output.writeAttribute("x", attributes.value("x").toString());
            output.writeAttribute("y", QString::number(baseline));
            attributes.removeIf([](const auto &attr) { return attr.name() == u"x" || attr.name() == u"dy"; });
        }
        output.writeStartElement(xml.qualifiedName().toString());
        for (const auto &ns : xml.namespaceDeclarations()) {
            if (ns.prefix().isEmpty()) output.writeDefaultNamespace(ns.namespaceUri().toString());
            else output.writeNamespace(ns.namespaceUri().toString(), ns.prefix().toString());
        }
        for (const auto &attr : attributes) {
            if (attr.name() == u"href" && !attr.value().startsWith('#')) return {};
            const auto value = attr.value();
            const bool paint = attr.name() == u"fill" || attr.name() == u"stroke" || attr.name() == u"stop-color";
            output.writeAttribute(attr.qualifiedName().toString(),
                                  paint && value.startsWith(u"hsl(") ? svgPaint(value) : value.toString());
        }
    }
    return result;
}
}

QImage drawMermaidDiagram(const QString &source, const QFont &font, bool dark, qreal dpr, qsizetype pixelBudget) {
    thread_local QCache<QString, QByteArray> layouts(4 * 1024 * 1024);
    const auto family = diagramFont(source, font);
    const QString key = (dark ? u'D' : u'L') + family + '/' + source;
    auto svg = layouts.object(key);
    if (!svg) {
        auto bytes = staticSvg(layoutDiagram(source, family, dark));
        if (bytes.isEmpty()) return {};
        const auto cost = bytes.size() + 2 * key.size();
        svg = new QByteArray(std::move(bytes));
        if (!layouts.insert(key, svg, cost)) return {};
    }
    QSvgRenderer renderer;
    renderer.setAnimationEnabled(false);
    if (!renderer.load(*svg)) return {};
    const auto size = renderer.viewBoxF().size();
    if (size.isEmpty() || !qIsFinite(size.width()) || !qIsFinite(size.height())) return {};
    const auto scale = std::min({dpr, qSqrt(pixelBudget / (size.width() * size.height())),
                                 8192 / qMax(size.width(), size.height())});
    const QSize pixels(qMax(1, qFloor(size.width() * scale)), qMax(1, qFloor(size.height() * scale)));
    QImage image(pixels, QImage::Format_ARGB32_Premultiplied);
    if (image.isNull()) return {};
    image.fill(Qt::transparent);
    QPainter painter(&image);
    renderer.render(&painter, QRectF(QPointF(), pixels));
    painter.end();
    image.setDevicePixelRatio(scale);
    return image;
}

#include "flowchart.h"
#include <QFile>
#include <QJSEngine>
#include <QPainter>
#include <QPainterPath>
#include <QRegularExpression>
#include <QtMath>

namespace {
enum class Shape { Rectangle, Rounded, Decision, Stadium };

struct Node {
    QString id, label;
    Shape shape;
    QSizeF size;
    QPointF center;
};
struct Edge {
    int from, to;
    QString label;
};
struct Graph {
    QString direction;
    QList<Node> nodes;
    QList<Edge> edges;

    int node(const QRegularExpressionMatch &match) {
        const auto id = match.captured(1);
        auto label = match.captured(3).trimmed();
        if (label.startsWith('"') && label.endsWith('"')) label = label.mid(1, label.size() - 2);
        if (label.size() > 160) return -1;
        const auto open = match.capturedView(2);
        const auto close = match.capturedView(4);
        Shape shape = Shape::Rectangle;
        if (!open.isEmpty()) {
            if (label.isEmpty()) return -1;
            if (open == u"([" && close == u"])") shape = Shape::Stadium;
            else if (open == u"(" && close == u")") shape = Shape::Rounded;
            else if (open == u"{" && close == u"}") shape = Shape::Decision;
            else if (open != u"[" || close != u"]") return -1;
        }
        for (int i = 0; i < nodes.size(); ++i) {
            if (nodes[i].id != id) continue;
            if (!open.isEmpty()) {
                nodes[i].shape = shape;
                nodes[i].label = label;
            }
            return i;
        }
        if (nodes.size() >= 64) return -1;
        nodes.append({id, open.isEmpty() ? id : label, shape});
        return nodes.size() - 1;
    }

    bool parse(const QString &source) {
        static const QRegularExpression header(R"(^\s*(?:flowchart|graph)[ \t]+(TD|TB|LR|RL|BT)[ \t]*(?:;|\r?\n|$))");
        static const QRegularExpression nodePattern(QStringLiteral(
            R"rx(\s*([\p{L}\p{N}_]+(?:-(?!-)[\p{L}\p{N}_]+)*)(?:[ \t]*(\(\[|[\[({])("[^"\n]*"|[^\]\n})"]*)(\]\)|[\]})]))?)rx"));
        static const QRegularExpression arrow(R"([ \t]*(?:-->(?:[ \t]*\|([^|\n]+)\|)?|--[ \t]+([^;\n]+?)[ \t]+-->)[ \t]*)");
        const auto title = header.match(source);
        if (!title.hasMatch()) return false;
        direction = title.captured(1);
        if (direction == "TD") direction = "TB";
        qsizetype pos = title.capturedEnd();
        while (pos < source.size()) {
            if (source[pos].isSpace() || source[pos] == ';') { ++pos; continue; }
            if (QStringView(source).sliced(pos).startsWith(u"%%")) {
                if (QStringView(source).sliced(pos).startsWith(u"%%{")) return false;
                const auto next = source.indexOf('\n', pos);
                pos = next < 0 ? source.size() : next + 1;
                continue;
            }
            auto match = nodePattern.match(source, pos, QRegularExpression::NormalMatch,
                                           QRegularExpression::AnchorAtOffsetMatchOption);
            if (!match.hasMatch()) return false;
            int from = node(match);
            if (from < 0) return false;
            pos = match.capturedEnd();
            while (true) {
                const auto link = arrow.match(source, pos, QRegularExpression::NormalMatch,
                                              QRegularExpression::AnchorAtOffsetMatchOption);
                if (!link.hasMatch()) break;
                match = nodePattern.match(source, link.capturedEnd(), QRegularExpression::NormalMatch,
                                          QRegularExpression::AnchorAtOffsetMatchOption);
                if (!match.hasMatch() || edges.size() >= 96) return false;
                const int to = node(match);
                const auto label = link.captured(1).isEmpty() ? link.captured(2).trimmed() : link.captured(1).trimmed();
                if (to < 0 || label.size() > 120) return false;
                edges.append({from, to, label});
                from = to;
                pos = match.capturedEnd();
            }
            while (pos < source.size() && (source[pos] == ' ' || source[pos] == '\t' || source[pos] == '\r')) ++pos;
            if (pos < source.size() && source[pos] != ';' && source[pos] != '\n' &&
                !QStringView(source).sliced(pos).startsWith(u"%%")) return false;
        }
        return !nodes.isEmpty();
    }
};

class Layout {
public:
    Layout() {
        QFile library(":/layout/dagre.min.js");
        if (!library.open(QIODevice::ReadOnly)) return;
        const auto imported = engine.evaluate(QString::fromUtf8(library.readAll()), "dagre.min.js");
        if (imported.isError()) return;
        layout = engine.evaluate(QStringLiteral(R"js((function(direction, nodes, edges) {
            const g = new dagre.graphlib.Graph({multigraph:true});
            g.setGraph({rankdir:direction, nodesep:22, ranksep:36, marginx:10, marginy:10});
            nodes = Array.from(nodes, n => ({width:n.width, height:n.height}));
            edges = Array.from(edges, e => ({from:e.from, to:e.to, labelpos:e.labelpos, width:e.width, height:e.height}));
            nodes.forEach((n,i) => g.setNode(String(i), n));
            edges.forEach((e,i) => g.setEdge(String(e.from), String(e.to), e, String(i)));
            dagre.layout(g);
            return { width:g.graph().width, height:g.graph().height,
                     nodes:nodes, edges:edges };
        }))js"));
    }
    QJSEngine engine;
    QJSValue layout;
};

QPointF point(const QJSValue &p) { return {p.property("x").toNumber(), p.property("y").toNumber()}; }

QPointF boundary(const Node &node, QPointF outer) {
    const auto delta = outer - node.center;
    const auto dx = qAbs(delta.x()) / (node.size.width() / 2);
    const auto dy = qAbs(delta.y()) / (node.size.height() / 2);
    const auto factor = node.shape == Shape::Decision ? dx + dy : qMax(dx, dy);
    return factor > 0 ? node.center + delta / factor : node.center;
}
}

QImage drawFlowchart(const QString &source, const QFont &font, bool dark, qreal dpr) {
    Graph graph;
    if (!graph.parse(source)) return {};
    thread_local Layout js;
    if (!js.layout.isCallable()) return {};
    QFont labelFont(font);
    labelFont.setPixelSize(14);
    QFontMetricsF metrics(labelFont);
    QVariantList nodes, edges;
    for (auto &n : graph.nodes) {
        const auto diamond = n.shape == Shape::Decision;
        n.size = {qMax(54., metrics.horizontalAdvance(n.label) + 22) * (diamond ? 1.6 : 1.),
                  (metrics.height() + 16) * (diamond ? 1.55 : 1.)};
        nodes.append(QVariantMap{{"width", n.size.width()}, {"height", n.size.height()}});
    }
    for (const auto &e : graph.edges)
        edges.append(QVariantMap{{"from", e.from}, {"to", e.to}, {"labelpos", "c"},
                                 {"width", e.label.isEmpty() ? 0. : metrics.horizontalAdvance(e.label) + 10},
                                 {"height", e.label.isEmpty() ? 0. : metrics.height() + 4}});
    const auto layout = js.layout.call({graph.direction, js.engine.toScriptValue(nodes), js.engine.toScriptValue(edges)});
    if (layout.isError()) return {};
    const QSizeF size(layout.property("width").toNumber(), layout.property("height").toNumber());
    if (!size.isValid() || size.isEmpty() || size.width() > 6400 || size.height() > 6400 ||
        size.width() * size.height() * dpr * dpr > 4000000) return {};
    QImage image((size * dpr).toSize(), QImage::Format_ARGB32_Premultiplied);
    image.setDevicePixelRatio(dpr);
    image.fill(Qt::transparent);
    QPainter p(&image);
    p.setRenderHints(QPainter::Antialiasing | QPainter::TextAntialiasing);
    p.setFont(labelFont);
    const QColor ink(dark ? "#ededed" : "#171717"), line(dark ? "#737373" : "#737373");
    const QColor stroke(dark ? "#383838" : "#d9d9d9");
    const QColor fill(dark ? "#111111" : "#fafafa");
    const auto positions = layout.property("nodes"), routes = layout.property("edges");
    for (int i = 0; i < graph.nodes.size(); ++i) graph.nodes[i].center = point(positions.property(i));
    for (int i = 0; i < graph.edges.size(); ++i) {
        const auto &edge = graph.edges[i];
        const auto points = routes.property(i).property("points");
        QPolygonF path;
        for (int j = 0, count = points.property("length").toInt(); j < count; ++j)
            path.append(point(points.property(j)));
        if (path.size() < 2) return {};
        path.first() = boundary(graph.nodes[edge.from], path[1]);
        path.last() = boundary(graph.nodes[edge.to], path[path.size() - 2]);
        p.setPen(QPen(line, 1.5));
        p.drawPolyline(path);
        QLineF shaft(path[path.size()-2], path.last());
        if (shaft.length() > 0) {
            const auto back = shaft.unitVector().p1() - shaft.unitVector().p2();
            const QPointF normal(-back.y(), back.x());
            p.setBrush(line);
            p.drawPolygon(QPolygonF{path.last(), path.last() + 8 * back + 3 * normal, path.last() + 8 * back - 3 * normal});
        }
    }
    for (int i = 0; i < graph.edges.size(); ++i) {
        const auto &e = graph.edges[i];
        if (e.label.isEmpty()) continue;
        QRectF box(0, 0, metrics.horizontalAdvance(e.label) + 8, metrics.height() + 2);
        box.moveCenter(point(routes.property(i)));
        p.fillRect(box, dark ? QColor("#000000") : QColor("#ffffff"));
        p.setPen(ink);
        p.drawText(box, Qt::AlignCenter, e.label);
    }
    for (const auto &n : graph.nodes) {
        QRectF box(QPointF(), n.size);
        box.moveCenter(n.center);
        p.setPen(QPen(stroke, 1.25));
        p.setBrush(fill);
        if (n.shape == Shape::Decision) {
            p.drawPolygon(QPolygonF{{n.center.x(), box.top()}, {box.right(), n.center.y()},
                                    {n.center.x(), box.bottom()}, {box.left(), n.center.y()}});
        } else {
            const qreal radius = n.shape == Shape::Stadium ? box.height() / 2 : n.shape == Shape::Rounded ? 12 : 6;
            p.drawRoundedRect(box, radius, radius);
        }
        p.setPen(ink);
        p.drawText(box, Qt::AlignCenter, n.label);
    }
    return image;
}

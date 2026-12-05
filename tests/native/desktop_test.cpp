#include "controller.h"
#include "desktopstyle.h"
#include "markdown.h"
#include "richblocks.h"
#include <QAccessible>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQmlExtensionPlugin>
#include <QQuickItem>
#include <QQuickTextDocument>
#include <QQuickWindow>
#include <QTcpServer>
#include <QTcpSocket>
#include <QTemporaryDir>
#include <QTextDocument>
#include <QTextBlock>
#include <QJsonDocument>
#include <QTimer>
#include <QTranslator>
#include <QClipboard>
#include <QFontDatabase>
#include <QDropEvent>
#include <QMimeData>
#include <QPropertyAnimation>
#include <QtTest>
Q_IMPORT_QML_PLUGIN(ChatQuayPlugin)
using namespace cq;

static QList<QQuickItem *> items(QQuickItem *root, const QString &name) {
    QList<QQuickItem *> result;
    for (auto *child : root->childItems()) {
        if (child->objectName() == name)
            result.append(child);
        result.append(items(child, name));
    }
    return result;
}
class DesktopTest : public QObject {
    Q_OBJECT
private slots:
#if defined(Q_OS_WIN) || defined(Q_OS_MACOS)
    void chineseFontFallback() {
#if defined(Q_OS_WIN)
        const QString expected = QStringLiteral("Microsoft YaHei UI");
#else
        const QString expected = QStringLiteral("PingFang SC");
#endif
        if (!QFontDatabase::hasFamily(expected))
            QSKIP("Platform Chinese UI font unavailable");
        for (const auto &family : {QStringLiteral("Geist"), QStringLiteral("Geist Mono")}) {
            QFont font(family);
            font.setPixelSize(16);
            QTextLayout layout(QStringLiteral("Qt你好"), font);
            layout.beginLayout();
            layout.createLine().setLineWidth(160);
            layout.endLayout();
            const auto latin = layout.glyphRuns(0, 2);
            const auto chinese = layout.glyphRuns(2, 2);
            QVERIFY(!latin.isEmpty() && !chinese.isEmpty());
            QCOMPARE(latin.first().rawFont().familyName(), family);
            QCOMPARE(chinese.first().rawFont().familyName(), expected);
        }
    }
#endif
    void streamedFormulaLayout() {
        QTemporaryDir directory;
        Controller controller(directory.filePath("chatquay.db"));
        QQmlEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        QQmlComponent component(&engine);
        component.setData(R"(
            import QtQuick
            import ChatQuay
            Window {
                id: scene
                width: 440; height: 480; visible: true; color: "white"
                property string replyBody
                property bool receiving: true
                property bool following: true
                Flickable {
                    anchors.fill: parent; clip: true; contentHeight: loader.height
                    objectName: "viewport"
                    Loader {
                        id: loader; objectName: "loader"; width: parent.width
                        sourceComponent: MessageView {
                            author: 2; body: scene.replyBody; following: scene.following
                            streaming: scene.receiving; replyModel: "Model"; sequence: 1
                            thought: ""; toolDetails: ""; documents: []; attachmentRefs: []; images: []; tokens: 10
                        }
                    }
                }
            })", {});
        std::unique_ptr<QObject> scene(component.create());
        auto *window = qobject_cast<QQuickWindow *>(scene.get());
        QVERIFY2(window, qPrintable(component.errorString()));
        QVERIFY(QTest::qWaitForWindowExposed(window));
        auto *viewport = window->findChild<QQuickItem *>("viewport");
        const QString source = QStringLiteral("下面是一些常见公式。\n\n## 数学公式\n\n"
            "1. **加法交换律**\n\\[\na + b = b + a\n\\]\n\n"
            "2. **乘法交换律**\n\\[\nab = ba\n\\]\n\n"
            "## 物理公式\n\n1. **速度公式**\n\\[\nv = s/t\n\\]\n\n").repeated(3);
        for (int end = 48; end < source.size(); end += 48) {
            window->setProperty("replyBody", source.left(end));
            if (end > source.size() / 2) {
                window->setProperty("following", false);
                viewport->setProperty("contentY", 120);
            }
            window->grabWindow();
        }
        window->setProperty("replyBody", source);
        window->grabWindow();
        window->setProperty("receiving", false);
        auto *loader = window->findChild<QQuickItem *>("loader");
        const auto equationCount = [&] {
            auto *row = loader->property("item").value<QQuickItem *>();
            auto *reply = row->findChild<QQuickItem *>("formattedMessage");
            auto *doc = reply->property("textDocument").value<QQuickTextDocument *>()->textDocument();
            return doc->toPlainText().count(QChar::ObjectReplacementCharacter);
        };
        QTRY_COMPARE(equationCount(), 9);
        const auto finished = window->grabWindow();
        loader->setProperty("active", false);
        loader->setProperty("active", true);
        QTRY_COMPARE(equationCount(), 9);
        const auto expected = window->grabWindow();
        if (const auto prefix = qEnvironmentVariable("CHATQUAY_TEST_LAYOUT_CAPTURE"); !prefix.isEmpty()) {
            QVERIFY(finished.save(prefix + "-stream.png"));
            QVERIFY(expected.save(prefix + "-fresh.png"));
        }
        QVERIFY(!finished.isNull() && !expected.isNull());
        QCOMPARE(finished.size(), expected.size());
        // The editor reserves the right padding for the copy button shown on hover.
        auto *editor = loader->property("item").value<QQuickItem *>()->findChild<QQuickItem *>("formattedMessage");
        const auto textArea = finished.rect().adjusted(0, 0, -qCeil(editor->property("rightPadding").toReal()
                                                                    * finished.devicePixelRatio()), 0);
        QVERIFY2(finished.copy(textArea) == expected.copy(textArea), "The streamed and reopened text must paint identically");
    }
    void renderEquations() {
        const auto brackets = richBlocks(R"(代码 `\[x\]` 和 \\[literal\\] 以及 \[a^2 + b^2\])");
        QCOMPARE(brackets.size(), 1);
        QCOMPARE(brackets.first().kind, RichBlock::DisplayMath);
        QCOMPARE(brackets.first().expression, "a^2 + b^2");
        QVERIFY(richBlocks("\\[ unfinished\n\nnext paragraph \\]").isEmpty());
        const auto prices = richBlocks(QStringLiteral("费用 $100 和 $200，结果 $2 x$").toUtf8());
        QCOMPARE(prices.size(), 1);
        QCOMPARE(prices.first().expression, "2 x");
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit { width: 480; font.pixelSize: 16 }", {});
        std::unique_ptr<QObject> edit(component.create());
        QVERIFY(edit);
        auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
        Markdown renderer;
        const QString matrix = R"($$\begin{pmatrix}a & b \\ c & d\end{pmatrix}$$)";
        const QString source = R"(中文 $x^2$ and $\frac{1}{\sqrt{2}}$. Price $100 and $200. )"
                               R"(\$5 and `$code$`.)" "\n\n" + matrix +
                               "\n\n" + R"($$\sum_{i=1}^{n} i$$)" "\n\n" "```cpp\n\"$literal$\"\n```";
        auto parsed = richBlocks(source.toUtf8());
        QCOMPARE(parsed.size(), 4);
        drawRichBlocks(parsed, view->textDocument()->defaultFont(), false, 2);
        for (const auto &part : parsed)
            QVERIFY2(!part.image.isNull(), qPrintable(part.expression));
        renderer.render(view, source, false, 480, 2);
        auto *doc = view->textDocument();
        QTRY_VERIFY2_WITH_TIMEOUT(doc->toPlainText().count(QChar::ObjectReplacementCharacter) == 4,
                                  qPrintable(doc->toPlainText()), 4000);
        QVERIFY(doc->toPlainText().contains("Price $100 and $200."));
        QVERIFY(doc->toPlainText().contains("$code$"));
        QVERIFY(doc->toPlainText().contains("$literal$"));
        QStringList originals;
        for (auto b = doc->begin(); b.isValid(); b = b.next()) {
            for (auto it = b.begin(); !it.atEnd(); ++it) {
                const auto f = it.fragment();
                if (!f.charFormat().isImageFormat()) continue;
                const auto format = f.charFormat().toImageFormat();
                originals.append(renderer.renderedSourceAt(view, f.position()));
                const auto image = doc->resource(QTextDocument::ImageResource, QUrl(format.name())).value<QImage>();
                QCOMPARE(image.devicePixelRatio(), 2.);
                QVERIFY(format.width() > 5 && format.height() > 8);
                QVERIFY(!image.isNull());
            }
        }
        QVERIFY(originals.contains(matrix));
        QVERIFY(originals.contains("$x^2$"));
    }
    void renderFlowcharts() {
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit { width: 500; font.pixelSize: 15 }", {});
        std::unique_ptr<QObject> edit(component.create());
        QVERIFY(edit);
        auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
        Markdown renderer;
        for (const auto &declaration : {"flowchart TD", "graph LR"}) {
            const auto code = QString("%1\n A[输入] --> B{通过?}\n B -->|是| C(完成)\n B -- 否 --> A").arg(declaration);
            const auto fence = "```mermaid\n" + code + "\n```";
            renderer.render(view, fence, true, 500, 1.5);
            auto *doc = view->textDocument();
            QTRY_VERIFY2_WITH_TIMEOUT(doc->toPlainText().contains(QChar::ObjectReplacementCharacter),
                                      qPrintable(doc->toPlainText()), 4000);
            QCOMPARE(renderer.renderedSourceAt(view, doc->toPlainText().indexOf(QChar::ObjectReplacementCharacter)), fence);
        }
        const auto login = QStringLiteral(
            "```mermaid\nflowchart TD\n"
            "    A[开始] --> B{是否已登录?}\n"
            "    B -- 否 --> C[跳转登录页]\n"
            "    C --> D[输入账号密码]\n"
            "    D --> E{校验通过?}\n"
            "    E -- 否 --> D\n"
            "    E -- 是 --> F[写入 Token]\n"
            "    F --> B\n"
            "    B -- 是 --> G[加载用户数据]\n"
            "    G --> H[渲染首页]\n"
            "    H --> I([结束])\n```");
        renderer.render(view, login, false, 500, 1.5);
        QTRY_COMPARE(renderer.renderedSourceAt(view, 0), login);
        const auto incomplete = QStringLiteral("```mermaid\nflowchart TD\nA --> B\n");
        QVERIFY(richBlocks(incomplete.toUtf8()).isEmpty());
    }
    void renderMermaidGallery() {
        QFile fixture(QFINDTESTDATA("mermaid-gallery.md"));
        QVERIFY(fixture.open(QIODevice::ReadOnly | QIODevice::Text));
        const auto source = fixture.readAll();
        const auto blocks = richBlocks(source);
        QCOMPARE(blocks.size(), 12);
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit { width: 760; font.pixelSize: 16 }", {});
        std::unique_ptr<QObject> edit(component.create());
        QVERIFY(edit);
        auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
        Markdown renderer;
        renderer.render(view, QString::fromUtf8(source) + "\n\n```mermaid\nunknownDiagram\n```", false, 760, 2);
        const auto *doc = view->textDocument();
        QTRY_COMPARE_WITH_TIMEOUT(doc->toPlainText().count(QChar::ObjectReplacementCharacter), 12, 30000);
        QVERIFY(doc->toPlainText().contains("unknownDiagram"));
        int pos = -1;
        for (const auto &block : blocks) {
            pos = doc->toPlainText().indexOf(QChar::ObjectReplacementCharacter, pos + 1);
            QCOMPARE(renderer.renderedSourceAt(view, pos), QString::fromUtf8(source.sliced(block.start, block.end - block.start)));
            QTextCursor cursor(view->textDocument());
            cursor.setPosition(pos + 1);
            const auto format = cursor.charFormat().toImageFormat();
            const auto image = doc->resource(QTextDocument::ImageResource, QUrl(format.name())).value<QImage>();
            QVERIFY(!image.isNull());
            const auto directory = qEnvironmentVariable("CHATQUAY_TEST_DIAGRAM_DIR");
            if (!directory.isEmpty())
                QVERIFY(image.save(QDir(directory).filePath(QString::number(block.start) + ".png")));
        }
    }
    void streamRichReply() {
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit { width: 480 }", {});
        std::unique_ptr<QObject> edit(component.create());
        QVERIFY(edit);
        auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
        Markdown renderer;
        const QString partial = "结果 $x^";
        renderer.appendLive(view, partial);
        renderer.render(view, partial, false, 480, 1, true);
        QCOMPARE(view->textDocument()->toPlainText(), partial);
        const auto closed = partial + "2$";
        renderer.appendLive(view, closed);
        renderer.render(view, closed, false, 480, 1, true);
        renderer.appendLive(view, closed + " 后续文字");
        QTRY_COMPARE(view->textDocument()->toPlainText(), QStringLiteral("结果 \ufffc 后续文字"));
        QCOMPARE(renderer.renderedSourceAt(view, 3), "$x^2$");
        renderer.render(view, "old reply", false);
        renderer.appendLive(view, "new reply");
        QCOMPARE(view->textDocument()->toPlainText(), "new reply");
    }
    void accessibleReplyUsesCurrentDocument() {
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData(R"(
            import QtQuick
            TextEdit { readOnly: true; Accessible.role: Accessible.EditableText }
        )", {});
        std::unique_ptr<QObject> edit(component.create());
        QVERIFY2(edit, qPrintable(component.errorString()));
        auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
        QVERIFY(view);
        auto *before = QAccessible::queryAccessibleInterface(edit.get());
        QVERIFY(before && before->textInterface());
        QCOMPARE(before->textInterface()->characterCount(), 0);

        Markdown renderer;
        renderer.appendLive(view, QStringLiteral("Streaming reply"));
        renderer.render(view, QStringLiteral("Finished reply"), false);
        auto *after = QAccessible::queryAccessibleInterface(edit.get());
        QVERIFY(after && after->textInterface());
        auto *text = after->textInterface();
        QCOMPARE(text->text(0, text->characterCount()), QStringLiteral("Finished reply"));
    }
    void scrollDiagramHistory() {
        QFile fixture(QFINDTESTDATA("mermaid-gallery.md"));
        QVERIFY(fixture.open(QIODevice::ReadOnly | QIODevice::Text));
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        {
            Workspace w(path);
            const auto id = w.db.createChat();
            w.db.append(id, 1, compose("Show equations", {}));
            w.db.append(id, 2, compose(QStringLiteral("### Equation\n\nA formula $x^2 + y^2$.\n\n").repeated(32), {}));
            w.db.append(id, 1, compose("Show diagrams", {}));
            w.db.append(id, 2, compose(QString::fromUtf8(fixture.readAll()), {}));
        }
        Controller c(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        c.open();
        auto *list = win->findChild<QQuickItem *>("messageList");
        auto *bar = win->findChild<QQuickItem *>("messageScrollBar");
        QVERIFY(list && bar);
        const auto galleryReady = [&] {
            for (auto *item : items(list, "formattedMessage")) {
                auto *doc = item->property("textDocument").value<QQuickTextDocument *>()->textDocument();
                if (doc->toPlainText().count(QChar::ObjectReplacementCharacter) == 12
                    && item->height() > 3 * list->height() && item->mapToItem(list, QPointF{}).y() < -list->height())
                    return true;
            }
            return false;
        };
        QTRY_VERIFY_WITH_TIMEOUT(galleryReady(), 15000);
        QPointer<QQuickItem> gallery;
        for (auto *item : items(list, "formattedMessage")) {
            auto *doc = item->property("textDocument").value<QQuickTextDocument *>()->textDocument();
            if (doc->toPlainText().count(QChar::ObjectReplacementCharacter) == 12) gallery = item;
        }
        QVERIFY(gallery);
        QTRY_COMPARE(list->property("measureIndex").toInt(), 4);
        QTRY_VERIFY(list->property("atYEnd").toBool());
        const auto extent = list->property("contentHeight").toReal();
        const auto thumbSize = bar->property("visualSize").toReal();
        const auto bottom = list->property("contentY").toReal();
        const auto center = list->mapToScene(list->boundingRect().center());
        for (int i = 0; i < 6; ++i) {
            QTest::wheelEvent(win, center, QPoint(0, 120));
            QTest::qWait(40);
            const auto current = list->property("contentHeight").toReal();
            QVERIFY2(qAbs(current - extent) < 2, qPrintable(QString("Wheel changed extent from %1 to %2").arg(extent).arg(current)));
        }
        QTRY_VERIFY(list->property("contentY").toReal() < bottom - 50);
        const auto thumbCenter = [&] {
            return bar->mapToScene({bar->width() / 2, bar->height() *
                (bar->property("visualPosition").toReal() + bar->property("visualSize").toReal() / 2)}).toPoint();
        };
        const auto start = thumbCenter();
        QTest::mouseMove(win, start);
        QTest::mousePress(win, Qt::LeftButton, Qt::NoModifier, start);
        QVERIFY2(bar->property("pressed").toBool(), qPrintable(QString("thumb %1,%2 height %3 position %4 size %5")
            .arg(start.x()).arg(start.y()).arg(bar->height()).arg(bar->property("visualPosition").toReal()).arg(bar->property("visualSize").toReal())));
        for (const qreal fraction : {0.70, 0.40, 0.03, 0.30, 0.65, 0.97}) {
            const auto p = bar->mapToScene({bar->width() / 2, bar->height() * fraction}).toPoint();
            QTest::mouseMove(win, p);
            QTest::qWait(120);
            const auto actual = list->property("contentHeight").toReal();
            QVERIFY(qAbs(bar->property("visualSize").toReal() - thumbSize) < 0.001);
            QVERIFY2(qAbs(actual - extent) < 2, qPrintable(QString("At %1, extent changed from %2 to %3")
                .arg(fraction).arg(extent).arg(actual)));
            const auto position = list->property("contentY").toReal() / (actual - list->height());
            QVERIFY2(qAbs(position - fraction) < 0.1, qPrintable(QString("Dragged to %1, reached %2").arg(fraction).arg(position)));
            const auto screen = win->grabWindow().convertToFormat(QImage::Format_RGB32);
            const QRect area = list->mapRectToScene(list->boundingRect()).adjusted(4, 4, -20, -48).toRect();
            const qreal scale = screen.devicePixelRatio();
            int ink = 0;
            for (int y = area.top() * scale; y < area.bottom() * scale; y += 2)
                for (int x = area.left() * scale; x < area.right() * scale; x += 2)
                    if (qGray(screen.pixel(x, y)) < 160) ++ink;
            QVERIFY2(ink > 20, qPrintable(QString("Blank viewport at %1").arg(position)));
        }
        QTest::mouseRelease(win, Qt::LeftButton, Qt::NoModifier, thumbCenter());
        QVERIFY2(gallery, "Scrolling back across the preceding reply rebuilt the diagram gallery");
        if (qEnvironmentVariableIsSet("CHATQUAY_TEST_FRAME_TIMING")) {
            win->setProperty("following", false);
            QElapsedTimer clock;
            clock.start();
            QList<qint64> intervals;
            qint64 previous = 0;
            const auto connection = connect(win, &QQuickWindow::frameSwapped, win, [&] {
                const auto now = clock.nsecsElapsed();
                if (previous) intervals.append(now - previous);
                previous = now;
            }, Qt::QueuedConnection);
            QPropertyAnimation scroll(list, "contentY");
            scroll.setStartValue(bottom);
            scroll.setKeyValueAt(0.5, 0.);
            scroll.setEndValue(bottom);
            scroll.setDuration(2000);
            QEventLoop loop;
            connect(&scroll, &QPropertyAnimation::finished, &loop, &QEventLoop::quit);
            scroll.start();
            loop.exec();
            disconnect(connection);
            QVERIFY(intervals.size() >= 2);
            std::sort(intervals.begin(), intervals.end());
            qInfo() << "scroll frames" << intervals.size() << "p50/p95/max ms"
                    << intervals[intervals.size()/2] / 1e6 << intervals[intervals.size()*95/100] / 1e6
                    << intervals.last() / 1e6;
        }
    }
    void richReplyScene() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        {
            Workspace w(path);
            const auto id = w.db.createChat();
            w.db.append(id, 1, compose("写出平方和公式，并画出校验流程。", {}));
            w.db.append(id, 2, compose(QStringLiteral(
                "对正整数 $n$，前 $n$ 项平方和为\n\n"
                R"($$\sum_{i=1}^{n} i^2 = \frac{n(n+1)(2n+1)}{6}$$)"
                "\n\n```mermaid\nflowchart LR\nA[输入] --> B{有效?}\nB -->|是| C([完成])\nB -->|否| A\n```"), {}));
        }
        Controller c(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        c.open();
        QTRY_VERIFY(!c.busy());
        QTRY_VERIFY(!items(win->contentItem(), "formattedMessage").isEmpty());
        auto *reply = items(win->contentItem(), "formattedMessage").first();
        auto *doc = reply->property("textDocument").value<QQuickTextDocument *>()->textDocument();
        QTRY_COMPARE(doc->toPlainText().count(QChar::ObjectReplacementCharacter), 4);
        auto *list = win->findChild<QQuickItem *>("messageList");
        QVERIFY(list);
        QTRY_VERIFY(reply->mapToItem(list, QPointF()).y() >= 0);
        const auto output = qEnvironmentVariable("CHATQUAY_TEST_RICH_SCREENSHOT");
        if (!output.isEmpty()) {
            QTest::qWait(200);
            const auto screen = win->grabWindow();
            QVERIFY(screen.save(output));
        }
        reply->forceActiveFocus(Qt::TabFocusReason);
        reply->setProperty("cursorPosition", doc->toPlainText().lastIndexOf(QChar::ObjectReplacementCharacter));
        auto *copy = reply->findChild<QQuickItem *>("copyCodeButton");
        QVERIFY(copy);
        QTRY_VERIFY(copy->isVisible());
        copy->forceActiveFocus(Qt::TabFocusReason);
        QTest::keyClick(win, Qt::Key_Space);
        QVERIFY(QGuiApplication::clipboard()->text().contains("flowchart LR\nA[输入] --> B{有效?}"));
    }
    void copyCodeBlocks() {
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit {}", {});
        std::unique_ptr<QObject> editor(component.create());
        QVERIFY(editor);
        const auto view = editor->property("textDocument").value<QQuickTextDocument *>();
        Markdown renderer;
        renderer.render(
            view,
            "Intro\n\n```cpp\nint a;\n\nint b;\n```\n```cpp\nint c;\n```\n\n~~~\nplain();\nmore();\n~~~",
            false);
        auto *doc = view->textDocument();
        for (const auto &entry : QList<QPair<QString, QString>>{{"Intro", ""},
                                                                {"int b;", "int a;\n\nint b;"},
                                                                {"int c;", "int c;"},
                                                                {"more();", "plain();\nmore();"}}) {
            auto cursor = doc->find(entry.first);
            QVERIFY(!cursor.isNull());
            QCOMPARE(renderer.codeAt(view, cursor.selectionStart()), entry.second);
        }
    }
    void renameConversation() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        Workspace w(path);
        const auto id = w.db.createChat();
        w.renameChat(id, "Original");
        Controller c(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        c.open();
        QTRY_COMPARE(c.current().value("id").toString(), id);
        QVERIFY(QMetaObject::invokeMethod(win, "renameConversation", Q_ARG(QVariant, id),
                                          Q_ARG(QVariant, QStringLiteral("Original"))));
        auto *dialog = win->findChild<QObject *>("renameDialog");
        auto *field = win->findChild<QQuickItem *>("renameInput");
        QVERIFY(dialog && field);
        QTRY_VERIFY(dialog->property("opened").toBool());
        QTRY_VERIFY(field->hasActiveFocus());
        QCOMPARE(field->property("selectedText").toString(), "Original");
        QCOMPARE(field->width(), dialog->property("availableWidth").toReal());
        const auto screenshot = qEnvironmentVariable("CHATQUAY_TEST_RENAME_SCREENSHOT");
        if (!screenshot.isEmpty()) QVERIFY(win->grabWindow().save(screenshot));
        field->setProperty("text", "  ");
        QTest::keyClick(win, Qt::Key_Return);
        QVERIFY(dialog->property("opened").toBool());
        field->setProperty("text", "  会议纪要  ");
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_COMPARE(c.current().value("title").toString(), QStringLiteral("会议纪要"));
    }
    void confirmConversationDeletion() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        Workspace workspace(path);
        const auto id = workspace.db.createChat();
        workspace.renameChat(id, "Draft notes");
        Controller controller(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        controller.open();
        QTRY_COMPARE(controller.current().value("id").toString(), id);
        auto *dialog = win->findChild<QObject *>("confirmDialog");
        QVERIFY(dialog);
        for (bool remove : {false, true}) {
            QVERIFY(QMetaObject::invokeMethod(win, "confirmDeleteConversation", Q_ARG(QVariant, id),
                                              Q_ARG(QVariant, QStringLiteral("Draft notes"))));
            QTRY_VERIFY(dialog->property("opened").toBool());
            auto *buttons = dialog->property("actions").value<QObject *>();
            QVERIFY(buttons);
            QVERIFY(buttons->property("cancelButton").value<QQuickItem *>()->hasActiveFocus());
            QVERIFY(dialog->property("detail").toString().contains("Draft notes"));
            if (auto output = qEnvironmentVariable("CHATQUAY_TEST_DELETE_SCREENSHOT"); !output.isEmpty())
                QVERIFY(win->grabWindow().save(output));
            if (remove) {
                auto *button = buttons->property("acceptButton").value<QQuickItem *>();
                QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, button->mapToScene(button->boundingRect().center()).toPoint());
                QTRY_VERIFY(controller.current().value("id").toString() != id);
            } else {
                QTest::keyClick(win, Qt::Key_Space);
                QTRY_VERIFY(!dialog->property("visible").toBool());
                QCOMPARE(controller.current().value("id").toString(), id);
            }
        }
    }
    void onboardingAndConversationDrafts() {
        QTemporaryDir dir;
        Controller controller(dir.filePath("chatquay.db"));
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        QVERIFY(!engine.rootObjects().isEmpty());
        auto *root = engine.rootObjects().first();
        auto *composer = root->findChild<QObject *>("composer");
        QVERIFY(composer);
        controller.open();
        QTRY_VERIFY(!controller.busy());
        const auto first = controller.current().value("id").toString();
        QVERIFY(!first.isEmpty());
        QVERIFY(QMetaObject::invokeMethod(root, "createConversation"));
        QCOMPARE(controller.chats().size(), 1);
        auto *connectButton = root->findChild<QObject *>("firstProviderButton");
        QVERIFY(connectButton);
        QVERIFY(connectButton->property("visible").toBool());
        QVERIFY(connectButton->property("highlighted").toBool());
        QVERIFY(connectButton->property("enabled").toBool());
        auto *window = qobject_cast<QQuickWindow *>(root);
        QVERIFY(window);
        if (auto output = qEnvironmentVariable("CHATQUAY_TEST_ONBOARDING_SCREENSHOT"); !output.isEmpty())
            QVERIFY(window->grabWindow().save(output));
        QVERIFY(composer->setProperty("text", "An unfinished thought"));
        QVERIFY(QMetaObject::invokeMethod(connectButton, "click"));
        QTRY_VERIFY(!qobject_cast<QQuickItem *>(composer)->hasActiveFocus());
        QTest::keyClick(window, Qt::Key_Escape);
        QTRY_VERIFY(qobject_cast<QQuickItem *>(composer)->hasActiveFocus());
        QCOMPARE(composer->property("text").toString(), "An unfinished thought");
        QVERIFY(QMetaObject::invokeMethod(root, "createConversation"));
        QTRY_VERIFY(!controller.busy());
        QVERIFY(controller.current().value("id") != first);
        QCOMPARE(composer->property("text").toString(), QString{});
        controller.selectChat(first);
        QTRY_VERIFY(!controller.busy());
        QCOMPARE(composer->property("text").toString(), "An unfinished thought");
    }
    void commandPaletteActions() {
        QTemporaryDir dir;
        Controller controller(dir.filePath("chatquay.db"));
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        auto *query = win->findChild<QQuickItem *>("historyQuery");
        auto *clearQuery = win->findChild<QQuickItem *>("clearHistoryQuery");
        auto *status = win->findChild<QQuickItem *>("historySearchStatus");
        auto *palette = win->findChild<QObject *>("commandPalette");
        auto *composer = win->findChild<QQuickItem *>("composer");
        auto *settings = win->findChild<QObject *>("settingsDialog");
        auto *workspaceSearch = win->findChild<QQuickItem *>("workspaceSearchButton");
        QVERIFY(query && clearQuery && status && palette && composer && settings && workspaceSearch);
        controller.open();
        QTRY_VERIFY(!controller.busy());
        const auto first = controller.current().value("id");
        QVERIFY(composer->setProperty("text", "Keep this draft"));
        composer->forceActiveFocus(Qt::TabFocusReason);

        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(query->hasActiveFocus());
        QTRY_VERIFY(palette->property("opened").toBool());
        const auto initialHeight = palette->property("height").toReal();
        QVERIFY(query->setProperty("text", " no_matching_conversation "));
        QTRY_COMPARE(status->property("text").toString(), QStringLiteral("No results"));
        QTRY_VERIFY(palette->property("height").toReal() < initialHeight);
        QVERIFY(clearQuery->isVisible());
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier,
                          clearQuery->mapToScene(clearQuery->boundingRect().center()).toPoint());
        QTRY_VERIFY(query->hasActiveFocus());
        QCOMPARE(query->property("text").toString(), QString{});
        QTRY_COMPARE(palette->property("height").toReal(), initialHeight);
        QTest::keyClick(win, Qt::Key_Down);
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_VERIFY(settings->property("opened").toBool());
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(composer->hasActiveFocus());
        QCOMPARE(composer->property("text").toString(), "Keep this draft");

        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(query->hasActiveFocus());
        QTRY_VERIFY(palette->property("opened").toBool());
        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(composer->hasActiveFocus());
        QCOMPARE(controller.current().value("id"), first);

        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(query->hasActiveFocus());
        QVERIFY(query->setProperty("text", "new conv"));
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_VERIFY(controller.current().value("id") != first);
        QTRY_VERIFY(composer->hasActiveFocus());
        QCOMPARE(composer->property("text").toString(), QString{});

        QVERIFY(!workspaceSearch->isVisible());
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(workspaceSearch->isVisible());
        workspaceSearch->forceActiveFocus(Qt::TabFocusReason);
        QTest::keyClick(win, Qt::Key_Space);
        QTRY_VERIFY(palette->property("opened").toBool() && query->hasActiveFocus());
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(workspaceSearch->hasActiveFocus());
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(!workspaceSearch->isVisible());

        win->resize(680, 640);
        auto *drawer = win->findChild<QObject *>("navigationDrawer");
        auto *toggle = win->findChild<QQuickItem *>("sidebarToggle");
        QVERIFY(drawer && toggle);
        QTRY_VERIFY(win->property("compact").toBool());
        QTRY_VERIFY(workspaceSearch->isVisible());
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier,
                          workspaceSearch->mapToScene(workspaceSearch->boundingRect().center()).toPoint());
        QTRY_VERIFY(palette->property("opened").toBool() && query->hasActiveFocus());
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!palette->property("visible").toBool());
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, toggle->mapToScene(toggle->boundingRect().center()).toPoint());
        QTRY_VERIFY(drawer->property("opened").toBool());
        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(query->hasActiveFocus());
        QVERIFY(!drawer->property("visible").toBool());
    }
    void settingsNavigationAndLanguage() {
        QTemporaryDir dir;
        Controller controller(dir.filePath("chatquay.db"));
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        controller.open();
        QTRY_VERIFY(!controller.busy());
        auto *panel = win->findChild<QObject *>("settingsDialog");
        QVERIFY(panel && QMetaObject::invokeMethod(panel, "open"));
        QTRY_VERIFY(panel->property("opened").toBool());
        QTranslator chinese;
        QVERIFY(chinese.load(QStringLiteral(CQ_ZH_CATALOG)));
        QVERIFY(QCoreApplication::installTranslator(&chinese));
        engine.retranslate();
        QVERIFY(QTest::qWaitForWindowExposed(win));
        win->grabWindow();
        auto tab = [&](int index) { return items(win->contentItem(), "settingsTab" + QString::number(index)).value(0); };
        for (int selected : {1, 0, 2}) {
            auto *target = tab(selected);
            QVERIFY(target);
            QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, target->mapToScene(target->boundingRect().center()).toPoint());
            QCOMPARE(panel->property("section").toInt(), selected);
            for (int i = 0; i < 3; ++i)
                QCOMPARE(tab(i)->property("selected").toBool(), i == selected);
        }
        QTest::mouseMove(win, win->contentItem()->boundingRect().center().toPoint());
        auto tabColor = [&](int index) {
            return tab(index)->property("background").value<QQuickItem *>()->property("color").value<QColor>();
        };
        QTRY_COMPARE(tabColor(0).alpha(), 0);
        QTRY_COMPARE(tabColor(1).alpha(), 0);
        QTRY_COMPARE(tabColor(2).alpha(), 0);
        auto *indicator = win->findChild<QQuickItem *>("settingsTabIndicator");
        QVERIFY(indicator);
        QTRY_COMPARE(indicator->x(), tab(2)->x());
        QTRY_COMPARE(indicator->width(), tab(2)->width());
        auto *actions = win->findChild<QQuickItem *>("preferencesActions");
        QVERIFY(actions && actions->isVisible());
        auto *save = actions->property("acceptButton").value<QQuickItem *>();
        auto *cancel = actions->property("cancelButton").value<QQuickItem *>();
        QVERIFY(save && cancel);
        QCOMPARE(save->property("text").toString(), QStringLiteral("保存"));
        QCOMPARE(cancel->property("text").toString(), QStringLiteral("取消"));
        const auto click = [win](QQuickItem *item) {
            QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier,
                              item->mapToScene(item->boundingRect().center()).toPoint());
        };
        auto option = [win](int index) { return items(win->contentItem(), "themeOption" + QString::number(index)).value(0); };
        auto *system = option(0);
        auto *light = option(1);
        auto *dark = option(2);
        QVERIFY(system && light && dark);
        QCOMPARE(system->property("text").toString(), QStringLiteral("系统"));
        QVERIFY(system->property("checked").toBool());
        win->grabWindow();
        QVERIFY(light->isVisible() && !light->boundingRect().isEmpty());
        click(light);
        QTRY_VERIFY(light->property("checked").toBool());
        light->forceActiveFocus(Qt::TabFocusReason);
        QTest::keyClick(win, Qt::Key_Right);
        QTRY_VERIFY(dark->property("checked").toBool() && dark->hasActiveFocus());
        if (auto output = qEnvironmentVariable("CHATQUAY_TEST_SETTINGS_SCREENSHOT"); !output.isEmpty())
            QVERIFY(win->grabWindow().save(output));
        click(cancel);
        QTRY_VERIFY(!panel->property("visible").toBool());
        QVERIFY(QMetaObject::invokeMethod(panel, "open"));
        QTRY_VERIFY(panel->property("opened").toBool());
        QVERIFY(system->property("checked").toBool());
        win->grabWindow();
        click(dark);
        click(save);
        QTRY_COMPARE(controller.settings().value("theme").toString(), QStringLiteral("dark"));
        QTRY_VERIFY(!panel->property("visible").toBool());
    }
    void reducedMotionPreference() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        Controller controller(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        auto *settings = win->findChild<QObject *>("settingsDialog");
        auto *palette = win->findChild<QObject *>("commandPalette");
        auto *drawer = win->findChild<QObject *>("navigationDrawer");
        auto *motion = engine.singletonInstance<DesktopStyle *>("ChatQuay", "DesktopStyle");
        QVERIFY(settings && palette && drawer && motion);
        QVERIFY(QTest::qWaitForWindowExposed(win));
        controller.open();
        QTRY_VERIFY(!controller.busy());
        const bool systemMotion = motion->animationsEnabled();
        const auto click = [win](QQuickItem *item) {
            QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier,
                              item->mapToScene(item->boundingRect().center()).toPoint());
        };

        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(palette->property("opened").toBool());
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!palette->property("visible").toBool());

        QVERIFY(QMetaObject::invokeMethod(settings, "open"));
        QTRY_VERIFY(settings->property("opened").toBool());
        auto *preferences = items(win->contentItem(), "settingsTab2").value(0);
        QVERIFY(preferences);
        click(preferences);
        QTRY_COMPARE(settings->property("section").toInt(), 2);
        win->grabWindow();
        auto *checkbox = win->findChild<QQuickItem *>("reduceMotion");
        auto *actions = win->findChild<QQuickItem *>("preferencesActions");
        QVERIFY(checkbox && actions);
        auto *save = actions->property("acceptButton").value<QQuickItem *>();
        QVERIFY(save);
        QVERIFY(!checkbox->property("checked").toBool());
        click(checkbox);
        QVERIFY(checkbox->property("checked").toBool());
        QCOMPARE(motion->animationsEnabled(), systemMotion);
        click(save);
        QTRY_VERIFY(!settings->property("visible").toBool());
        QTRY_VERIFY(!controller.busy());
        QVERIFY(!motion->animationsEnabled());
        QCOMPARE(Workspace(path).state().settings.value("reduce_motion").toString(), QStringLiteral("true"));
        for (auto *popup : {palette, settings}) {
            for (const auto *name : {"enter", "exit"}) {
                auto *transition = popup->property(name).value<QObject *>();
                QVERIFY(transition && !transition->property("enabled").toBool());
            }
        }

        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(palette->property("opened").toBool());
        QCOMPARE(palette->property("opacity").toReal(), 1.0);
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!palette->property("visible").toBool());

        win->resize(680, 640);
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(drawer->property("opened").toBool());
        QCOMPARE(drawer->property("position").toReal(), 1.0);
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(!drawer->property("visible").toBool());

        QVERIFY(QMetaObject::invokeMethod(settings, "open"));
        QTRY_VERIFY(settings->property("opened").toBool());
        win->grabWindow();
        QVERIFY(checkbox->property("checked").toBool());
        click(checkbox);
        click(save);
        QTRY_VERIFY(!settings->property("visible").toBool());
        QTRY_VERIFY(!controller.busy());
        QCOMPARE(motion->animationsEnabled(), systemMotion);
    }
    void geistChromeAndShortcuts() {
        // Verify Markdown links use Geist light/dark accessible link colors.
        {
            QQmlEngine mdEngine;
            QQmlComponent comp(&mdEngine);
            comp.setData("import QtQuick; TextEdit { width: 400 }", {});
            std::unique_ptr<QObject> edit(comp.create());
            QVERIFY(edit);
            auto *view = edit->property("textDocument").value<QQuickTextDocument *>();
            Markdown renderer;
            auto linkColor = [&](bool dark) {
                renderer.render(view, "See [Vercel](https://vercel.com).", dark, 400, 1);
                auto *doc = view->textDocument();
                for (auto b = doc->begin(); b.isValid(); b = b.next())
                    for (auto it = b.begin(); !it.atEnd(); ++it)
                        if (it.fragment().charFormat().isAnchor())
                            return it.fragment().charFormat().foreground().color();
                return QColor();
            };
            QCOMPARE(linkColor(false), QColor("#0068d6"));
            QCOMPARE(linkColor(true), QColor("#52a8ff"));
        }

        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        QString chatId;
        {
            Workspace w(path);
            chatId = w.db.createChat();
            w.renameChat(chatId, "Tokens & transitions");
            w.db.append(chatId, 1, compose("Hello", {}));
            w.savePreferences({{"theme", "system"}}, {});
        }
        Controller controller(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        QVERIFY(QTest::qWaitForWindowExposed(win));
        controller.open();
        QTRY_VERIFY(!controller.busy());

        // Sidebar preserves literal '&' without mnemonic parsing.
        QQuickItem *sidebarRow = nullptr;
        QTRY_VERIFY([&] {
            for (auto *item : items(win->contentItem(), "sidebarConversationRow")) {
                if (item->property("text").toString() == "Tokens & transitions") {
                    sidebarRow = item;
                    return true;
                }
            }
            return false;
        }());
        auto *rowContent = sidebarRow->property("contentItem").value<QQuickItem *>();
        QVERIFY(rowContent);
        bool plainTextLabelFound = false;
        for (auto *child : rowContent->childItems()) {
            if (child->property("text").toString() == "Tokens & transitions") {
                QCOMPARE(child->property("textFormat").toInt(), 0); // Text.PlainText
                plainTextLabelFound = true;
            }
        }
        QVERIFY(plainTextLabelFound);

        // Ctrl+B toggles desktop sidebar smoothly.
        auto *sidebarSlot = win->findChild<QQuickItem *>("sidebarSlot");
        QVERIFY(sidebarSlot && sidebarSlot->isVisible());
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(!win->property("sidebarExpanded").toBool());
        QTRY_VERIFY(!sidebarSlot->isVisible());
        QTest::keyClick(win, Qt::Key_B, Qt::ControlModifier);
        QTRY_VERIFY(win->property("sidebarExpanded").toBool());
        QTRY_VERIFY(sidebarSlot->isVisible() && sidebarSlot->width() >= 200);

        // Ctrl+, opens settings with immediate active tab indicator and flush-right Close button.
        auto *settings = win->findChild<QObject *>("settingsDialog");
        QVERIFY(settings);
        QTest::keyClick(win, Qt::Key_Comma, Qt::ControlModifier);
        QTRY_VERIFY(settings->property("opened").toBool());
        auto *indicator = win->findChild<QQuickItem *>("settingsTabIndicator");
        auto *tab0 = items(win->contentItem(), "settingsTab0").value(0);
        QVERIFY(indicator && tab0);
        QTRY_VERIFY(indicator->width() > 40);
        QCOMPARE(indicator->width(), tab0->width());
        auto *footer = settings->property("footer").value<QQuickItem *>();
        auto *actions = settings->property("actions").value<QObject *>();
        QVERIFY(footer && actions);
        auto *closeButton = actions->property("cancelButton").value<QQuickItem *>();
        QVERIFY(closeButton);
        const qreal closeRight = closeButton->mapRectToItem(footer, closeButton->boundingRect()).right();
        const qreal expectedRight = footer->width() - footer->property("rightPadding").toReal();
        QVERIFY2(qAbs(closeRight - expectedRight) <= 2.0,
                 qPrintable(QString("closeRight=%1 expectedRight=%2").arg(closeRight).arg(expectedRight)));
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!settings->property("visible").toBool());

        // Quick theme toggle button switches theme preference.
        auto *themeToggle = win->findChild<QQuickItem *>("themeToggleButton");
        auto *theme = engine.singletonInstance<QObject *>("ChatQuay", "Theme");
        QVERIFY(themeToggle && theme);
        const auto expectedTheme = theme->property("dark").toBool() ? QStringLiteral("light") : QStringLiteral("dark");
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier,
                          themeToggle->mapToScene(themeToggle->boundingRect().center()).toPoint());
        QTRY_COMPARE(controller.settings().value("theme").toString(), expectedTheme);
        QTRY_VERIFY(!controller.busy());
        QCOMPARE(Workspace(path).state().settings.value("theme").toString(), expectedTheme);

        // Command palette filters contextual actions and pins current conversation.
        auto *query = win->findChild<QQuickItem *>("historyQuery");
        QVERIFY(query);
        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        QTRY_VERIFY(query->hasActiveFocus());
        query->setProperty("text", "pin conversation");
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_VERIFY(!controller.busy());
        QTRY_VERIFY(controller.current().value("pinned").toBool());
    }
    void inlineProfileEditor() {
        QTemporaryDir dir;
        Controller controller(dir.filePath("chatquay.db"));
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *window = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(window);
        controller.open();
        QTRY_VERIFY(!controller.busy());
        window->resize(600, 560);
        auto *settings = window->findChild<QObject *>("settingsDialog");
        QVERIFY(settings);
        QVERIFY(QMetaObject::invokeMethod(settings, "open"));
        QTRY_VERIFY(settings->property("opened").toBool());
        const QVariantMap provider{{"name", "Local"}, {"base_url", "http://localhost:8080/v1"},
                                   {"default_model", "local-model"}};
        QVERIFY(QMetaObject::invokeMethod(settings, "editProfile", Q_ARG(QVariant, true), Q_ARG(QVariant, provider)));
        QTRY_VERIFY(settings->property("editing").toBool());
        QTRY_VERIFY(window->activeFocusItem() && window->activeFocusItem()->property("text") == "Local");
        auto *model = window->findChild<QQuickItem *>("profileModel");
        auto *advanced = window->findChild<QQuickItem *>("profileAdvanced");
        QVERIFY(model && advanced);
        window->grabWindow();
        QTest::mouseClick(window, Qt::LeftButton, Qt::NoModifier, model->mapToScene({20, model->height() / 2}).toPoint());
        QTRY_VERIFY(model->property("contentItem").value<QQuickItem *>()->hasActiveFocus());
        QTest::keyClick(window, Qt::Key_End);
        QTest::keyClick(window, Qt::Key_2);
        QCOMPARE(model->property("editText").toString(), "local-model2");
        QTest::mouseClick(window, Qt::LeftButton, Qt::NoModifier, advanced->mapToScene(advanced->boundingRect().center()).toPoint());
        QTRY_VERIFY(advanced->property("checked").toBool());
        if (auto output = qEnvironmentVariable("CHATQUAY_TEST_PROFILE_SCREENSHOT"); !output.isEmpty())
            QVERIFY(window->grabWindow().save(output));
        auto *save = window->findChild<QQuickItem *>("saveProfileButton");
        QVERIFY(save && save->isEnabled());
        QTest::mouseClick(window, Qt::LeftButton, Qt::NoModifier, save->mapToScene(save->boundingRect().center()).toPoint());
        QTRY_COMPARE(controller.providers().size(), 1);
        QTRY_VERIFY(!settings->property("editing").toBool());
        QVERIFY(settings->property("opened").toBool());
        const auto saved = controller.providers().first().toMap();
        QCOMPARE(saved.value("default_model").toString(), QString("local-model2"));
        QCOMPARE(settings->property("selectedProfile"), saved.value("id"));
    }
    void forkModelSelection() {
        QTemporaryDir dir;
        const auto file = dir.filePath("app.db");
        QString source, original, alternative;
        {
            Workspace w(file);
            for (const auto &name : {"Alpha", "Beta"})
                w.saveProvider({{"name", name},
                                {"default_model", "shared"},
                                {"base_url", "http://localhost/v1"},
                                {"provider_type", "openai-compatible"}},
                               {});
            const auto providers = w.state().providers;
            original = providers.first().value("id").toString();
            alternative = providers.last().value("id").toString();
            source = w.db.createChat();
            w.prepareTurn(source, original, "shared", {}, compose("Question", {}), -1);
        }
        Controller c(file);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        c.open();
        QTRY_VERIFY(!c.busy());
        c.selectChat(source);
        QTRY_VERIFY(!c.busy());
        auto selector = win->findChild<QQuickItem *>("modelSelector");
        QVERIFY(selector);
        QTRY_COMPARE(selector->property("providerId").toString(), original);
        auto *more = win->findChild<QQuickItem *>("conversationActionsButton");
        auto *menu = win->findChild<QObject *>("conversationActionsMenu");
        QVERIFY(more && menu);
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, more->mapToScene({2, 2}).toPoint());
        QTRY_VERIFY(menu->property("opened").toBool());
        auto *menuContent = menu->property("contentItem").value<QQuickItem *>();
        QVERIFY(menuContent);
        const auto topRight = menuContent->mapToScene(menuContent->boundingRect().topRight());
        const auto anchor = more->mapToScene(more->boundingRect().bottomRight());
        QVERIFY(qAbs(topRight.x() - anchor.x()) < 10 && topRight.y() >= anchor.y());
        const auto actions = menuContent->property("contentItem").value<QQuickItem *>();
        QVERIFY(actions);
        for (auto *action : actions->childItems()) {
            auto *label = action->property("contentItem").value<QQuickItem *>();
            if (label) QVERIFY2(!label->property("truncated").toBool(), qPrintable(action->property("text").toString()));
        }
        const auto menuScreenshot = qEnvironmentVariable("CHATQUAY_TEST_MENU_SCREENSHOT");
        if (!menuScreenshot.isEmpty()) QVERIFY(win->grabWindow().save(menuScreenshot));
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!menu->property("visible").toBool());
        QElapsedTimer openTime;
        openTime.start();
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, selector->mapToScene(selector->boundingRect().center()).toPoint());
        auto filter = win->findChild<QQuickItem *>("modelQuery");
        QVERIFY(filter);
        QVERIFY(QTest::qWaitFor([&] { return filter->hasActiveFocus(); }));
        if (qEnvironmentVariableIsSet("CHATQUAY_TEST_FRAME_TIMING")) qInfo() << "picker focus ms" << openTime.elapsed();
        const auto pickerScreenshot = qEnvironmentVariable("CHATQUAY_TEST_PICKER_SCREENSHOT");
        if (!pickerScreenshot.isEmpty()) {
            auto *picker = win->findChild<QObject *>("modelPicker");
            QVERIFY(picker);
            QTRY_VERIFY(picker->property("opened").toBool());
            QVERIFY(win->grabWindow().save(pickerScreenshot));
        }
        filter->setProperty("text", "Beta");
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_COMPARE(selector->property("providerId").toString(), alternative);
        QVERIFY(c.current().value("id").toString() != source);
        QCOMPARE(c.current().value("provider_id").toString(), alternative);
        QCOMPARE(selector->property("modelId").toString(), "shared");
        Workspace reopened(file);
        auto fork = c.current().value("id").toString();
        reopened.prepareTurn(fork, alternative, "shared", {}, {}, -1);
        QCOMPARE(reopened.db.query("select provider_id from conversations where id=?", {fork})
                     .first()
                     .value("provider_id"),
                 alternative);
        QCOMPARE(reopened.db.query("select provider_id from conversations where id=?", {source})
                     .first()
                     .value("provider_id"),
                 original);
    }
    void independentAssistantAndModel() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        QTcpServer server;
        QVERIFY(server.listen(QHostAddress::LocalHost));
        {
            Workspace w(path);
            w.saveProvider({{"name", "Local"}, {"default_model", "first"}, {"models", QStringList{"second"}},
                            {"base_url", QString("http://127.0.0.1:%1/v1").arg(server.serverPort())},
                            {"provider_type", "openai-compatible"}}, {});
            w.saveAssistant({{"id", "writer"}, {"name", "Writer"}, {"model", "preferred"},
                             {"system_prompt", "Write concisely."}});
        }
        Controller c(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        c.open();
        auto *assistant = win->findChild<QQuickItem *>("assistantSelector");
        auto *model = win->findChild<QQuickItem *>("modelSelector");
        auto *filter = win->findChild<QQuickItem *>("modelQuery");
        QVERIFY(assistant && model && filter);
        QTRY_COMPARE(model->property("modelId").toString(), "first");
        const auto click = [&](QQuickItem *item) {
            QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, item->mapToScene(item->boundingRect().center()).toPoint());
        };
        click(assistant);
        QTest::keyClick(win, Qt::Key_Down);
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_COMPARE(assistant->property("assistantId").toString(), "writer");
        QCOMPARE(model->property("modelId").toString(), "first");
        click(model);
        QTRY_VERIFY(filter->hasActiveFocus());
        filter->setProperty("text", "second");
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_COMPARE(model->property("modelId").toString(), "second");
        QCOMPARE(assistant->property("assistantId").toString(), "writer");
        auto *composer = win->findChild<QQuickItem *>("composer");
        QVERIFY(composer);
        composer->setProperty("text", "Hello");
        composer->forceActiveFocus();
        QTest::keyClick(win, Qt::Key_Return, Qt::ControlModifier);
        QTRY_VERIFY(server.hasPendingConnections());
        auto *connection = server.nextPendingConnection();
        QByteArray request;
        QTRY_VERIFY((request += connection->readAll()).contains("Write concisely.") && request.contains("\"second\""));
        connection->write("HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\n"
                          "data: {\"choices\":[{\"delta\":{\"content\":\"OK\"}}]}\n\ndata: [DONE]\n\n");
        connection->disconnectFromHost();
        QTRY_VERIFY(!c.busy());
        QVERIFY2(c.error().isEmpty(), qPrintable(c.error()));
        QCOMPARE(c.current().value("assistant_id").toString(), "writer");
        QCOMPARE(c.current().value("model_id").toString(), "second");
        QVERIFY(!assistant->isEnabled());
        c.newChat();
        QTRY_VERIFY(!c.busy());
        QTRY_VERIFY(assistant->isEnabled());
        QCOMPARE(assistant->property("assistantId").toString(), "writer");
        QCOMPARE(model->property("modelId").toString(), "second");
    }
    void choicePopup() {
        QQmlEngine engine;
        QQmlComponent component(&engine);
        component.setData(R"(
            import QtQuick
            import QtQuick.Controls
            import ChatQuay
            ApplicationWindow {
                width: 320; height: 240; visible: true
                Choice {
                    objectName: "choice"
                    width: 180; x: 20; y: 186
                    model: [{name: "Alpha"}, {name: "Beta"}]; textRole: "name"
                }
            })", {});
        std::unique_ptr<QObject> root(component.create());
        auto *win = qobject_cast<QQuickWindow *>(root.get());
        QVERIFY2(win, qPrintable(component.errorString()));
        auto *choice = win->findChild<QQuickItem *>("choice");
        QVERIFY(choice);
        auto *popup = choice->property("popup").value<QObject *>();
        QVERIFY(popup);
        auto center = choice->mapToScene(choice->boundingRect().center()).toPoint();
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, center);
        QTRY_VERIFY(popup->property("opened").toBool());
        auto *list = popup->property("contentItem").value<QQuickItem *>();
        QVERIFY(list);
        QTRY_VERIFY(list->height() > 50);
        QVERIFY(list->mapToScene(list->boundingRect().bottomLeft()).y() < choice->mapToScene({0, 0}).y());
        auto *rows = list->property("contentItem").value<QQuickItem *>();
        QVERIFY(rows);
        QQuickItem *beta = nullptr;
        for (auto *child : rows->childItems()) {
            if (child->property("text").toString() == "Beta") beta = child;
        }
        QVERIFY(beta);
        const auto second = beta->mapToScene(beta->boundingRect().center()).toPoint();
        QVERIFY(win->contentItem()->boundingRect().contains(second));
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, second);
        QTRY_COMPARE(choice->property("currentText").toString(), "Beta");
        QTRY_VERIFY(!popup->property("visible").toBool());
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, center);
        QTRY_VERIFY(popup->property("opened").toBool());
        QTest::keyClick(win, Qt::Key_Up);
        QTest::keyClick(win, Qt::Key_Escape);
        QTRY_VERIFY(!popup->property("visible").toBool());
        QCOMPARE(choice->property("currentIndex").toInt(), 1);
    }
    void longCodeBlockCopy() {
        QTemporaryDir dir;
        const auto path = dir.filePath("chatquay.db");
        const QString code = "    value = \"" + QString(180, 'x') + "\"\n    print(value)";
        Workspace workspace(path);
        const auto id = workspace.db.createChat();
        workspace.db.append(id, 2, compose(QStringLiteral("Earlier paragraph.\n\n").repeated(35)
                                           + "```python\n" + code + "\n```\n\nDone.", {}));
        Controller controller(path);
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &controller);
        engine.loadFromModule("ChatQuay", "Main");
        auto *win = qobject_cast<QQuickWindow *>(engine.rootObjects().value(0));
        QVERIFY(win);
        controller.open();
        auto *history = win->findChild<QQuickItem *>("messageList");
        auto *bar = win->findChild<QQuickItem *>("messageScrollBar");
        QVERIFY(history && bar);
        for (const int width : {980, 560}) {
            win->resize(width, 640);
            if (width == 560) QTRY_COMPARE(history->width(), width - 36);
            QTRY_COMPARE(history->property("measureIndex").toInt(), 1);
            auto *reply = items(history, "formattedMessage").value(0);
            QVERIFY(reply);
            auto *doc = reply->property("textDocument").value<QQuickTextDocument *>()->textDocument();
            auto block = doc->find("value =").block();
            QVERIFY(block.isValid());
            QTRY_VERIFY(block.layout()->lineCount() > 1);
            for (int i = 0; i < block.layout()->lineCount(); ++i) {
                const auto line = block.layout()->lineAt(i);
                QVERIFY(line.x() + line.naturalTextWidth() <= reply->width() - reply->property("rightPadding").toReal() + 1);
            }
            const int codePosition = doc->find("print(value)").selectionStart();
            QVERIFY(codePosition >= 0);
            QPoint pointer;
            const auto codeLineInViewport = [&] {
                QRectF line;
                if (!QMetaObject::invokeMethod(reply, "positionToRectangle", Q_RETURN_ARG(QRectF, line),
                                               Q_ARG(int, codePosition)))
                    return false;
                pointer = reply->mapToScene(line.center()).toPoint();
                return history->property("atYEnd").toBool()
                    && history->mapRectToScene(history->boundingRect()).contains(pointer);
            };
            QTRY_VERIFY2(codeLineInViewport(),
                         qPrintable(QString("width=%1, code line at %2,%3, contentY=%4, contentHeight=%5")
                             .arg(width).arg(pointer.x()).arg(pointer.y()).arg(history->property("contentY").toReal())
                             .arg(history->property("contentHeight").toReal())));
            QTest::mouseMove(win, pointer);
            auto *copy = reply->findChild<QQuickItem *>("copyCodeButton");
            QTRY_VERIFY(copy && copy->isVisible());
            const auto hit = copy->mapRectToScene(copy->boundingRect());
            QVERIFY(!bar->mapRectToScene(bar->boundingRect()).intersects(hit));
            const auto center = hit.center().toPoint();
            for (int step = 1; step <= 8; ++step)
                QTest::mouseMove(win, pointer + (center - pointer) * (step / 8.0));
            QVERIFY2(copy->isVisible() && copy->mapRectToScene(copy->boundingRect()).contains(center),
                     qPrintable(QString("width=%1 target=(%2,%3), actual=(%4,%5), pointer=(%6,%7), position=%8, visible=%9")
                         .arg(width).arg(center.x()).arg(center.y()).arg(copy->mapToScene({0, 0}).x())
                         .arg(copy->mapToScene({0, 0}).y()).arg(pointer.x()).arg(pointer.y())
                         .arg(copy->property("position").toInt()).arg(copy->isVisible())));
            QGuiApplication::clipboard()->clear();
            QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, center);
            QCOMPARE(QGuiApplication::clipboard()->text(), code);
            if (auto output = qEnvironmentVariable("CHATQUAY_TEST_CODE_SCREENSHOT"); !output.isEmpty())
                QVERIFY(win->grabWindow().save(output));
        }
    }
    void historyScene() {
        QTemporaryDir dir;
        auto path = dir.filePath("chatquay.db");
        {
            Workspace w(path);
            auto id = w.db.createChat();
            w.db.transaction([&] {
                w.db.query("update conversations set title='Release checklist' where id=?", {id});
                for (int i = 0; i < 1000; ++i)
                    w.db.append(id, i % 2 + 1,
                                compose(i % 2
                                            ? "### Incremental output\n\n```cpp\nconst int tokens = 42;\n```"
                                        : i == 20 ? "检查 history_id"
                                                  : "How does streaming work?",
                                        {}));
            });
        }
        Controller c(path);
        QQmlApplicationEngine engine;
        QStringList warnings;
        connect(&engine, &QQmlEngine::warnings, &engine, [&](const auto &errors) {
            for (auto &e : errors)
                warnings.append(e.toString());
        });
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        QVERIFY(!engine.rootObjects().isEmpty());
        auto win = qobject_cast<QQuickWindow *>(engine.rootObjects().first());
        QVERIFY(win);
        c.open();
        QTRY_VERIFY(!c.busy());
        QVERIFY2(c.error().isEmpty(), qPrintable(c.error()));
        QCOMPARE(c.messages()->rowCount(), 32);
        QVERIFY(c.hasOlder());
        QTRY_VERIFY(!items(win->contentItem(), "formattedMessage").isEmpty());
        auto rendered = items(win->contentItem(), "formattedMessage");
        QVERIFY(rendered.size() < 16);
        auto doc = rendered.last()->property("textDocument").value<QQuickTextDocument *>()->textDocument();
        QVERIFY(doc->toPlainText().contains("const int tokens = 42;"));
        QVERIFY(!doc->toPlainText().contains("```"));
        bool highlighted = false;
        for (auto b = doc->begin(); b.isValid(); b = b.next())
            highlighted |= !b.layout()->formats().isEmpty();
        QVERIFY(highlighted);
        QImage local(4, 4, QImage::Format_RGB32);
        local.fill(Qt::red);
        auto pathToImage = dir.filePath("local.png");
        QVERIFY(local.save(pathToImage));
        auto resource = doc->resource(QTextDocument::ImageResource, QUrl::fromLocalFile(pathToImage));
        QVERIFY(resource.value<QImage>().isNull());
        c.older();
        QTRY_VERIFY(!c.busy());
        QCOMPARE(c.messages()->rowCount(), 64);
        QTest::keyClick(win, Qt::Key_K, Qt::ControlModifier);
        auto query = win->findChild<QQuickItem *>("historyQuery");
        QVERIFY(query);
        QTRY_VERIFY(query->hasActiveFocus());
        QSignalSpy found(&c, &Controller::searchFinished);
        query->setProperty("text", "streaming work");
        QTRY_VERIFY(!found.isEmpty());
        QCOMPARE(found.last().at(2).toList().size(), 32);
        for (int i = 0; i < 32; ++i)
            QTest::keyClick(win, Qt::Key_Down);
        QTRY_COMPARE(found.last().at(1).toInt(), 32);
        found.clear();
        query->setProperty("text", "检查");
        QTRY_VERIFY(!found.isEmpty());
        QCOMPARE(found.last().at(2).toList().size(), 1);
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_VERIFY(!c.busy());
        QTRY_COMPARE(win->property("highlightedSequence").toInt(), 20);
        QVERIFY(c.hasNewer() && c.hasOlder());
        QCOMPARE(c.messages()->data(c.messages()->index(16, 0), MessageModel::Sequence).toInt(), 20);
        c.newer();
        QTRY_VERIFY(!c.busy());
        QCOMPARE(c.messages()->rowCount(), 64);
        c.latest();
        QTRY_VERIFY(!c.busy());
        QVERIFY(!c.hasNewer());
        auto thread = win->findChild<QQuickItem *>("messageList");
        QVERIFY(thread);
        QTRY_COMPARE(thread->property("measureIndex").toInt(), thread->property("count").toInt());
        QTRY_VERIFY2_WITH_TIMEOUT(thread->property("atYEnd").toBool(),
            qPrintable(QString("following=%1 y=%2 origin=%3 height=%4 content=%5")
                .arg(win->property("following").toBool()).arg(thread->property("contentY").toDouble())
                .arg(thread->property("originY").toDouble()).arg(thread->height())
                .arg(thread->property("contentHeight").toDouble())), 3000);
        if (auto output = qEnvironmentVariable("CHATQUAY_TEST_SCREENSHOT"); !output.isEmpty())
            QVERIFY(win->grabWindow().save(output));
        QQuickItem *reply = nullptr;
        for (auto *item : items(thread, "formattedMessage")) {
            const auto y = item->mapToItem(thread, QPointF{}).y();
            if (y >= 0 && y + item->height() <= thread->height()) {
                reply = item;
                break;
            }
        }
        QVERIFY(reply);
        const auto messageDoc = reply->property("textDocument").value<QQuickTextDocument *>()->textDocument();
        const int codePosition = messageDoc->find("int tokens").selectionStart();
        QVERIFY(codePosition >= 0);
        auto copy = reply->findChild<QQuickItem *>("copyCodeButton");
        QVERIFY(copy);
        reply->forceActiveFocus(Qt::TabFocusReason);
        reply->setProperty("cursorPosition", codePosition);
        QTRY_VERIFY(copy->isVisible());
        copy->forceActiveFocus(Qt::TabFocusReason);
        QTest::keyClick(win, Qt::Key_Space);
        QCOMPARE(QGuiApplication::clipboard()->text(), "const int tokens = 42;");
        QRectF line;
        QVERIFY(QMetaObject::invokeMethod(reply, "positionToRectangle", Q_RETURN_ARG(QRectF, line),
                                          Q_ARG(int, codePosition)));
        QTest::mouseMove(win, reply->mapToScene(line.center()).toPoint());
        QTRY_VERIFY(copy->isVisible());
        const auto buttonCenter = copy->mapToScene(copy->boundingRect().center()).toPoint();
        QTest::mouseMove(win, buttonCenter);
        QTRY_VERIFY(copy->isVisible());
        QGuiApplication::clipboard()->clear();
        QTest::mouseClick(win, Qt::LeftButton, Qt::NoModifier, buttonCenter);
        QVERIFY2(QGuiApplication::clipboard()->text() == "const int tokens = 42;",
                 qPrintable(QString("Copy button at %1,%2 moved to y=%3, visible=%4, code position=%5, expected=%6")
                    .arg(buttonCenter.x()).arg(buttonCenter.y()).arg(copy->mapToScene(copy->boundingRect().center()).y())
                    .arg(copy->isVisible()).arg(copy->property("position").toInt()).arg(codePosition)));
        auto settings = win->findChild<QObject *>("settingsDialog");
        QVERIFY(settings);
        QVERIFY(QMetaObject::invokeMethod(settings, "open"));
        QTRY_VERIFY(settings->property("opened").toBool());
        QVERIFY2(warnings.isEmpty(), qPrintable(warnings.join('\n')));
    }
    void streamedToolRoundAndCancellation() {
        QTcpServer server;
        QVERIFY(server.listen(QHostAddress::LocalHost));
        QList<QJsonObject> requests;
        QJsonObject titleRequest;
        QPointer<QTcpSocket> titleSocket;
        QPointer<QTcpSocket> pending;
        connect(&server, &QTcpServer::newConnection, this, [&] {
            auto *socket = server.nextPendingConnection();
            connect(socket, &QTcpSocket::readyRead, socket, [&, socket, buffer = QByteArray{}]() mutable {
                buffer += socket->readAll();
                auto boundary = buffer.indexOf("\r\n\r\n");
                if (boundary < 0)
                    return;
                auto body = QJsonDocument::fromJson(buffer.sliced(boundary + 4));
                if (!body.isObject())
                    return;
                socket->write(
                    "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\n");
                if (!body.object().contains("tools") && body.object().value("messages").toArray().first()
                        .toObject().value("role") == "system") {
                    titleRequest = body.object();
                    titleSocket = socket;
                    return;
                }
                requests.append(body.object());
                if (requests.size() == 1)
                    socket->write(
                        "data: "
                        "{\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"t1\",\"function\":{"
                        "\"name\":\"get_current_time\",\"arguments\":\"{}\"}}]}}]}\n\ndata: [DONE]\n\n");
                else
                    socket->write("data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n");
                if (requests.size() < 3) {
                    if (requests.size() == 2)
                        socket->write("data: [DONE]\n\n");
                    socket->disconnectFromHost();
                } else if (requests.size() == 3) {
                    QTimer::singleShot(100, socket, [socket] {
                        socket->write("data: {\"choices\":[{\"delta\":{\"content\":\" answer\"}}]}\n\n");
                    });
                } else {
                    pending = socket;
                }
                buffer.clear();
            });
        });
        QTemporaryDir dir;
        auto file = dir.filePath("app.db");
        Controller c(file, [](const QString &) { return QString(); });
        QQmlApplicationEngine engine;
        engine.rootContext()->setContextProperty("backend", &c);
        engine.loadFromModule("ChatQuay", "Main");
        QVERIFY(!engine.rootObjects().isEmpty());
        auto *root = engine.rootObjects().first();
        c.open();
        QTRY_VERIFY(!c.busy());
        c.saveProvider({{"name", "Local"},
                        {"base_url", QString("http://127.0.0.1:%1/v1").arg(server.serverPort())},
                        {"default_model", "example"},
                        {"provider_type", "openai-compatible"}},
                       {});
        QTRY_VERIFY(!c.busy());
        QVERIFY2(c.error().isEmpty(), qPrintable(c.error()));
        auto id = c.providers().first().toMap().value("id").toString();
        auto *composer = root->findChild<QObject *>("composer");
        auto *sendButton = root->findChild<QObject *>("sendButton");
        QVERIFY(composer && sendButton);
        auto *win = qobject_cast<QQuickWindow *>(root);
        auto *editor = qobject_cast<QQuickItem *>(composer);
        QVERIFY(win && editor);
        editor->forceActiveFocus();
        QImage screenshot(8, 8, QImage::Format_RGB32);
        screenshot.fill(Qt::green);
        QGuiApplication::clipboard()->setImage(screenshot);
        QTest::keyClick(win, Qt::Key_V, Qt::ControlModifier);
        QFile document(dir.filePath("notes.txt"));
        QVERIFY(document.open(QIODevice::WriteOnly));
        document.write("dropped document");
        document.close();
        QMimeData mime;
        mime.setUrls({QUrl::fromLocalFile(document.fileName())});
        const auto point = editor->mapToScene(QPointF(5, 5)).toPoint();
        QDragEnterEvent enter(point, Qt::CopyAction, &mime, Qt::LeftButton, Qt::NoModifier);
        QCoreApplication::sendEvent(win, &enter);
        QDropEvent drop(point, Qt::CopyAction, &mime, Qt::LeftButton, Qt::NoModifier);
        QCoreApplication::sendEvent(win, &drop);
        const auto draftFiles = root->property("attachments").value<QJSValue>().toVariant().toList();
        QCOMPARE(draftFiles.size(), 2);
        const auto screenshotValue = draftFiles.first().toMap().value("image");
        QVERIFY(screenshotValue.value<QObject *>());
        QCOMPARE(draftFiles.last().toUrl(), QUrl::fromLocalFile(document.fileName()));
        engine.collectGarbage();
        QVERIFY(composer->setProperty("text", "What time is it?"));
        QTRY_VERIFY(sendButton->property("enabled").toBool());
        QVERIFY(QMetaObject::invokeMethod(sendButton, "click"));
        QTRY_VERIFY(!c.busy());
        QVERIFY2(c.error().isEmpty(), qPrintable(c.error()));
        QCOMPARE(requests.size(), 2);
        QTRY_VERIFY(titleSocket);
        QCOMPARE(c.current().value("title").toString(), QStringLiteral("What time is it?"));
        titleSocket->write("data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"Considering the topic\"}}]}\n\n");
        if (titleRequest.value("max_tokens").toInt() > 128)
            titleSocket->write("data: {\"choices\":[{\"delta\":{\"content\":\"Current time\"}}]}\n\n");
        titleSocket->write("data: [DONE]\n\n");
        titleSocket->disconnectFromHost();
        QTRY_COMPARE(c.current().value("title").toString(), QStringLiteral("Current time"));
        const auto titleInput = titleRequest.value("messages").toArray().last().toObject().value("content").toString();
        QVERIFY(titleInput.contains("What time is it?") && titleInput.contains("partial"));
        QVERIFY(!titleInput.contains("dropped document") && !titleInput.contains("data:image"));
        QVERIFY(QMetaObject::invokeMethod(root, "renameConversation", Q_ARG(QVariant, c.current().value("id")),
                                          Q_ARG(QVariant, c.current().value("title"))));
        auto *suggest = root->findChild<QQuickItem *>("suggestTitleButton");
        auto *field = root->findChild<QQuickItem *>("renameInput");
        QVERIFY(suggest && field && suggest->isVisible());
        titleSocket.clear();
        QVERIFY(QMetaObject::invokeMethod(suggest, "click"));
        QTRY_VERIFY(titleSocket);
        titleSocket->write("data: {\"choices\":[{\"delta\":{\"content\":\"Time zones\"}}]}\n\ndata: [DONE]\n\n");
        titleSocket->disconnectFromHost();
        QTRY_COMPARE(field->property("text").toString(), QStringLiteral("Time zones"));
        QCOMPARE(c.current().value("title").toString(), QStringLiteral("Current time"));
        QTest::keyClick(win, Qt::Key_Return);
        QTRY_COMPARE(c.current().value("title").toString(), QStringLiteral("Time zones"));
        const auto sentParts = compact(requests.first().value("messages").toArray());
        QVERIFY(sentParts.contains("data:image/png;base64,"));
        QVERIFY(sentParts.contains("dropped document"));
        QVERIFY(compact(requests[1].value("messages").toArray()).contains("time_zone"));
        QCOMPARE(c.messages()->rowCount(), 2);
        const auto refs = c.messages()->index(0, 0).data(MessageModel::AttachmentRefs).toList();
        QCOMPARE(refs.size(), 2);
        QCOMPARE(refs.last().toMap().value("name").toString(), "notes.txt");
        composer->setProperty("text", "Draft to restore");
        root->setProperty("attachments", QVariantList{QUrl::fromLocalFile(document.fileName())});
        QVERIFY(QMetaObject::invokeMethod(root, "beginEdit", Q_ARG(QVariant, 0),
                                          Q_ARG(QVariant, QString("What time is it?")), Q_ARG(QVariant, refs)));
        QCOMPARE(root->property("editing").toInt(), 0);
        QVERIFY(QMetaObject::invokeMethod(root, "clearDraft"));
        QCOMPARE(composer->property("text").toString(), "Draft to restore");
        QCOMPARE(root->property("attachments").toList(), QVariantList{QUrl::fromLocalFile(document.fileName())});
        c.send("Again", {}, id, "example", {}, -1, false);
        QTRY_COMPARE(c.messages()->data(c.messages()->index(3, 0), MessageModel::Body).toString(),
                     "partial answer");
        const QString source = c.generatingChat();
        c.newChat();
        QTRY_VERIFY(!c.navigating());
        const auto draftChat = c.current().value("id").toString();
        QVERIFY(draftChat != source && !c.generating());
        QVERIFY(root->findChild<QQuickItem *>("attachButton")->isEnabled());
        QVERIFY(root->findChild<QQuickItem *>("showActiveReply")->isVisible());
        composer->setProperty("text", "A separate draft");
        QSignalSpy found(&c, &Controller::searchFinished);
        c.search("Again", 0);
        QTRY_COMPARE(found.size(), 1);
        QCOMPARE(found.first().at(2).toList().first().toMap().value("id"), source);
        c.selectChat(source);
        QTRY_VERIFY(!c.navigating());
        QCOMPARE(c.messages()->data(c.messages()->index(3, 0), MessageModel::Body).toString(),
                 "partial answer");
        c.selectChat(draftChat);
        QTRY_VERIFY(!c.navigating());
        c.stop();
        QTRY_VERIFY(!c.busy());
        QVERIFY(c.error().isEmpty());
        Store reopened(file);
        QCOMPARE(c.current().value("id"), draftChat);
        QCOMPARE(composer->property("text").toString(), "A separate draft");
        QCOMPARE(c.messages()->rowCount(), 0);
        auto rows = reopened.page(source, 100, 10);
        QCOMPARE(rows.size(), 4);
        QVERIFY(rows.first().value("content_json").toString().contains("partial answer"));
        QVERIFY(rows.at(2).value("content_json").toString().contains("tool_result"));
        QVERIFY(!compact(requests[2].value("messages").toArray()).contains("time_zone"));
        const auto third = reopened.createChat();
        reopened.append(third, 1, compose("release checklist", {}));
        c.selectChat(source);
        QTRY_VERIFY(!c.navigating());
        c.send("Continue", {}, id, "example", {}, -1, false);
        QTRY_COMPARE(requests.size(), 4);
        c.selectChat(draftChat);
        QTRY_VERIFY(!c.navigating());
        found.clear();
        c.search("release checklist", 0);
        QTRY_COMPARE(found.size(), 1);
        const auto hit = found.first().at(2).toList().first().toMap();
        c.locate(hit.value("id").toString(), hit.value("sequence").toLongLong());
        QTRY_VERIFY(!c.navigating());
        QVERIFY(pending);
        pending->write("data: [DONE]\n\n");
        pending->disconnectFromHost();
        QTRY_VERIFY(!c.busy());
        QVERIFY2(c.error().isEmpty(), qPrintable(c.error()));
        QCOMPARE(c.current().value("id"), third);
        QCOMPARE(reopened.page(source, 100, 10).size(), 6);
        QCOMPARE(c.messages()->rowCount(), 1);
        c.selectChat(draftChat);
        QTRY_VERIFY(!c.navigating());
        QCOMPARE(composer->property("text").toString(), "A separate draft");
        c.selectChat(source);
        QTRY_VERIFY(!c.navigating());
        c.send("Long reply", {}, id, "example", {}, -1, false);
        QTRY_COMPARE(requests.size(), 5);
        QVERIFY(pending);
        const QString body = QStringLiteral("### Section\n\n- Reading a list\n\n```cpp\nint x;\n```\n\n").repeated(40);
        QJsonObject delta{{"delta", QJsonObject{{"content", body}}}};
        pending->write("data: " + QJsonDocument(QJsonObject{{"choices", QJsonArray{delta}}})
                                       .toJson(QJsonDocument::Compact) + "\n\n");
        QTRY_COMPARE(c.messages()->data(c.messages()->index(7, 0), MessageModel::Body).toString(), "partial" + body);
        auto *list = root->findChild<QQuickItem *>("messageList");
        QTRY_VERIFY(list->property("atYEnd").toBool());
        root->setProperty("following", false);
        QVERIFY(QMetaObject::invokeMethod(list, "showMessage", Q_ARG(int, 0), Q_ARG(bool, false)));
        QTRY_VERIFY(!list->property("atYEnd").toBool());
        QQuickItem *firstRow = nullptr;
        for (auto *slot : items(list, "messageSlot"))
            if (slot->property("index").toInt() == 0) firstRow = slot;
        QVERIFY(firstRow);
        const auto anchor = firstRow->mapToItem(list, QPointF{}).y();
        QSignalSpy resets(c.messages(), &QAbstractItemModel::modelReset);
        pending->write("data: [DONE]\n\n");
        pending->disconnectFromHost();
        QTRY_VERIFY(!c.busy());
        QCOMPARE(resets.count(), 0);
        QCOMPARE(firstRow->mapToItem(list, QPointF{}).y(), anchor);
        QVERIFY(!root->property("following").toBool());
        QCOMPARE(c.messages()->rowCount(), 8);
        QVERIFY(!c.messages()->data(c.messages()->index(7, 0), MessageModel::Streaming).toBool());
    }
};
int main(int argc, char **argv) {
    QGuiApplication app(argc, argv);
    if (const auto font = qEnvironmentVariable("CHATQUAY_TEST_FONT"); !font.isEmpty()) {
        const auto families = QFontDatabase::applicationFontFamilies(QFontDatabase::addApplicationFont(font));
        if (families.isEmpty()) return 1;
        app.setFont(QFont(families.first()));
    }
    DesktopStyle::apply();
    DesktopTest test;
    return QTest::qExec(&test, argc, argv);
}
#include "desktop_test.moc"

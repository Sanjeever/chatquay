#include "controller.h"
#include "markdown.h"
#include <QGuiApplication>
#include <QIcon>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQmlComponent>
#include <QTextDocument>
#include <QStandardPaths>
#include <QDir>
#include <QTimer>
#include <QTranslator>
#include <QTemporaryDir>
#include <QStyleHints>
#include <QQuickStyle>
#include <QQmlExtensionPlugin>
Q_IMPORT_QML_PLUGIN(ChatQuayPlugin)

int main(int argc, char **argv) {
    QGuiApplication app(argc, argv);
    app.setApplicationName("ChatQuay");
#ifdef Q_OS_WIN
    QGuiApplication::setWindowIcon(QIcon(QStringLiteral(":/assets/chatquay.ico")));
    if (app.arguments().contains("--smoke-test") && app.windowIcon().pixmap(20, 20).isNull())
        return 5;
#endif
    app.setApplicationVersion("0.3.0");
#ifdef Q_OS_WIN
    QQuickStyle::setStyle("FluentWinUI3");
#elif defined(Q_OS_MACOS)
    QQuickStyle::setStyle("macOS");
#endif
    std::unique_ptr<QTemporaryDir> scratch;
    if (app.arguments().contains("--smoke-test"))
        scratch = std::make_unique<QTemporaryDir>();
    if (scratch && !scratch->isValid())
        return 3;
    const auto root =
        scratch
            ? scratch->path()
            : qEnvironmentVariable("CHATQUAY_DATA_DIR",
                                   QStandardPaths::writableLocation(QStandardPaths::AppLocalDataLocation));
    Controller controller(QDir(root).filePath("chatquay.db"));
    QTranslator chinese, baseChinese, quickChinese;
    if (!chinese.load(":/i18n/zh_CN.qm") || !baseChinese.load(":/i18n/qtbase_zh_CN.qm") ||
        !quickChinese.load(":/i18n/qtdeclarative_zh_CN.qm"))
        return 2;
    QQmlApplicationEngine engine;
    bool translated = false;
    QObject::connect(&controller, &Controller::stateChanged, &engine, [&] {
        const auto settings = controller.settings();
        const bool zh = settings.value("language") == "zh-CN";
        if (zh != translated) {
            translated = zh;
            for (auto *catalog : {&baseChinese, &quickChinese, &chinese}) {
                if (zh)
                    app.installTranslator(catalog);
                else
                    app.removeTranslator(catalog);
            }
            QLocale::setDefault(zh ? QLocale("zh_CN") : QLocale("en_US"));
            engine.retranslate();
        }
        auto theme = settings.value("theme").toString();
        app.styleHints()->setColorScheme(theme == "dark"    ? Qt::ColorScheme::Dark
                                         : theme == "light" ? Qt::ColorScheme::Light
                                                            : Qt::ColorScheme::Unknown);
    });
    engine.rootContext()->setContextProperty("backend", &controller);
    if (scratch)
        engine.setInitialProperties({{"visible", false}});
    engine.loadFromModule("ChatQuay", "Main");
    if (engine.rootObjects().isEmpty())
        return 1;
    std::unique_ptr<QObject> sample;
    Markdown renderer;
    QTimer smokeCheck;
    if (scratch) {
        QQmlComponent component(&engine);
        component.setData("import QtQuick; TextEdit { width: 400 }", {});
        sample.reset(component.create());
        if (!sample) return 6;
        auto *view = sample->property("textDocument").value<QQuickTextDocument *>();
        renderer.render(view, QStringLiteral("$x^2$\n\n```mermaid\nflowchart TD\n"
                                             "A[开始] --> B{通过?}\nB -- 否 --> A\nB -- 是 --> C([结束])\n```\n\n"
                                             "```mermaid\nsequenceDiagram\n用户->>服务: 查询\n服务-->>用户: 完成\n```"), false);
        QObject::connect(&smokeCheck, &QTimer::timeout, &app, [&, view] {
            if (!controller.busy() && view->textDocument()->toPlainText().count(QChar::ObjectReplacementCharacter) == 3)
                app.exit(controller.error().isEmpty() ? 0 : 3);
        });
        smokeCheck.start(100);
        QTimer::singleShot(15000, &app, [&] { app.exit(4); });
    }
    controller.open();
    return app.exec();
}

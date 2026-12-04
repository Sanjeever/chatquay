#pragma once
#include <QQuickTextDocument>
#include <QtQml/qqmlregistration.h>
#include <functional>
#include <memory>
class Markdown : public QObject {
    Q_OBJECT
    QML_ELEMENT
public:
    Q_INVOKABLE void render(QQuickTextDocument *view, const QString &source, bool dark,
                            qreal width = 700, qreal dpr = 1, bool live = false);
    Q_INVOKABLE void appendLive(QQuickTextDocument *view, const QString &source);
    Q_INVOKABLE void pause();
    Q_INVOKABLE QString codeAt(QQuickTextDocument *view, int position) const;
    Q_INVOKABLE bool isCodePosition(QQuickTextDocument *view, int position) const;
    Q_INVOKABLE QString renderedSourceAt(QQuickTextDocument *view, int position) const;
signals:
    void formatted();
    void layoutReady();
private:
    quint64 revision = 0;
    std::shared_ptr<int> ticket;
    bool working = false;
    std::function<void()> pending;
};

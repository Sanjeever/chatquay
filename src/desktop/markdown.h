#pragma once
#include <QQuickTextDocument>
#include <QtQml/qqmlregistration.h>
class Markdown : public QObject {
    Q_OBJECT
    QML_ELEMENT
public:
    Q_INVOKABLE void render(QQuickTextDocument *view, const QString &source, bool dark);
    Q_INVOKABLE QString codeAt(QQuickTextDocument *view, int position) const;
    Q_INVOKABLE bool isCodePosition(QQuickTextDocument *view, int position) const;
};

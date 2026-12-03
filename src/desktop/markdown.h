#pragma once
#include <QQuickTextDocument>
#include <QtQml/qqmlregistration.h>
class Markdown : public QObject {
    Q_OBJECT
    QML_ELEMENT
public:
    Q_INVOKABLE void render(QQuickTextDocument *view, const QString &source, bool dark);
};

#pragma once

#include <QObject>
#include <QtQml/qqmlregistration.h>

class DesktopStyle : public QObject {
    Q_OBJECT
    QML_ELEMENT
    QML_SINGLETON
public:
    static void apply();
    Q_INVOKABLE bool animationsEnabled() const;
};

#pragma once

#include <QObject>
#include <QtQml/qqmlregistration.h>

class DesktopStyle : public QObject {
    Q_OBJECT
    QML_ELEMENT
    QML_SINGLETON
    Q_PROPERTY(bool animationsEnabled READ animationsEnabled NOTIFY animationsEnabledChanged)
public:
    explicit DesktopStyle(QObject *parent = nullptr);
    static void apply();
    bool animationsEnabled() const { return m_animationsEnabled; }
    Q_INVOKABLE void setReduceMotion(bool reduce);
signals:
    void animationsEnabledChanged();
private:
    void refreshMotion();
    bool m_reduceMotion = false;
    bool m_animationsEnabled = true;
};

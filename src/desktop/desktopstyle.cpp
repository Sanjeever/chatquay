#include "desktopstyle.h"
#include <QFontDatabase>
#include <QGuiApplication>
#include <QQuickStyle>
#ifdef Q_OS_WIN
#include <qt_windows.h>
#elif defined(Q_OS_MACOS)
#import <AppKit/NSAccessibility.h>
#import <AppKit/NSWorkspace.h>
#endif

void DesktopStyle::apply() {
    QFontDatabase::addApplicationFont(":/qt/qml/ChatQuay/fonts/Geist.ttf");
    QFontDatabase::addApplicationFont(":/qt/qml/ChatQuay/fonts/GeistMono.ttf");
#ifdef Q_OS_WIN
    QFontDatabase::setApplicationFallbackFontFamilies(QChar::Script_Han,
        {QStringLiteral("Microsoft YaHei UI"), QStringLiteral("Microsoft YaHei")});
    QQuickStyle::setStyle("FluentWinUI3");
#elif defined(Q_OS_MACOS)
    QFontDatabase::addApplicationFallbackFontFamily(QChar::Script_Han, QStringLiteral("PingFang SC"));
    QQuickStyle::setStyle("macOS");
#endif
}

static bool systemAnimationsEnabled() {
#ifdef Q_OS_WIN
    BOOL enabled = FALSE;
    return SystemParametersInfoW(SPI_GETCLIENTAREAANIMATION, 0, &enabled, 0) && enabled;
#elif defined(Q_OS_MACOS)
    return !NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion;
#else
    return true;
#endif
}

DesktopStyle::DesktopStyle(QObject *parent) : QObject(parent), m_animationsEnabled(systemAnimationsEnabled()) {
    connect(qGuiApp, &QGuiApplication::applicationStateChanged, this, [this](Qt::ApplicationState state) {
        if (state == Qt::ApplicationActive)
            refreshMotion();
    });
}

void DesktopStyle::setReduceMotion(bool reduce) {
    if (m_reduceMotion == reduce)
        return;
    m_reduceMotion = reduce;
    refreshMotion();
}

void DesktopStyle::refreshMotion() {
    const bool enabled = !m_reduceMotion && systemAnimationsEnabled();
    if (m_animationsEnabled == enabled)
        return;
    m_animationsEnabled = enabled;
    emit animationsEnabledChanged();
}

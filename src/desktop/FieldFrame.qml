import QtQuick

Rectangle {
    required property bool focused
    required property bool hovered
    property bool keyboardFocus
    implicitWidth: 160
    implicitHeight: 36
    radius: Theme.controlRadius
    color: Theme.elevated
    border.width: focused ? 2 : 1
    border.color: keyboardFocus ? Theme.accent : focused ? Theme.strongLine : hovered ? Theme.hoverLine : Theme.controlLine
    Behavior on border.color {
        enabled: DesktopStyle.animationsEnabled
        ColorAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
    }
}

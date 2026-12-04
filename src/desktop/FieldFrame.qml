import QtQuick

Rectangle {
    required property bool focused
    required property bool hovered
    implicitWidth: 160
    implicitHeight: 36
    radius: 6
    color: Theme.canvas
    border.width: focused ? 2 : 1
    border.color: focused ? Theme.ink : hovered ? Theme.strongLine : Theme.line
}

import QtQuick

Rectangle {
    radius: 10
    color: Theme.surface
    border.color: Theme.line
    Rectangle {
        x: -1
        y: 2
        z: -1
        width: parent.width + 2
        height: parent.height + 1
        radius: parent.radius + 1
        color: Theme.dark ? "#34000000" : "#140f241b"
    }
}

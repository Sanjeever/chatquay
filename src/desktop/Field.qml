import QtQuick
import QtQuick.Controls.Fusion

TextField {
    id: control
    implicitHeight: 36
    leftPadding: 11
    rightPadding: 11
    font.pixelSize: 14
    color: Theme.ink
    placeholderTextColor: Theme.muted
    selectByMouse: true
    background: Rectangle {
        radius: 7
        color: Theme.surface
        border.color: control.activeFocus ? Theme.accent : Theme.line
    }
}

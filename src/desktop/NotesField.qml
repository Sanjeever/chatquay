import QtQuick
import QtQuick.Controls.Fusion

TextArea {
    id: control
    padding: 10
    implicitHeight: Math.max(62, contentHeight + 20)
    font.pixelSize: 14
    color: Theme.ink
    placeholderTextColor: Theme.muted
    wrapMode: TextEdit.Wrap
    selectByMouse: true
    background: Rectangle {
        radius: 7
        color: Theme.surface
        border.color: control.activeFocus ? Theme.accent : Theme.line
    }
}

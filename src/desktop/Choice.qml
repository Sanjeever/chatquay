import QtQuick
import QtQuick.Controls.Fusion

ComboBox {
    id: control
    implicitHeight: 36
    leftPadding: 11
    rightPadding: 30
    font.pixelSize: 14
    indicator: Glyph {
        x: control.width - width - 10
        y: (control.height - height) / 2
        name: "chevron"
        width: 15
        height: 15
        ink: Theme.muted
    }
    background: Rectangle {
        radius: 7
        color: Theme.surface
        border.color: control.activeFocus ? Theme.accent : Theme.line
    }
}

import QtQuick
import QtQuick.Controls.Basic

MenuItem {
    id: row
    property string glyph
    implicitHeight: Theme.rowHeight
    horizontalPadding: 8
    verticalPadding: 4
    spacing: 8
    palette.windowText: enabled ? Theme.ink : Theme.muted
    icon.source: glyph ? Qt.resolvedUrl("icons/" + glyph + ".svg") : ""
    icon.width: 16
    icon.height: 16
    background: Rectangle {
        radius: Theme.controlRadius
        color: row.down ? Theme.pressed : row.highlighted || row.hovered ? Theme.hover : "transparent"
        border.width: row.visualFocus ? 2 : 0
        border.color: Theme.accent
    }
}

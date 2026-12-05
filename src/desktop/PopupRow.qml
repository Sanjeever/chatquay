import QtQuick
import QtQuick.Controls.Basic

MenuItem {
    id: row
    property string glyph
    property bool destructive: false
    readonly property color tone: !enabled ? Theme.muted : destructive ? Theme.danger : Theme.ink
    implicitHeight: Theme.rowHeight
    horizontalPadding: 8
    verticalPadding: 4
    spacing: 8
    palette.windowText: tone
    icon.source: glyph ? Qt.resolvedUrl("icons/" + glyph + ".svg") : ""
    icon.width: 16
    icon.height: 16
    icon.color: tone
    background: Rectangle {
        radius: Theme.controlRadius
        color: row.destructive
             ? (row.down || row.highlighted || row.hovered ? Theme.dangerSubtle : "transparent")
             : (row.down ? Theme.pressed : row.highlighted || row.hovered ? Theme.hover : "transparent")
        border.width: row.visualFocus ? 2 : 0
        border.color: Theme.accent
        Behavior on color {
            enabled: DesktopStyle.animationsEnabled
            ColorAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
        }
    }
}

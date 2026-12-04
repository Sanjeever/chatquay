import QtQuick
import QtQuick.Controls.Basic

ItemDelegate {
    id: row
    implicitHeight: Math.max(Theme.rowHeight, implicitContentHeight + topPadding + bottomPadding)
    horizontalPadding: 10
    verticalPadding: 6
    font.family: Theme.sans
    font.pixelSize: 13
    font.weight: highlighted ? Font.DemiBold : Font.Normal
    palette.text: Theme.ink
    palette.highlightedText: Theme.ink
    background: Rectangle {
        radius: Theme.controlRadius
        color: row.down || row.highlighted ? Theme.pressed : row.hovered ? Theme.hover : "transparent"
        border.width: row.visualFocus ? 2 : 0
        border.color: Theme.accent
    }
}

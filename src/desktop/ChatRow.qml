import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

ItemDelegate {
    id: row
    implicitHeight: Math.max(Theme.rowHeight, implicitContentHeight + topPadding + bottomPadding)
    horizontalPadding: 10
    verticalPadding: 6
    spacing: 8
    font.family: Theme.sans
    font.pixelSize: 13
    font.weight: highlighted ? Font.Medium : Font.Normal
    palette.text: enabled ? Theme.ink : Theme.muted
    palette.highlightedText: Theme.ink
    contentItem: RowLayout {
        spacing: row.spacing
        Image {
            visible: row.icon.source.toString().length > 0
            source: row.icon.source
            Layout.preferredWidth: 16
            Layout.preferredHeight: 16
            Layout.alignment: Qt.AlignVCenter
            sourceSize.width: 32
            sourceSize.height: 32
            fillMode: Image.PreserveAspectFit
            opacity: row.enabled ? 1 : 0.55
        }
        Text {
            Layout.fillWidth: true
            Layout.minimumWidth: 0
            Layout.alignment: Qt.AlignVCenter
            text: row.text
            textFormat: Text.PlainText
            font: row.font
            color: row.enabled ? Theme.ink : Theme.muted
            elide: Text.ElideRight
            verticalAlignment: Text.AlignVCenter
        }
    }
    background: Rectangle {
        radius: Theme.controlRadius
        color: row.down || row.highlighted ? Theme.pressed : row.hovered ? Theme.hover : "transparent"
        border.width: row.visualFocus ? 2 : 0
        border.color: Theme.accent
        Behavior on color {
            enabled: DesktopStyle.animationsEnabled
            ColorAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
        }
    }
}

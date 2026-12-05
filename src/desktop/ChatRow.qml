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
        color: row.down ? Theme.pressed : row.highlighted ? Theme.selected : "transparent"
        border.width: row.visualFocus ? 2 : 0
        border.color: Theme.accent
        Rectangle {
            anchors.fill: parent
            anchors.margins: parent.border.width
            radius: Math.max(0, parent.radius - parent.border.width)
            color: Theme.hover
            opacity: row.hovered && !row.highlighted && !row.down ? 1 : 0
            Behavior on opacity {
                enabled: DesktopStyle.animationsEnabled
                NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
            }
        }
    }
}

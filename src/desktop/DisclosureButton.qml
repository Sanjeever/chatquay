import QtQuick
import QtQuick.Controls.Basic

AbstractButton {
    id: control
    checkable: true
    implicitWidth: implicitContentWidth + leftPadding + rightPadding
    implicitHeight: 28
    horizontalPadding: 8
    verticalPadding: 4
    spacing: 6
    font.family: Theme.sans
    font.pixelSize: 13
    font.weight: Font.Medium
    Accessible.role: Accessible.Button
    Accessible.name: text

    contentItem: Row {
        spacing: control.spacing
        Image {
            anchors.verticalCenter: parent.verticalCenter
            width: 14
            height: 14
            source: Theme.dark ? "icons/chevron-light.svg" : "icons/chevron.svg"
            opacity: control.hovered || control.checked ? 0.95 : 0.7
            rotation: control.checked ? 0 : -90
            Behavior on rotation {
                enabled: DesktopStyle.animationsEnabled
                NumberAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
            }
            Behavior on opacity {
                enabled: DesktopStyle.animationsEnabled
                NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
            }
        }
        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: control.text
            textFormat: Text.PlainText
            font: control.font
            color: control.checked || control.hovered ? Theme.ink : Theme.muted
            Behavior on color {
                enabled: DesktopStyle.animationsEnabled
                ColorAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
            }
        }
    }

    background: Rectangle {
        radius: Theme.controlRadius
        color: control.down ? Theme.pressed : control.hovered ? Theme.hover : "transparent"
        border.width: control.visualFocus ? 2 : 0
        border.color: Theme.accent
        Behavior on color {
            enabled: DesktopStyle.animationsEnabled
            ColorAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
        }
    }
}

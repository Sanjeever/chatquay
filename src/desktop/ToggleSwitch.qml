import QtQuick
import QtQuick.Controls.Basic

AbstractButton {
    id: control
    checkable: true
    padding: 0
    spacing: 10
    implicitHeight: Math.max(28, implicitContentHeight)
    implicitWidth: implicitContentWidth
    font.family: Theme.sans
    font.pixelSize: 14
    Accessible.role: Accessible.CheckBox
    Accessible.name: text
    Accessible.checked: checked

    contentItem: Row {
        spacing: control.spacing
        Item {
            width: 36
            height: 20
            anchors.verticalCenter: parent.verticalCenter

            Rectangle {
                anchors.fill: parent
                anchors.margins: -3
                radius: height / 2
                visible: control.visualFocus
                color: "transparent"
                border.width: 2
                border.color: Theme.accent
            }

            Rectangle {
                id: track
                anchors.fill: parent
                radius: height / 2
                color: control.checked ? Theme.ink
                     : control.hovered ? Theme.pressed : Theme.hover
                border.width: 1
                border.color: control.checked ? Theme.ink
                            : control.hovered ? Theme.hoverLine : Theme.controlLine
                Behavior on color {
                    enabled: DesktopStyle.animationsEnabled
                    ColorAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
                }
                Behavior on border.color {
                    enabled: DesktopStyle.animationsEnabled
                    ColorAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
                }

                Rectangle {
                    id: thumb
                    width: 14
                    height: 14
                    radius: 7
                    y: 3
                    x: control.checked ? track.width - width - 3 : 3
                    color: control.checked ? Theme.canvas : (Theme.dark ? Theme.ink : "#ffffff")
                    border.width: control.checked ? 0 : 1
                    border.color: Theme.dark ? "transparent" : Theme.controlLine
                    Behavior on x {
                        enabled: DesktopStyle.animationsEnabled
                        NumberAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
                    }
                }
            }
        }
        Text {
            anchors.verticalCenter: parent.verticalCenter
            text: control.text
            textFormat: Text.PlainText
            font: control.font
            color: control.enabled ? Theme.ink : Theme.muted
        }
    }
    background: null
}

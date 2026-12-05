import QtQuick
import QtQuick.Controls.Basic

ScrollBar {
    id: bar
    policy: ScrollBar.AsNeeded
    implicitWidth: 10
    implicitHeight: 10
    padding: 2
    minimumSize: 0.08
    background: Item {}
    contentItem: Rectangle {
        implicitWidth: 6
        implicitHeight: 6
        radius: 3
        color: bar.pressed ? Theme.strongLine
             : bar.hovered ? Theme.muted : Theme.hoverLine
        opacity: bar.pressed ? 0.9 : bar.hovered || bar.active ? 0.68 : 0.36
        Behavior on opacity {
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
        }
        Behavior on color {
            enabled: DesktopStyle.animationsEnabled
            ColorAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
        }
    }
}

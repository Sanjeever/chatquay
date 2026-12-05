import QtQuick

Item {
    id: indicator
    property bool running: true
    property color color: Theme.ink
    implicitWidth: 14
    implicitHeight: 14

    Rectangle {
        id: halo
        anchors.centerIn: parent
        width: 12
        height: 12
        radius: 6
        color: indicator.color
        opacity: indicator.running && !DesktopStyle.animationsEnabled ? 0.22 : 0
        scale: 0.75

        ParallelAnimation {
            running: indicator.visible && indicator.running && DesktopStyle.animationsEnabled
            loops: Animation.Infinite
            SequentialAnimation {
                NumberAnimation { target: halo; property: "scale"; from: 0.65; to: 1.25; duration: 900; easing.type: Easing.OutCubic }
                PauseAnimation { duration: 250 }
            }
            SequentialAnimation {
                NumberAnimation { target: halo; property: "opacity"; from: 0.38; to: 0.0; duration: 900; easing.type: Easing.OutCubic }
                PauseAnimation { duration: 250 }
            }
        }
    }

    Rectangle {
        id: core
        anchors.centerIn: parent
        width: 6
        height: 6
        radius: 3
        color: indicator.color
        opacity: 0.9

        SequentialAnimation on opacity {
            running: indicator.visible && indicator.running && DesktopStyle.animationsEnabled
            loops: Animation.Infinite
            NumberAnimation { to: 0.45; duration: 575; easing.type: Easing.InOutSine }
            NumberAnimation { to: 0.95; duration: 575; easing.type: Easing.InOutSine }
        }
    }
}

import QtQuick

Transition {
    id: motion
    property int duration: Theme.popupExitDuration
    enabled: DesktopStyle.animationsEnabled()
    NumberAnimation {
        property: "opacity"
        to: 0
        duration: motion.duration
        easing.type: Theme.exitEasing
    }
}

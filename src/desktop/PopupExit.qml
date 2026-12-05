import QtQuick

Transition {
    id: motion
    property int duration: Theme.popupExitDuration
    property real endScale: 0.98
    enabled: DesktopStyle.animationsEnabled
    NumberAnimation {
        property: "opacity"
        to: 0
        duration: motion.duration
        easing.type: Easing.OutQuad
    }
    NumberAnimation {
        property: "scale"
        to: motion.endScale
        duration: motion.duration
        easing.type: Easing.BezierSpline
        easing.bezierCurve: Theme.panelExitCurve
    }
}

import QtQuick

Transition {
    id: motion
    property int duration: Theme.popupEnterDuration
    property real startScale: 0.96
    enabled: DesktopStyle.animationsEnabled
    NumberAnimation {
        property: "opacity"
        from: 0
        to: 1
        duration: motion.duration
        easing.type: Easing.OutQuad
    }
    NumberAnimation {
        property: "scale"
        from: motion.startScale
        to: 1
        duration: motion.duration
        easing.type: Easing.BezierSpline
        easing.bezierCurve: Theme.panelEnterCurve
    }
}

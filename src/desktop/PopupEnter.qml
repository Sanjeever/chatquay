import QtQuick

Transition {
    id: motion
    property int duration: Theme.popupEnterDuration
    property real startScale: 0.98
    enabled: DesktopStyle.animationsEnabled
    NumberAnimation {
        property: "opacity"
        from: 0
        to: 1
        duration: motion.duration
        easing.type: Easing.BezierSpline
        easing.bezierCurve: Theme.panelEnterCurve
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

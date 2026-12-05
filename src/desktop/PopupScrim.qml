import QtQuick

Rectangle {
    id: scrim
    property int enterDuration: Theme.dialogEnterDuration
    property int exitDuration: Theme.dialogExitDuration
    color: Theme.modalScrim
    Behavior on opacity {
        id: fade
        enabled: DesktopStyle.animationsEnabled
        NumberAnimation {
            duration: fade.targetValue > 0 ? scrim.enterDuration : scrim.exitDuration
            easing.type: Easing.BezierSpline
            easing.bezierCurve: fade.targetValue > 0 ? Theme.panelEnterCurve : Theme.panelExitCurve
        }
    }
}

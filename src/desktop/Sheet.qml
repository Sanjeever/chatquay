import QtQuick
import QtQuick.Controls.Basic

Dialog {
    id: sheet
    property alias actions: buttons
    modal: true
    focus: true
    popupType: Popup.Item
    padding: 22
    topPadding: 16
    spacing: 0
    font.family: Theme.sans
    font.pixelSize: 14
    palette.windowText: Theme.ink
    palette.text: Theme.ink
    background: Rectangle {
        radius: Theme.floatingRadius
        color: Theme.surface
        border.color: Theme.controlLine
    }
    header: Label {
        text: sheet.title
        textFormat: Text.PlainText
        wrapMode: Text.Wrap
        leftPadding: sheet.leftPadding
        rightPadding: sheet.rightPadding
        topPadding: 20
        font.pixelSize: 19
        font.weight: Font.DemiBold
        color: Theme.ink
    }
    footer: DialogActions {
        id: buttons
        leftPadding: sheet.leftPadding
        rightPadding: sheet.rightPadding
        bottomPadding: 18
    }
    Overlay.modal: Rectangle {
        color: Theme.modalScrim
        Behavior on opacity {
            id: scrimMotion
            enabled: DesktopStyle.animationsEnabled()
            NumberAnimation {
                duration: scrimMotion.targetValue > 0 ? Theme.dialogEnterDuration : Theme.dialogExitDuration
                easing.type: Easing.OutCubic
            }
        }
    }
    enter: Transition {
        enabled: DesktopStyle.animationsEnabled()
        NumberAnimation {
            property: "opacity"; from: 0; to: 1
            duration: Theme.dialogEnterDuration; easing.type: Easing.OutCubic
        }
        NumberAnimation {
            property: "scale"; from: 0.985; to: 1
            duration: Theme.dialogEnterDuration; easing.type: Easing.OutCubic
        }
    }
    exit: Transition {
        enabled: DesktopStyle.animationsEnabled()
        NumberAnimation {
            property: "opacity"; to: 0
            duration: Theme.dialogExitDuration; easing.type: Easing.OutCubic
        }
    }
}

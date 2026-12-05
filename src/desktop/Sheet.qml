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
    background: PopupSurface {}
    header: Label {
        text: sheet.title
        textFormat: Text.PlainText
        wrapMode: Text.Wrap
        leftPadding: sheet.leftPadding
        rightPadding: sheet.rightPadding
        topPadding: 20
        font.pixelSize: 18
        font.weight: Font.DemiBold
        font.letterSpacing: -0.3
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
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation {
                duration: scrimMotion.targetValue > 0 ? Theme.dialogEnterDuration : Theme.dialogExitDuration
                easing.type: scrimMotion.targetValue > 0 ? Theme.enterEasing : Theme.exitEasing
            }
        }
    }
    enter: PopupEnter { duration: Theme.dialogEnterDuration; startScale: 0.985 }
    exit: PopupExit { duration: Theme.dialogExitDuration }
}

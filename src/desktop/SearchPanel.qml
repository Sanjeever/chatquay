import QtQuick
import QtQuick.Controls.Basic

Popup {
    id: panel
    required property Item searchField
    popupType: Popup.Item
    modal: true
    focus: true
    padding: 8
    margins: 8
    font.family: Theme.sans
    palette.windowText: Theme.ink
    palette.text: Theme.ink
    closePolicy: Popup.CloseOnEscape | Popup.CloseOnPressOutside
    onVisibleChanged: if (visible) searchField.forceActiveFocus(Qt.PopupFocusReason)
    transformOrigin: Item.Top
    background: Rectangle {
        radius: Theme.floatingRadius
        color: Theme.surface
        border.color: Theme.controlLine
        Rectangle {
            anchors.fill: parent
            anchors.margins: -1
            z: -1
            radius: parent.radius + 1
            color: "transparent"
            border.color: Theme.surfaceShadow
        }
    }
    Overlay.modal: Rectangle {
        color: Theme.modalScrim
        Behavior on opacity {
            id: scrimMotion
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation {
                duration: scrimMotion.targetValue > 0 ? Theme.popupEnterDuration : Theme.popupExitDuration
                easing.type: scrimMotion.targetValue > 0 ? Theme.enterEasing : Theme.exitEasing
            }
        }
    }
    enter: PopupEnter { startScale: 0.985 }
    exit: PopupExit {}
}

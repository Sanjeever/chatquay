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
    background: PopupSurface { raised: true }
    Overlay.modal: PopupScrim {
        enterDuration: Theme.popupEnterDuration
        exitDuration: Theme.popupExitDuration
    }
    enter: PopupEnter { startScale: 0.99 }
    exit: PopupExit { endScale: 0.995 }
}

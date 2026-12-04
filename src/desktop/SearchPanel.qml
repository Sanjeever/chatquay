import QtQuick
import QtQuick.Controls.Basic

Popup {
    id: panel
    required property Item searchField
    property real offset: 0
    property Translate slide: Translate { y: panel.offset }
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
    contentItem.transform: [slide]
    background: Rectangle {
        transform: [panel.slide]
        radius: 10
        color: Theme.surface
        border.color: Theme.line
    }
    enter: Transition {
        enabled: DesktopStyle.animationsEnabled()
        NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 110 }
        NumberAnimation { target: panel; property: "offset"; from: 4; to: 0; duration: 110; easing.type: Easing.OutCubic }
    }
}

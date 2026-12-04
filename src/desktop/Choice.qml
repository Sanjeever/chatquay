import QtQuick
import QtQuick.Controls.Fusion

ComboBox {
    id: control
    property real minimumPopupWidth: 0
    implicitHeight: 36
    leftPadding: 11
    rightPadding: 30
    font.pixelSize: 14
    hoverEnabled: true
    contentItem: Text {
        text: control.displayText
        textFormat: Text.PlainText
        color: control.enabled ? Theme.ink : Theme.muted
        font: control.font
        elide: Text.ElideRight
        verticalAlignment: Text.AlignVCenter
    }
    indicator: Glyph {
        x: control.width - width - 10
        y: (control.height - height) / 2
        name: "chevron"
        width: 15
        height: 15
        ink: Theme.muted
        rotation: control.popup.visible ? 180 : 0
    }
    background: Rectangle {
        radius: 7
        color: Theme.surface
        border.color: control.visualFocus || control.popup.visible ? Theme.accent : control.hovered ? Theme.muted : Theme.line
    }
    delegate: PopupRow {
        required property int index
        width: control.popup.availableWidth
        text: control.textAt(index)
        current: index === control.currentIndex
        highlighted: index === control.highlightedIndex
    }
    popup: Popup {
        y: control.height + 4
        width: Math.max(control.width, control.minimumPopupWidth)
        height: Math.min(list.contentHeight + 2 * padding, 300, (control.Window.window?.height ?? 300) - 12)
        margins: 6
        padding: 5
        popupType: Popup.Item
        background: PopupSurface {}
        contentItem: ListView {
            id: list
            clip: true
            model: control.delegateModel
            currentIndex: control.highlightedIndex
            highlightMoveDuration: 0
            boundsBehavior: Flickable.StopAtBounds
            ScrollIndicator.vertical: ScrollIndicator {}
        }
        onOpened: list.positionViewAtIndex(control.currentIndex, ListView.Contain)
    }
}

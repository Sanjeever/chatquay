import QtQuick
import QtQuick.Controls.Basic

ComboBox {
    id: choice
    font.family: Theme.sans
    font.pixelSize: 14
    padding: 0
    rightPadding: 30
    indicator: Image {
        x: choice.width - width - 10
        y: (choice.height - height) / 2
        width: 16
        height: 16
        source: Theme.dark ? "icons/chevron-light.svg" : "icons/chevron.svg"
    }
    background: FieldFrame { focused: choice.activeFocus; hovered: choice.hovered; keyboardFocus: choice.visualFocus }
    contentItem: Field {
        background: null
        enabled: choice.editable
        autoScroll: choice.editable
        readOnly: !choice.editable || choice.down
        text: choice.editable ? choice.editText : choice.displayText
        inputMethodHints: choice.inputMethodHints
        validator: choice.validator
    }
    delegate: ChatRow {
        required property int index
        width: ListView.view.width
        text: choice.textAt(index)
        highlighted: enabled && choice.highlightedIndex === index
    }
    popup: Popup {
        y: choice.height + 4
        width: choice.width
        margins: 8
        padding: 4
        height: Math.min(280, implicitContentHeight + topPadding + bottomPadding)
        background: Rectangle { radius: Theme.menuRadius; color: Theme.surface; border.color: Theme.controlLine }
        contentItem: ListView {
            implicitHeight: contentHeight
            clip: true
            model: choice.delegateModel
            currentIndex: choice.highlightedIndex
            highlightMoveDuration: 0
            boundsBehavior: Flickable.StopAtBounds
            ScrollBar.vertical: ScrollBar {}
        }
    }
}

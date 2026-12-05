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
        rotation: choice.popup.visible ? 180 : 0
        Behavior on rotation {
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation { duration: Theme.popupEnterDuration; easing.type: Theme.enterEasing }
        }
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
        height: Theme.rowHeight
        text: choice.textAt(index)
        highlighted: enabled && choice.highlightedIndex === index
    }
    popup: ChoicePopup { trigger: choice }
}

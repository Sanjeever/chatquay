import QtQuick
import QtQuick.Controls

ComboBox {
    id: choice
    delegate: ItemDelegate {
        required property int index
        width: ListView.view.width
        text: choice.textAt(index)
        topPadding: 6
        highlighted: enabled && choice.highlightedIndex === index
        hoverEnabled: !down
    }
}

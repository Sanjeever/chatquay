import QtQuick
import QtQuick.Controls.Basic

TextArea {
    id: field
    padding: 10
    font.family: Theme.sans
    font.pixelSize: 14
    color: Theme.ink
    placeholderTextColor: Theme.placeholder
    background: FieldFrame {
        focused: field.activeFocus
        hovered: field.hovered
        keyboardFocus: focused && (field.focusReason === Qt.TabFocusReason || field.focusReason === Qt.BacktabFocusReason)
    }
    implicitHeight: Math.max(68, contentHeight + topPadding + bottomPadding)
    wrapMode: TextEdit.Wrap
    selectByMouse: true
}

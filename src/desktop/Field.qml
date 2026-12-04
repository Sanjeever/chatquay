import QtQuick.Controls.Basic

TextField {
    id: field
    leftPadding: 10
    rightPadding: 10
    font.family: Theme.sans
    font.pixelSize: 14
    color: Theme.ink
    placeholderTextColor: Theme.muted
    selectByMouse: true
    background: FieldFrame { focused: field.activeFocus; hovered: field.hovered }
}

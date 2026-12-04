import QtQuick
import QtQuick.Controls.Basic

DialogButtonBox {
    id: actions
    property string acceptText: ""
    property alias acceptButton: accept
    property alias cancelButton: cancel
    alignment: Qt.AlignRight
    buttonLayout: DialogButtonBox.MacLayout
    spacing: 8
    padding: 0
    background: null

    ChatButton {
        id: cancel
        text: actions.acceptText ? qsTr("Cancel") : qsTr("Close")
        framed: true
        DialogButtonBox.buttonRole: DialogButtonBox.RejectRole
    }
    ChatButton {
        id: accept
        visible: !!actions.acceptText
        text: actions.acceptText
        primary: true
        DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
    }
}

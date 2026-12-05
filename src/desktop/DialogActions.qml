import QtQuick
import QtQuick.Controls.Basic

DialogButtonBox {
    id: actions
    property string acceptText: ""
    property alias acceptButton: accept
    property alias cancelButton: cancel
    alignment: Qt.AlignRight
    buttonLayout: DialogButtonBox.MacLayout
    spacing: accept.visible ? 8 : 0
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
        implicitWidth: visible ? (text ? implicitContentWidth + leftPadding + rightPadding : implicitHeight) : 0
        text: actions.acceptText
        primary: true
        DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
    }
}

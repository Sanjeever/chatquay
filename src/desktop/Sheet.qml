import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Dialog {
    id: sheet
    modal: true
    focus: true
    padding: 22
    topPadding: 16
    bottomPadding: 20
    standardButtons: Dialog.NoButton
    enter: Transition { NumberAnimation { property: "opacity"; from: 0; to: 1; duration: 90 } }
    Overlay.modal: Rectangle { color: Theme.dark ? "#99080e10" : "#59202d28" }
    background: Rectangle { radius: 16; color: Theme.canvas; border.color: Theme.line }
    header: Item {
        implicitHeight: 62
        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 22
            anchors.rightMargin: 16
            Label { text: sheet.title; font.pixelSize: 21; font.weight: Font.DemiBold; color: Theme.ink; Layout.fillWidth: true }
            WorkspaceButton { glyph: "close"; hint: qsTr("Close"); onClicked: sheet.reject() }
        }
        Rectangle { width: parent.width; height: 1; anchors.bottom: parent.bottom; color: Theme.line }
    }
}

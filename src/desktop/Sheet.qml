import QtQuick
import QtQuick.Controls

Dialog {
    id: sheet
    modal: true
    focus: true
    padding: 20
    standardButtons: Dialog.Close
    // Qt 6.8 Fluent draws the dialog surface with a shader unavailable on the software renderer.
    property Item softwareSurface: Rectangle {
        parent: sheet.background
        visible: Qt.platform.os === "windows" && GraphicsInfo.api === GraphicsInfo.Software
        z: -1
        x: -sheet.leftInset
        y: -sheet.topInset
        width: sheet.width
        height: sheet.height
        radius: 8
        color: Theme.surface
        border.color: Theme.line
    }
}

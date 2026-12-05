import QtQuick

Rectangle {
    id: badge
    property string text: ""
    visible: text.length > 0
    implicitWidth: label.implicitWidth + 10
    implicitHeight: 20
    radius: 4
    color: Theme.subtleFill
    border.width: 1
    border.color: Theme.line

    Text {
        id: label
        anchors.centerIn: parent
        text: badge.text
        textFormat: Text.PlainText
        font.family: Theme.mono
        font.pixelSize: 11
        color: Theme.muted
    }
}

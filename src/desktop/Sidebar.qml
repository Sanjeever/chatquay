import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Rectangle {
    id: rail
    property string currentId
    signal createRequested()
    signal selectRequested(string chatId)
    signal settingsRequested()
    color: Theme.sidebar

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 14
        spacing: 0
        RowLayout {
            Layout.leftMargin: 4
            Layout.topMargin: 9
            Layout.bottomMargin: 28
            spacing: 10
            Rectangle {
                implicitWidth: 33
                implicitHeight: 33
                radius: 10
                color: Theme.accent
                Glyph { anchors.centerIn: parent; width: 23; height: 23; name: "brand"; ink: Theme.onAccent }
            }
            Text { text: "ChatQuay"; color: Theme.ink; font.pixelSize: 21; font.weight: Font.DemiBold; font.letterSpacing: -0.8 }
        }
        WorkspaceButton {
            Layout.fillWidth: true
            implicitHeight: 38
            alignLeft: true
            framed: true
            glyph: "compose"
            text: qsTr("New conversation")
            hint: Qt.platform.os === "osx" ? "⌘N" : "Ctrl+N"
            enabled: !backend.busy
            onClicked: rail.createRequested()
        }
        Text {
            Layout.topMargin: 28
            Layout.leftMargin: 10
            Layout.bottomMargin: 9
            text: qsTr("Conversations")
            font.pixelSize: 12
            font.weight: Font.DemiBold
            color: Theme.muted
        }
        ListView {
            id: history
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            spacing: 3
            reuseItems: true
            model: backend.chats
            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
            delegate: AbstractButton {
                id: entry
                required property var modelData
                readonly property bool current: modelData.id === rail.currentId
                width: history.width
                height: 36
                hoverEnabled: true
                enabled: !backend.busy
                text: modelData.title || qsTr("New conversation")
                onClicked: if (!current) rail.selectRequested(modelData.id)
                background: Rectangle {
                    radius: 7
                    color: entry.current ? Theme.selected : entry.hovered ? Theme.hover : "transparent"
                    border.width: entry.visualFocus ? 2 : 0
                    border.color: Theme.accent
                }
                contentItem: RowLayout {
                    spacing: 9
                    Glyph { Layout.leftMargin: 10; name: "chat"; implicitWidth: 15; implicitHeight: 15; ink: entry.current ? Theme.accent : Theme.muted }
                    Text {
                        text: entry.text
                        textFormat: Text.PlainText
                        color: entry.current ? Theme.ink : Theme.muted
                        font.pixelSize: 13
                        font.weight: entry.current ? Font.Medium : Font.Normal
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                        Layout.rightMargin: 8
                    }
                }
            }
        }
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line; Layout.topMargin: 8; Layout.bottomMargin: 8 }
        WorkspaceButton {
            Layout.fillWidth: true
            alignLeft: true
            glyph: "settings"
            text: qsTr("Settings")
            enabled: !backend.busy
            onClicked: rail.settingsRequested()
        }
    }
}

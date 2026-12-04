import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Rectangle {
    id: rail
    property string currentId
    property bool hideCurrent
    signal createRequested()
    signal selectRequested(string chatId)
    signal settingsRequested()
    signal searchRequested()
    signal renameRequested(string chatId, string title)
    signal deleteRequested(string chatId)
    color: Theme.sidebar

    ActionMenu {
        id: actions
        property var chat: ({})
        PopupRow {
            glyph: "pin"
            text: actions.chat.pinned ? qsTr("Unpin") : qsTr("Pin")
            onTriggered: backend.pinChat(actions.chat.id, !actions.chat.pinned)
        }
        PopupRow { glyph: "edit"; text: qsTr("Rename"); onTriggered: rail.renameRequested(actions.chat.id, actions.chat.title) }
        PopupRow {
            glyph: "trash"
            destructive: true
            text: qsTr("Delete conversation")
            enabled: actions.chat.id !== backend.generatingChat
            onTriggered: rail.deleteRequested(actions.chat.id)
        }
    }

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
                color: "#274d43"
                Glyph { anchors.centerIn: parent; width: 24; height: 24; name: "brand"; ink: "#e8eedb" }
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
            enabled: !backend.navigating
            onClicked: rail.createRequested()
        }
        WorkspaceButton {
            Layout.fillWidth: true
            alignLeft: true
            glyph: "search"
            text: qsTr("Search conversations")
            hint: Qt.platform.os === "osx" ? "⌘K" : "Ctrl+K"
            enabled: !backend.navigating
            onClicked: rail.searchRequested()
        }
        Text {
            visible: history.count > 0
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
            model: rail.hideCurrent ? backend.chats.filter(c => c.id !== rail.currentId) : backend.chats
            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
            delegate: AbstractButton {
                id: entry
                required property var modelData
                readonly property bool current: modelData.id === rail.currentId
                width: history.width
                height: 36
                hoverEnabled: true
                enabled: !backend.navigating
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
                    Glyph { Layout.leftMargin: 10; name: entry.modelData.pinned ? "pin" : "chat"; implicitWidth: 15; implicitHeight: 15; ink: entry.current ? Theme.accent : Theme.muted }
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
                    WorkspaceButton {
                        glyph: "more"
                        implicitWidth: 32
                        selected: actions.visible && actions.chat.id === entry.modelData.id
                        hint: qsTr("Conversation actions")
                        onClicked: {
                            actions.chat = entry.modelData
                            actions.openFor(this, true)
                        }
                    }
                    BusyIndicator {
                        visible: entry.modelData.id === backend.generatingChat
                        running: visible
                        implicitWidth: 18
                        implicitHeight: 18
                        Accessible.name: qsTr("Generating…")
                    }
                }
                TapHandler {
                    acceptedButtons: Qt.RightButton
                    onTapped: point => {
                        actions.chat = entry.modelData
                        actions.popup(entry, point.position)
                    }
                }
            }
            footer: WorkspaceButton {
                visible: backend.hasMoreChats
                enabled: !backend.navigating
                text: qsTr("More conversations")
                onClicked: backend.loadMoreChats()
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

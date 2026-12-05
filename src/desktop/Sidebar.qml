import QtQuick
import QtQuick.Controls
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
    signal deleteRequested(string chatId, string title)
    signal toggleThemeRequested()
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
        MenuDivider {}
        PopupRow {
            glyph: "trash"
            destructive: true
            text: qsTr("Delete conversation")
            enabled: actions.chat.id !== backend.generatingChat
            onTriggered: rail.deleteRequested(actions.chat.id, actions.chat.title)
        }
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 0
        Item {
            Layout.fillWidth: true
            Layout.preferredHeight: Theme.headerHeight
            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 14
                anchors.rightMargin: 14
                spacing: 10
                Rectangle {
                    implicitWidth: 28
                    implicitHeight: 28
                    radius: Theme.controlRadius
                    color: "#171717"
                    border.width: Theme.dark ? 1 : 0
                    border.color: Theme.controlLine
                    Image { anchors.centerIn: parent; width: 18; height: 18; source: "icons/brand.svg" }
                }
                Text {
                    text: "ChatQuay"
                    color: Theme.ink
                    font.family: Theme.sans
                    font.pixelSize: 16
                    font.weight: Font.DemiBold
                    font.letterSpacing: -0.4
                }
                Item { Layout.fillWidth: true }
            }
            Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: Theme.line }
        }
        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.leftMargin: 12
            Layout.rightMargin: 12
            Layout.topMargin: 12
            Layout.bottomMargin: 12
            spacing: 0
            RowLayout {
                Layout.fillWidth: true
                Layout.bottomMargin: 10
                spacing: 6
                ChatButton {
                    Layout.fillWidth: true
                    framed: true
                    glyph: "compose"
                    text: qsTr("New conversation")
                    hint: Qt.platform.os === "osx" ? "⌘N" : "Ctrl+N"
                    enabled: !backend.navigating
                    onClicked: rail.createRequested()
                }
                ChatButton {
                    framed: true
                    glyph: "search"
                    hint: qsTr("Search and commands (%1)").arg(Qt.platform.os === "osx" ? "⌘K" : "Ctrl+K")
                    enabled: !backend.navigating
                    onClicked: rail.searchRequested()
                }
            }
            ListView {
                id: history
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                spacing: 2
                reuseItems: true
                model: rail.hideCurrent ? backend.chats.filter(c => c.id !== rail.currentId) : backend.chats
                ScrollBar.vertical: ThinScrollBar {}
                delegate: Column {
                    id: entry
                    required property var modelData
                    required property int index
                    width: history.width
                    Label {
                        visible: entry.index === 0 || !!history.model[entry.index - 1]?.pinned !== !!entry.modelData.pinned
                        text: entry.modelData.pinned ? qsTr("Pinned") : qsTr("Recent")
                        leftPadding: 10
                        topPadding: entry.index === 0 ? 6 : 14
                        bottomPadding: 5
                        color: Theme.muted
                        font.family: Theme.mono
                        font.pixelSize: 11
                        font.capitalization: Font.AllUppercase
                        font.letterSpacing: 0.6
                    }
                    ChatRow {
                        id: conversation
                        objectName: "sidebarConversationRow"
                        width: parent.width
                        topPadding: 6
                        hoverEnabled: !down
                        highlighted: enabled && entry.modelData.id === rail.currentId
                        enabled: !backend.navigating
                        text: entry.modelData.title || qsTr("New conversation")
                        rightPadding: more.width + 8 + (generating.visible ? generating.width + 6 : 0)
                        onClicked: rail.selectRequested(entry.modelData.id)
                        ToolTip.visible: hovered && implicitContentWidth > availableWidth
                        ToolTip.text: text
                        ToolTip.delay: 650
                        TapHandler {
                            acceptedButtons: Qt.RightButton
                            onTapped: point => {
                                actions.chat = entry.modelData
                                actions.popup(conversation, point.position)
                            }
                        }
                        ChatButton {
                            id: more
                            anchors.right: parent.right
                            anchors.rightMargin: 2
                            anchors.verticalCenter: parent.verticalCenter
                            glyph: "more"
                            opacity: conversation.hovered || conversation.highlighted || visualFocus || selected || hovered ? 1 : 0
                            Behavior on opacity {
                                enabled: DesktopStyle.animationsEnabled
                                NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
                            }
                            selected: actions.visible && actions.chat.id === entry.modelData.id
                            hint: qsTr("Conversation actions")
                            onClicked: {
                                actions.chat = entry.modelData
                                actions.openFor(this, true)
                            }
                        }
                        PulseDot {
                            id: generating
                            visible: entry.modelData.id === backend.generatingChat
                            running: visible
                            anchors.right: more.left
                            anchors.rightMargin: 2
                            anchors.verticalCenter: parent.verticalCenter
                            Accessible.name: qsTr("Generating…")
                        }
                    }
                }
                footer: ChatButton {
                    visible: backend.hasMoreChats
                    enabled: !backend.navigating
                    text: qsTr("More conversations")
                    onClicked: backend.loadMoreChats()
                }
            }
            Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line; Layout.topMargin: 8; Layout.bottomMargin: 8 }
            RowLayout {
                Layout.fillWidth: true
                spacing: 4
                ChatButton {
                    Layout.alignment: Qt.AlignLeft
                    glyph: "settings"
                    text: qsTr("Settings")
                    hint: Qt.platform.os === "osx" ? "⌘," : "Ctrl+,"
                    enabled: !backend.busy
                    onClicked: rail.settingsRequested()
                }
                Item { Layout.fillWidth: true }
                ChatButton {
                    objectName: "themeToggleButton"
                    glyph: Theme.dark ? "sun" : "moon"
                    hint: Theme.dark ? qsTr("Switch to light theme") : qsTr("Switch to dark theme")
                    enabled: !backend.busy
                    onClicked: rail.toggleThemeRequested()
                }
            }
        }
    }
}

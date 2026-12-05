import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Basic as Basic
import QtQuick.Layouts

Rectangle {
    id: box
    required property var chat
    property alias assistantChoice: assistantChoice
    property alias modelChoice: modelChoice
    signal forkRequested(string provider, string model)
    property alias text: input.text
    property var files: []
    property bool editing
    property bool ready
    readonly property bool backgroundReply: backend.generatingChat.length > 0 && !backend.generating
    FontMetrics { id: actionMetrics; font.pixelSize: 13 }
    signal sendRequested()
    signal connectRequested()
    signal attachRequested()
    signal filesAdded(var files)
    signal clearRequested()
    signal removeRequested(int index)
    function focusEditor() { input.forceActiveFocus() }
    implicitHeight: layout.implicitHeight + 28
    radius: Theme.floatingRadius
    color: Theme.composer
    border.width: dropZone.containsDrag || input.activeFocus ? 2 : 1
    border.color: dropZone.containsDrag || (input.activeFocus && (input.focusReason === Qt.TabFocusReason
                  || input.focusReason === Qt.BacktabFocusReason)) ? Theme.accent
                : input.activeFocus ? Theme.strongLine
                : boxHover.hovered ? Theme.hoverLine : Theme.controlLine
    Behavior on border.color {
        enabled: DesktopStyle.animationsEnabled
        ColorAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
    }
    Rectangle {
        anchors.fill: parent
        anchors.margins: -1
        z: -1
        radius: parent.radius + 1
        color: "transparent"
        border.color: Theme.surfaceShadow
    }
    HoverHandler { id: boxHover }
    DropArea {
        id: dropZone
        anchors.fill: parent
        onEntered: drag => drag.accepted = drag.hasUrls && drag.urls.some(url => String(url).startsWith("file:"))
        onDropped: drop => {
            const files = drop.urls.filter(url => String(url).startsWith("file:"))
            if (files.length) {
                box.filesAdded(files)
                drop.accept(Qt.CopyAction)
            }
        }
    }

    ColumnLayout {
        id: layout
        anchors.fill: parent
        anchors.margins: 14
        spacing: 4
        RowLayout {
            visible: box.editing
            Layout.fillWidth: true
            Label { text: qsTr("Editing message"); Layout.fillWidth: true; color: Theme.muted }
            ChatButton { glyph: "close"; hint: qsTr("Cancel edit"); onClicked: box.clearRequested() }
        }
        Flickable {
            visible: box.files.length > 0
            Layout.fillWidth: true
            implicitHeight: 30
            contentWidth: chips.width
            clip: true
            Row {
                id: chips
                spacing: 5
                Repeater {
                    model: box.files
                    ChatButton {
                        required property var modelData
                        required property int index
                        framed: true
                        implicitHeight: 28
                        glyph: "close"
                        text: modelData.partIndex !== undefined ? modelData.name || qsTr("Image %1").arg(index + 1)
                              : modelData.image !== undefined ? qsTr("Screenshot.png") : decodeURIComponent(String(modelData).split("/").pop())
                        hint: qsTr("Remove attachment")
                        onClicked: box.removeRequested(index)
                    }
                }
            }
        }
        ScrollView {
            Layout.fillWidth: true
            Layout.preferredHeight: Math.max(60, Math.min(160, input.implicitHeight))
            ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
            clip: true
            Basic.TextArea {
                id: input
                objectName: "composer"
                focus: true
                leftPadding: 6
                rightPadding: 6
                topPadding: 5
                bottomPadding: 4
                font.pixelSize: Theme.bodySize
                font.family: Theme.sans
                color: Theme.ink
                placeholderTextColor: Theme.placeholder
                wrapMode: TextEdit.Wrap
                placeholderText: qsTr("Write a message…")
                background: null
                Keys.onPressed: event => {
                    if (event.matches(StandardKey.Paste)) {
                        const files = backend.clipboardAttachments()
                        if (files.length) {
                            box.filesAdded(files)
                            event.accepted = true
                            return
                        }
                    }
                    if ((event.key === Qt.Key_Return || event.key === Qt.Key_Enter) && (event.modifiers & (Qt.ControlModifier | Qt.MetaModifier))) {
                        if (box.ready && !backend.busy) box.sendRequested()
                        event.accepted = true
                    }
                }
            }
        }
        RowLayout {
            Layout.fillWidth: true
            ChatButton { objectName: "attachButton"; glyph: "attach"; hint: qsTr("Attach files"); enabled: !backend.navigating; onClicked: box.attachRequested() }
            AssistantSelector {
                id: assistantChoice
                chat: box.chat
                compact: box.width < 560
                Layout.preferredWidth: compact ? 52 : Math.min(implicitWidth, 160)
                visible: modelChoice.visible || backend.assistants.length > 0
            }
            ModelSelector {
                id: modelChoice
                chat: box.chat
                labelWidth: Math.min(200, Math.max(58, box.width - (box.backgroundReply ? 410 : 330)))
                visible: backend.providers.length > 0 || !!box.chat.is_configured
                onForkRequested: (provider, model) => box.forkRequested(provider, model)
            }
            Item { Layout.fillWidth: true }
            ChatButton {
                objectName: "firstProviderButton"
                visible: !backend.providers.length && !backend.current.is_configured
                enabled: !backend.busy
                primary: true
                text: qsTr("Add provider")
                glyph: "plus"
                onClicked: box.connectRequested()
            }
            ChatButton {
                objectName: "showActiveReply"
                visible: box.backgroundReply
                enabled: !backend.navigating
                glyph: "chat"
                readonly property string chatTitle: backend.chats.find(c => c.id === backend.generatingChat)?.title || ""
                hint: chatTitle ? qsTr("View reply in %1").arg(chatTitle) : qsTr("View active reply")
                text: box.width < 650 ? "" : actionMetrics.elidedText(hint, Qt.ElideRight, 120)
                Accessible.name: hint
                onClicked: backend.selectChat(backend.generatingChat)
            }
            KbdBadge {
                text: Qt.platform.os === "osx" ? "⌘ ↵" : "Ctrl+↵"
                visible: box.width > 600 && backend.providers.length > 0 && !backend.generating && !box.backgroundReply
                Layout.rightMargin: 4
            }
            ChatButton {
                objectName: "sendButton"
                visible: !box.backgroundReply && (backend.providers.length > 0 || !!backend.current.is_configured)
                primary: true
                glyph: backend.generating ? "stop" : "up"
                hint: backend.generating ? qsTr("Stop") : qsTr("Send")
                enabled: backend.generating || box.ready
                onClicked: backend.generating ? backend.stop() : box.sendRequested()
            }
        }
    }
}

import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts
import QtQuick.Dialogs

ApplicationWindow {
    id: win
    width: 1120
    height: 740
    minimumWidth: 780
    minimumHeight: 520
    visible: true
    title: "ChatQuay"
    property var chat: backend.current
    property int editing: -1
    property var attachments: []
    property bool following: true
    property var pendingAction
    function confirmAction(message, action) {
        confirm.title = message;
        pendingAction = action;
        confirm.open();
    }
    function findIndex(list, key) {
        return list.findIndex(item => item.id === key);
    }
    function syncSelection() {
        const s = backend.settings;
        assistant.currentIndex = Math.max(0, findIndex(assistant.model, chat.is_configured ? chat.assistant_id : s.current_assistant_id));
        const a = assistant.model[assistant.currentIndex] || {};
        provider.currentIndex = Math.max(0, findIndex(provider.model, chat.is_configured ? chat.provider_id : (a.provider_id || s.current_provider_id)));
        updateModels(chat.is_configured ? chat.model_id : (a.model || s.current_model));
    }
    function updateModels(preferred) {
        const p = provider.model[provider.currentIndex] || {};
        const models = JSON.parse(p.models_json || "[]");
        if (p.default_model && !models.includes(p.default_model))
            models.unshift(p.default_model);
        if (preferred && !models.includes(preferred))
            models.unshift(preferred);
        modelPicker.model = models;
        modelPicker.currentIndex = Math.max(0, models.indexOf(preferred || p.default_model));
    }
    function submit(regenerate = false, seq = editing) {
        const p = provider.model[provider.currentIndex] || {};
        const a = assistant.model[assistant.currentIndex] || {};
        backend.send(regenerate ? "" : composer.text, regenerate ? [] : attachments, p.id || "", modelPicker.editText || modelPicker.currentText, a.id || "", seq, regenerate);
    }
    function clearDraft() {
        editing = -1;
        attachments = [];
        composer.clear();
    }
    Connections {
        target: backend
        function onStateChanged() {
            Qt.callLater(win.syncSelection);
        }
        function onJumpToLatest() {
            win.following = true;
            Qt.callLater(thread.positionViewAtEnd);
        }
        function onAcceptedTurn() {
            win.clearDraft();
        }
    }
    Shortcut {
        sequences: [StandardKey.New]
        enabled: !backend.busy
        onActivated: {
            win.clearDraft();
            backend.newChat();
        }
    }
    SplitView {
        anchors.fill: parent
        handle: Rectangle {
            implicitWidth: 1
            color: palette.mid
        }
        Pane {
            SplitView.preferredWidth: 228
            SplitView.minimumWidth: 176
            SplitView.maximumWidth: 360
            padding: 12
            background: Rectangle {
                color: palette.alternateBase
            }
            ColumnLayout {
                anchors.fill: parent
                spacing: 10
                Label {
                    text: "ChatQuay"
                    font.pixelSize: 20
                    font.weight: Font.DemiBold
                    Layout.topMargin: 6
                }
                Button {
                    text: qsTr("New conversation")
                    Layout.fillWidth: true
                    enabled: !backend.busy
                    onClicked: {
                        win.clearDraft();
                        backend.newChat();
                    }
                }
                ListView {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    clip: true
                    reuseItems: true
                    model: backend.chats
                    delegate: ItemDelegate {
                        required property var modelData
                        width: ListView.view.width
                        text: modelData.title || qsTr("New conversation")
                        contentItem: Label {
                            text: parent.text
                            textFormat: Text.PlainText
                            elide: Text.ElideRight
                            verticalAlignment: Text.AlignVCenter
                        }
                        highlighted: modelData.id === win.chat.id
                        enabled: !backend.busy
                        onClicked: {
                            win.clearDraft();
                            backend.selectChat(modelData.id);
                        }
                    }
                }
                Button {
                    text: qsTr("Settings")
                    Layout.fillWidth: true
                    enabled: !backend.busy
                    onClicked: settings.open()
                }
            }
        }
        Pane {
            SplitView.fillWidth: true
            padding: 16
            ColumnLayout {
                anchors.fill: parent
                spacing: 10
                RowLayout {
                    Label {
                        Layout.fillWidth: true
                        text: win.chat.title || qsTr("New conversation")
                        textFormat: Text.PlainText
                        font.pixelSize: 19
                        font.weight: Font.DemiBold
                        elide: Text.ElideRight
                    }
                    ToolButton {
                        text: "•••"
                        Accessible.name: qsTr("Conversation actions")
                        enabled: !backend.busy
                        onClicked: chatMenu.popup()
                        Menu {
                            id: chatMenu
                            MenuItem {
                                text: qsTr("Rename")
                                onTriggered: {
                                    titleInput.text = win.chat.title || "";
                                    rename.open();
                                }
                            }
                            MenuItem {
                                text: qsTr("Delete conversation")
                                onTriggered: win.confirmAction(qsTr("Delete this conversation?"), () => backend.deleteChat())
                            }
                        }
                    }
                }
                RowLayout {
                    enabled: !backend.busy && !win.chat.is_configured
                    ComboBox {
                        id: assistant
                        Layout.preferredWidth: 145
                        Layout.fillWidth: true
                        model: [
                            {
                                id: "",
                                name: qsTr("Default assistant")
                            }
                        ].concat(backend.assistants)
                        textRole: "name"
                        Accessible.name: qsTr("Assistant")
                        onActivated: {
                            const a = model[currentIndex];
                            if (a.provider_id)
                                provider.currentIndex = win.findIndex(provider.model, a.provider_id);
                            win.updateModels(a.model);
                        }
                    }
                    ComboBox {
                        id: provider
                        Layout.fillWidth: true
                        Layout.preferredWidth: 145
                        model: backend.providers
                        textRole: "name"
                        Accessible.name: qsTr("Provider")
                        displayText: currentText || qsTr("Provider")
                        onActivated: win.updateModels("")
                    }
                    ComboBox {
                        id: modelPicker
                        editable: true
                        Layout.fillWidth: true
                        Layout.preferredWidth: 175
                        Accessible.name: qsTr("Model")
                    }
                }
                Rectangle {
                    Layout.fillWidth: true
                    implicitHeight: 1
                    color: palette.mid
                }
                ListView {
                    id: thread
                    objectName: "messageList"
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    clip: true
                    reuseItems: true
                    spacing: 18
                    model: backend.messages
                    ScrollBar.vertical: ScrollBar {}
                    onMovementEnded: win.following = atYEnd
                    onMovementStarted: win.following = false
                    onContentHeightChanged: if (win.following && backend.generating)
                        Qt.callLater(positionViewAtEnd)
                    header: Button {
                        visible: backend.hasOlder
                        height: visible ? implicitHeight : 0
                        text: qsTr("Load earlier messages")
                        enabled: !backend.busy
                        onClicked: {
                            win.following = false;
                            backend.older();
                        }
                    }
                    delegate: MessageView {
                        width: thread.width - 14
                        onEditRequested: (seq, value) => {
                            win.confirmAction(qsTr("Edit and replace subsequent messages?"), () => {
                                win.editing = seq;
                                composer.text = value;
                                composer.forceActiveFocus();
                            });
                        }
                        onRegenerateRequested: seq => win.confirmAction(qsTr("Regenerate and replace subsequent messages?"), () => win.submit(true, seq))
                        onDeleteRequested: seq => win.confirmAction(qsTr("Delete this message and everything after it?"), () => backend.truncate(seq))
                    }
                }
                Label {
                    visible: backend.error.length > 0
                    text: Errors.message(backend.error)
                    Layout.fillWidth: true
                    wrapMode: Text.Wrap
                    color: palette.brightText
                    background: Rectangle {
                        color: "#873c38"
                        radius: 3
                    }
                }
                RowLayout {
                    visible: win.attachments.length > 0 || win.editing >= 0
                    Label {
                        text: win.editing >= 0 ? qsTr("Editing message") : win.attachments.map(f => decodeURIComponent(String(f).split("/").pop())).join(", ")
                        Layout.fillWidth: true
                        elide: Text.ElideRight
                        textFormat: Text.PlainText
                    }
                    ToolButton {
                        text: qsTr("Clear")
                        onClicked: win.clearDraft()
                    }
                }
                ScrollView {
                    Layout.fillWidth: true
                    Layout.preferredHeight: Math.min(144, Math.max(68, composer.implicitHeight + 4))
                    TextArea {
                        id: composer
                        objectName: "composer"
                        wrapMode: TextEdit.Wrap
                        placeholderText: qsTr("Message")
                        enabled: !backend.generating
                        Keys.onPressed: event => {
                            if (event.key === Qt.Key_Return && (event.modifiers & (Qt.ControlModifier | Qt.MetaModifier))) {
                                if (sendButton.enabled && !backend.busy)
                                    win.submit();
                                event.accepted = true;
                            }
                        }
                    }
                }
                RowLayout {
                    Button {
                        text: qsTr("Attach files")
                        enabled: !backend.busy
                        onClicked: fileDialog.open()
                    }
                    Item {
                        Layout.fillWidth: true
                    }
                    Button {
                        id: sendButton
                        objectName: "sendButton"
                        highlighted: true
                        text: backend.generating ? qsTr("Stop") : qsTr("Send")
                        enabled: backend.generating || (!backend.busy && provider.currentIndex >= 0 && (composer.text.trim().length > 0 || win.attachments.length > 0))
                        onClicked: backend.generating ? backend.stop() : win.submit()
                    }
                }
            }
        }
    }
    FileDialog {
        id: fileDialog
        fileMode: FileDialog.OpenFiles
        onAccepted: win.attachments = win.attachments.concat(selectedFiles)
    }
    Dialog {
        id: confirm
        anchors.centerIn: parent
        modal: true
        standardButtons: Dialog.Ok | Dialog.Cancel
        onAccepted: if (win.pendingAction)
            win.pendingAction()
    }
    Dialog {
        id: rename
        anchors.centerIn: parent
        modal: true
        title: qsTr("Rename conversation")
        standardButtons: Dialog.Save | Dialog.Cancel
        TextField {
            id: titleInput
            width: 310
            maximumLength: 200
        }
        onAccepted: backend.renameChat(titleInput.text)
    }
    SettingsDialog {
        id: settings
        anchors.centerIn: parent
        width: Math.min(700, win.width - 48)
        height: Math.min(630, win.height - 48)
    }
}

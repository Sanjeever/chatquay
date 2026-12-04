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
    color: Theme.canvas
    font.pixelSize: 14
    palette.window: Theme.canvas
    palette.windowText: Theme.ink
    palette.base: Theme.surface
    palette.text: Theme.ink
    palette.button: Theme.surface
    palette.buttonText: Theme.ink
    palette.highlight: Theme.accent
    palette.highlightedText: Theme.accentText
    palette.placeholderText: Theme.muted
    property var chat: backend.current
    property int editing: -1
    property var savedDraft: null
    property var attachments: []
    property bool following: true
    function scrollToLatest() {
        if (following && !backend.hasNewer && thread.count) {
            thread.forceLayout()
            if (thread.contentHeight + thread.topMargin <= thread.height)
                thread.positionViewAtBeginning()
            else
                thread.positionViewAtEnd()
        }
    }
    property var pendingAction
    property int highlightedSequence: -1
    property string renameId
    function renameConversation(id, title) {
        renameId = id
        titleInput.text = title || ""
        rename.open()
        titleInput.forceActiveFocus()
        titleInput.selectAll()
    }
    function confirmAction(message, action) {
        confirm.title = message;
        pendingAction = action;
        confirm.open();
    }
    property var drafts: ({})
    property string activeId: ""
    readonly property bool blankChat: !chat.title && !chat.pinned && !chat.is_configured && thread.count === 0
    function createConversation() {
        if (blankChat && !composer.text && !attachments.length) {
            composer.focusEditor()
            return
        }
        const occupied = Object.keys(drafts).filter(id => id !== activeId)
        if (composer.text || attachments.length || editing >= 0) occupied.push(activeId)
        backend.newChat(occupied)
        composer.focusEditor()
    }
    function submit(regenerate = false, seq = editing) {
        const send = () => backend.send(regenerate ? "" : composer.text, regenerate ? [] : attachments,
                                        modelChoice.providerId, modelChoice.modelId, modelChoice.assistantId, seq, regenerate)
        if (!regenerate && seq >= 0 && backend.hasMessagesAfter(seq))
            confirmAction(qsTr("Edit and replace subsequent messages?"), send)
        else send()
    }
    function beginEdit(seq, value, files) {
        if (editing < 0) savedDraft = {text: composer.text, files: attachments}
        editing = seq
        composer.text = value
        attachments = Array.from(files)
        composer.focusEditor()
    }
    function clearDraft() {
        editing = -1
        attachments = savedDraft ? savedDraft.files : []
        composer.text = savedDraft ? savedDraft.text : ""
        savedDraft = null
    }
    function switchDraft() {
        const id = chat.id || ""
        if (id === activeId) return
        if (activeId && (composer.text || attachments.length || editing >= 0))
            drafts[activeId] = {text: composer.text, files: attachments, editing: editing, saved: savedDraft}
        else delete drafts[activeId]
        const draft = drafts[id]
        composer.text = draft ? draft.text : ""
        attachments = draft ? draft.files : []
        editing = draft ? draft.editing : -1
        savedDraft = draft ? draft.saved : null
        activeId = id
    }
    Connections {
        target: backend
        function onStateChanged() {
            win.switchDraft()
            Qt.callLater(modelChoice.sync)
        }
        function onJumpToLatest() {
            win.highlightedSequence = -1
            win.following = true;
            Qt.callLater(win.scrollToLatest)
        }
        function onLocated(index, sequence) {
            win.following = false
            win.highlightedSequence = sequence
            Qt.callLater(() => {
                if (win.highlightedSequence === sequence) {
                    thread.forceLayout()
                    thread.positionViewAtIndex(index, ListView.Center)
                }
            })
            highlightTimer.restart()
        }
        function onAcceptedTurn(consumedDraft) {
            if (consumedDraft) win.clearDraft()
        }
    }
    Timer { id: highlightTimer; interval: 2000; onTriggered: win.highlightedSequence = -1 }
    Shortcut {
        sequence: "Ctrl+K"
        enabled: !backend.navigating && !searchDialog.visible
        onActivated: searchDialog.open()
    }
    Shortcut {
        sequences: [StandardKey.New]
        enabled: !backend.navigating
        onActivated: win.createConversation()
    }
    SplitView {
        anchors.fill: parent
        handle: Rectangle {
            implicitWidth: 1
            color: Theme.line
        }
        Sidebar {
            SplitView.preferredWidth: 242
            SplitView.minimumWidth: 190
            SplitView.maximumWidth: 340
            currentId: win.chat.id || ""
            hideCurrent: win.blankChat && !composer.text && !win.attachments.length
            onCreateRequested: win.createConversation()
            onSelectRequested: id => backend.selectChat(id)
            onSettingsRequested: settings.open()
            onSearchRequested: searchDialog.open()
            onRenameRequested: (id, title) => win.renameConversation(id, title)
            onDeleteRequested: id => win.confirmAction(qsTr("Delete this conversation?"), () => backend.deleteChat(id))
        }
        Item {
            id: workspace
            SplitView.fillWidth: true
            readonly property real readingWidth: Math.min(760, width - (width > 670 ? 80 : 36))
            Rectangle {
                id: header
                z: 1
                anchors { left: parent.left; right: parent.right; top: parent.top }
                visible: !win.blankChat || backend.providers.length > 0
                height: visible ? 54 : 0
                color: Theme.canvas
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 24
                    anchors.rightMargin: 16
                    spacing: 10
                    Label {
                        Layout.fillWidth: true
                        text: win.chat.title || ""
                        textFormat: Text.PlainText
                        font.pixelSize: 15
                        font.weight: Font.DemiBold
                        elide: Text.ElideRight
                    }
                    ModelSelector {
                        id: modelChoice
                        chat: win.chat
                        onForkRequested: (provider, model) => backend.forkChat(-1,
                            qsTr("Branch of %1").arg(win.chat.title || qsTr("New conversation")), provider, model)
                        visible: backend.providers.length > 0 || !!win.chat.is_configured
                    }
                    WorkspaceButton {
                        glyph: "more"
                        visible: !win.blankChat
                        hint: qsTr("Conversation actions")
                        enabled: !backend.busy
                        onClicked: chatMenu.popup()
                        Menu {
                            id: chatMenu
                            MenuItem {
                                text: qsTr("Rename")
                                onTriggered: win.renameConversation(win.chat.id, win.chat.title)
                            }
                            MenuItem {
                                text: qsTr("Export Markdown…")
                                onTriggered: exportDialog.open()
                            }
                            MenuItem {
                                text: qsTr("Delete conversation")
                                onTriggered: win.confirmAction(qsTr("Delete this conversation?"), () => backend.deleteChat())
                            }
                        }
                    }
                }
                Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: Theme.line }
            }
            Item {
                anchors { top: header.bottom; bottom: dock.top; left: parent.left; right: parent.right }
                ListView {
                    id: thread
                    objectName: "messageList"
                    anchors { top: parent.top; bottom: parent.bottom; horizontalCenter: parent.horizontalCenter }
                    width: workspace.readingWidth
                    visible: count > 0
                    clip: true
                    layer.enabled: GraphicsInfo.api === GraphicsInfo.Software && contentHeight + topMargin > height
                    reuseItems: true
                    spacing: 22
                    topMargin: 20
                    model: backend.messages
                    ScrollBar.vertical: ScrollBar {}
                    onMovementEnded: win.following = atYEnd
                    onMovementStarted: win.following = false
                    onContentHeightChanged: if (win.following) Qt.callLater(win.scrollToLatest)
                    onHeightChanged: if (win.following) Qt.callLater(win.scrollToLatest)
                    header: Item {
                        width: thread.width
                        height: backend.hasOlder ? 42 : 0
                        WorkspaceButton {
                            anchors.horizontalCenter: parent.horizontalCenter
                            visible: backend.hasOlder
                            text: qsTr("Load earlier messages")
                            enabled: !backend.navigating
                            onClicked: { win.following = false; backend.older() }
                        }
                    }
                    delegate: MessageView {
                        required property int index
                        width: thread.width
                        following: win.following
                        highlighted: sequence === win.highlightedSequence
                        canAnswer: author === 1 && !backend.hasNewer && index === thread.count - 1 && !backend.generating
                        onForkRequested: seq => backend.forkChat(seq, qsTr("Branch of %1").arg(win.chat.title || qsTr("New conversation")))
                        onAnswerRequested: win.submit(true, -1)
                        onEditRequested: (seq, value, files) => win.beginEdit(seq, value, files)
                        onRegenerateRequested: seq => win.confirmAction(qsTr("Regenerate and replace subsequent messages?"), () => win.submit(true, seq))
                        onDeleteRequested: seq => win.confirmAction(qsTr("Delete this message and everything after it?"), () => backend.truncate(seq))
                    }
                    footer: Item {
                        width: thread.width
                        height: later.visible ? later.implicitHeight + 18 : 18
                        WorkspaceButton {
                            id: later
                            anchors.horizontalCenter: parent.horizontalCenter
                            visible: backend.hasNewer
                            enabled: !backend.navigating
                            text: qsTr("Load later messages")
                            onClicked: backend.newer()
                        }
                    }
                }
            }
            ColumnLayout {
                id: dock
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                anchors.bottomMargin: win.blankChat ? Math.max(20, (workspace.height - height) * 0.54) : 20
                width: workspace.readingWidth
                spacing: 8
                WorkspaceButton {
                    Layout.alignment: Qt.AlignHCenter
                    visible: backend.hasNewer || (!win.following && !thread.atYEnd && thread.count > 0)
                    enabled: !backend.navigating
                    text: qsTr("Jump to latest")
                    onClicked: backend.latest()
                }
                Label {
                    visible: backend.error.length > 0
                    text: Errors.message(backend.error)
                    Layout.fillWidth: true
                    wrapMode: Text.Wrap
                    color: Theme.danger
                }
                Composer {
                    id: composer
                    Layout.fillWidth: true
                    editing: win.editing >= 0
                    files: win.attachments
                    ready: !backend.busy && modelChoice.providerId.length > 0 && modelChoice.modelId.length > 0 && (text.trim().length > 0 || files.length > 0)
                    onSendRequested: win.submit()
                    onConnectRequested: providerForm.edit(true, {})
                    onAttachRequested: fileDialog.open()
                    onFilesAdded: files => win.attachments = win.attachments.concat(Array.from(files))
                    onClearRequested: win.clearDraft()
                    onRemoveRequested: index => win.attachments = win.attachments.filter((_, i) => i !== index)
                }
            }
        }
    }
    ProfileDialog {
        id: providerForm
        onClosed: composer.focusEditor()
        anchors.centerIn: parent
        width: Math.min(560, win.width - 48)
        height: Math.min(550, win.height - 48)
    }
    FileDialog {
        id: exportDialog
        fileMode: FileDialog.SaveFile
        defaultSuffix: "md"
        nameFilters: [qsTr("Markdown files (*.md)")]
        onAccepted: backend.exportMarkdown(selectedFile)
    }
    FileDialog {
        id: fileDialog
        fileMode: FileDialog.OpenFiles
        onAccepted: win.attachments = win.attachments.concat(Array.from(selectedFiles))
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
        onAccepted: backend.renameChat(titleInput.text, win.renameId)
    }
    HistorySearch {
        id: searchDialog
        anchors.centerIn: parent
        width: Math.min(620, win.width - 60)
        height: Math.min(520, win.height - 60)
    }
    SettingsDialog {
        id: settings
        anchors.centerIn: parent
        width: Math.min(700, win.width - 48)
        height: Math.min(550, win.height - 48)
    }
}

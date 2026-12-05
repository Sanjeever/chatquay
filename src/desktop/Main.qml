import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Dialogs

ApplicationWindow {
    id: win
    width: 1120
    height: 740
    minimumWidth: 540
    minimumHeight: 520
    visible: true
    title: "ChatQuay"
    font.family: Theme.sans
    color: Theme.canvas
    palette.windowText: Theme.ink
    palette.text: Theme.ink
    palette.highlight: Theme.ink
    palette.highlightedText: Theme.canvas
    palette.toolTipText: Theme.ink
    palette.toolTipBase: Theme.floatingSurface
    readonly property bool compact: width < 900
    readonly property string searchShortcut: "Ctrl+K"
    readonly property string searchHint: qsTr("Search and commands (%1)").arg(Qt.platform.os === "osx" ? "⌘K" : searchShortcut)
    readonly property string sidebarShortcut: "Ctrl+B"
    readonly property bool canOpenSearch: !backend.navigating && !searchDialog.visible
                                         && !settings.visible && !rename.visible && !confirm.visible
    property bool sidebarExpanded: true
    property real savedSidebarWidth: Theme.sidebarWidth
    property real sidebarReveal: !compact && sidebarExpanded ? 1 : 0
    Behavior on sidebarReveal {
        enabled: DesktopStyle.animationsEnabled && !win.compact
        NumberAnimation {
            duration: Theme.sidebarDuration
            easing.type: Easing.BezierSpline
            easing.bezierCurve: win.sidebarExpanded ? Theme.panelEnterCurve : Theme.panelExitCurve
        }
    }
    onSidebarRevealChanged: sidebarSlot.SplitView.preferredWidth = Math.round(savedSidebarWidth * sidebarReveal)
    onCompactChanged: if (!compact) navigation.close()
    property var chat: backend.current
    property int editing: -1
    property var savedDraft: null
    property var attachments: []
    property bool following: true
    property var pendingAction
    property int highlightedSequence: -1
    property string renameId
    function toggleSidebar() {
        if (compact) {
            if (navigation.opened) navigation.close()
            else navigation.open()
        } else {
            sidebarExpanded = !sidebarExpanded
        }
    }
    function setTheme(mode) {
        if (!backend.busy) backend.preferences({ theme: mode }, "")
    }
    function toggleTheme() {
        setTheme(Theme.dark ? "light" : "dark")
    }
    function toggleReducedMotion() {
        if (!backend.busy)
            backend.preferences({ reduce_motion: backend.settings.reduce_motion === "true" ? "false" : "true" }, "")
    }
    function renameConversation(id, title) {
        renameId = id
        titleInput.text = title || ""
        rename.open()
        titleInput.forceActiveFocus()
        titleInput.selectAll()
    }
    function confirmAction(message, label, action, detail = "") {
        confirm.title = message;
        confirm.actions.acceptText = label;
        confirm.detail = detail;
        pendingAction = action;
        confirm.open();
    }
    function confirmDeleteConversation(id, title) {
        confirmAction(qsTr("Delete conversation"), qsTr("Delete"), () => backend.deleteChat(id),
                      qsTr("“%1” and its messages will be permanently deleted.").arg(title || qsTr("New conversation")))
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
        const send = () => {
            dock.animateFor = blankChat && !regenerate ? chat.id : ""
            backend.send(regenerate ? "" : composer.text, regenerate ? [] : attachments,
                         composer.modelChoice.providerId, composer.modelChoice.modelId, composer.assistantChoice.assistantId, seq, regenerate)
        }
        if (!regenerate && seq >= 0 && backend.hasMessagesAfter(seq))
            confirmAction(qsTr("Edit and replace subsequent messages?"), qsTr("Replace"), send)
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
        dock.animateFor = ""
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
            DesktopStyle.setReduceMotion(backend.settings.reduce_motion === "true")
            win.switchDraft()
            Qt.callLater(composer.assistantChoice.sync)
            Qt.callLater(composer.modelChoice.sync)
        }
        function onJumpToLatest() {
            win.highlightedSequence = -1
            win.following = true;
            Qt.callLater(thread.scrollToLatest)
        }
        function onLocated(index, sequence) {
            win.following = false
            win.highlightedSequence = sequence
            Qt.callLater(() => {
                if (win.highlightedSequence === sequence) {
                    thread.showMessage(index, true)
                }
            })
            highlightTimer.restart()
        }
        function onAcceptedTurn(consumedDraft) {
            if (consumedDraft) {
                win.clearDraft()
                composer.focusEditor()
            }
        }
    }
    Timer { id: highlightTimer; interval: 2000; onTriggered: win.highlightedSequence = -1 }
    Shortcut {
        sequence: win.searchShortcut
        enabled: win.canOpenSearch && !navigation.visible
        onActivated: searchDialog.open()
    }
    Shortcut {
        sequences: [StandardKey.New]
        enabled: !backend.navigating
        onActivated: win.createConversation()
    }
    Shortcut {
        sequence: win.sidebarShortcut
        enabled: win.canOpenSearch && !navigation.visible
        onActivated: win.toggleSidebar()
    }
    Shortcut {
        sequence: "Ctrl+,"
        enabled: !backend.busy && win.canOpenSearch && !navigation.visible
        onActivated: settings.open()
    }
    SplitView {
        anchors.fill: parent
        handle: Rectangle {
            implicitWidth: 1
            color: Theme.line
            opacity: win.sidebarReveal
        }
        Item {
            id: sidebarSlot
            objectName: "sidebarSlot"
            visible: !win.compact && win.sidebarReveal > 0.01
            clip: true
            SplitView.preferredWidth: Theme.sidebarWidth
            SplitView.minimumWidth: Math.round(202 * win.sidebarReveal)
            SplitView.maximumWidth: Math.round(320 * win.sidebarReveal)
            onWidthChanged: {
                if (!win.compact && win.sidebarExpanded && win.sidebarReveal === 1 && width >= 202 && width <= 320)
                    win.savedSidebarWidth = width
            }
        }
        Item {
            id: workspace
            SplitView.fillWidth: true
            readonly property real readingWidth: Math.min(Theme.readingWidth, width - (width > 670 ? 80 : 36))
            Rectangle {
                id: header
                z: 1
                anchors { left: parent.left; right: parent.right; top: parent.top }
                height: Theme.headerHeight
                color: Theme.canvas
                RowLayout {
                    anchors.fill: parent
                    anchors.leftMargin: 16
                    anchors.rightMargin: 16
                    spacing: 10
                    ChatButton {
                        id: sidebarToggle
                        objectName: "sidebarToggle"
                        glyph: "sidebar"
                        hint: qsTr("Toggle sidebar (%1)").arg(Qt.platform.os === "osx" ? "⌘B" : "Ctrl+B")
                        onClicked: win.toggleSidebar()
                    }
                    Label {
                        Layout.leftMargin: Math.max(0, (workspace.width - workspace.readingWidth) / 2
                                                   - sidebarToggle.width - parent.anchors.leftMargin - parent.spacing)
                        Layout.fillWidth: true
                        text: win.chat.title || (win.blankChat ? "" : qsTr("New conversation"))
                        color: Theme.ink
                        textFormat: Text.PlainText
                        font.pixelSize: 14
                        font.weight: Font.Medium
                        font.letterSpacing: -0.2
                        elide: Text.ElideRight
                    }
                    ChatButton {
                        objectName: "workspaceSearchButton"
                        glyph: "search"
                        hint: win.searchHint
                        visible: !sidebarSlot.visible
                        enabled: !backend.navigating
                        onClicked: searchDialog.open()
                    }
                    ChatButton {
                        objectName: "conversationActionsButton"
                        glyph: "more"
                        visible: !win.blankChat
                        hint: qsTr("Conversation actions")
                        enabled: !backend.busy
                        selected: chatMenu.visible
                        onClicked: chatMenu.openFor(this, true)
                        ActionMenu {
                            id: chatMenu
                            objectName: "conversationActionsMenu"
                            PopupRow {
                                glyph: "edit"
                                text: qsTr("Rename")
                                onTriggered: win.renameConversation(win.chat.id, win.chat.title)
                            }
                            PopupRow {
                                glyph: "file"
                                text: qsTr("Export Markdown…")
                                onTriggered: exportDialog.open()
                            }
                            MenuDivider {}
                            PopupRow {
                                glyph: "trash"
                                destructive: true
                                text: qsTr("Delete conversation")
                                onTriggered: win.confirmDeleteConversation(win.chat.id, win.chat.title)
                            }
                        }
                    }
                }
                Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: Theme.line }
            }
            Item {
                anchors { top: header.bottom; bottom: dock.top; left: parent.left; right: parent.right }
                MessageHistory {
                    id: thread
                    anchors { top: parent.top; bottom: parent.bottom; horizontalCenter: parent.horizontalCenter }
                    width: workspace.readingWidth
                    following: win.following
                    highlightedSequence: win.highlightedSequence
                    onFollowRequested: enabled => win.following = enabled
                    onForkRequested: seq => backend.forkChat(seq, qsTr("Branch of %1").arg(win.chat.title || qsTr("New conversation")))
                    onAnswerRequested: win.submit(true, -1)
                    onEditRequested: (seq, value, files) => win.beginEdit(seq, value, files)
                    onRegenerateRequested: seq => win.confirmAction(qsTr("Regenerate and replace subsequent messages?"), qsTr("Regenerate"), () => win.submit(true, seq))
                    onDeleteRequested: seq => win.confirmAction(qsTr("Delete this message and everything after it?"), qsTr("Delete"), () => backend.truncate(seq))
                }
                ChatButton {
                    id: jumpLatest
                    readonly property bool active: backend.hasNewer || (!win.following && !thread.atYEnd && thread.count > 0)
                    anchors { bottom: parent.bottom; bottomMargin: 10; horizontalCenter: parent.horizontalCenter }
                    visible: opacity > 0.01
                    opacity: active ? 1 : 0
                    enabled: active && !backend.navigating
                    framed: true
                    pill: true
                    glyph: "chevron"
                    glyphSize: 14
                    text: qsTr("Jump to latest")
                    Behavior on opacity {
                        enabled: DesktopStyle.animationsEnabled
                        NumberAnimation {
                            duration: jumpLatest.active ? Theme.popupEnterDuration : Theme.popupExitDuration
                            easing.type: jumpLatest.active ? Theme.enterEasing : Theme.exitEasing
                        }
                    }
                    transform: Translate {
                        y: jumpLatest.active ? 0 : 8
                        Behavior on y {
                            enabled: DesktopStyle.animationsEnabled
                            NumberAnimation {
                                duration: jumpLatest.active ? Theme.popupEnterDuration : Theme.popupExitDuration
                                easing.type: jumpLatest.active ? Theme.enterEasing : Theme.exitEasing
                            }
                        }
                    }
                    onClicked: {
                        if (backend.hasNewer) backend.latest()
                        else {
                            win.highlightedSequence = -1
                            win.following = true
                            thread.scrollToLatest()
                        }
                    }
                }
            }
            ColumnLayout {
                id: dock
                anchors.horizontalCenter: parent.horizontalCenter
                anchors.bottom: parent.bottom
                property string animateFor
                anchors.bottomMargin: 20
                transform: Translate {
                    y: win.blankChat ? -Math.max(0, (workspace.height - dock.height) * 0.54 - 20) : 0
                    Behavior on y {
                        enabled: !win.blankChat && dock.animateFor === win.chat.id && backend.generating && DesktopStyle.animationsEnabled
                        NumberAnimation {
                            duration: Theme.composerDuration
                            easing.type: Easing.BezierSpline
                            easing.bezierCurve: Theme.panelEnterCurve
                        }
                    }
                }
                width: workspace.readingWidth
                spacing: 8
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
                    chat: win.chat
                    onForkRequested: (provider, model) => backend.forkChat(-1,
                        qsTr("Branch of %1").arg(win.chat.title || qsTr("New conversation")), provider, model)
                    editing: win.editing >= 0
                    files: win.attachments
                    ready: !backend.busy && composer.modelChoice.providerId.length > 0 && composer.modelChoice.modelId.length > 0 && (text.trim().length > 0 || files.length > 0)
                    onSendRequested: win.submit()
                    onConnectRequested: settings.addFirstProvider()
                    onAttachRequested: fileDialog.open()
                    onFilesAdded: files => win.attachments = win.attachments.concat(Array.from(files))
                    onClearRequested: win.clearDraft()
                    onRemoveRequested: index => win.attachments = win.attachments.filter((_, i) => i !== index)
                }
            }
        }
    }
    Drawer {
        id: navigation
        objectName: "navigationDrawer"
        popupType: Popup.Item
        focus: true
        width: Theme.sidebarWidth
        height: win.height
        interactive: win.compact
        padding: 0
        rightPadding: 1
        background: Rectangle { color: Theme.line }
        property var pendingAction: null
        function closeThen(action) {
            if (!visible) {
                action()
                return
            }
            pendingAction = action
            close()
        }
        onClosed: {
            const action = pendingAction
            pendingAction = null
            if (action) action()
        }
        Shortcut {
            sequence: win.searchShortcut
            enabled: navigation.opened && win.canOpenSearch
            onActivated: navigation.closeThen(() => searchDialog.open())
        }
        Shortcut {
            sequence: win.sidebarShortcut
            enabled: navigation.opened && win.canOpenSearch
            onActivated: navigation.close()
        }
        Overlay.modal: PopupScrim {
            enterDuration: Theme.drawerEnterDuration
            exitDuration: Theme.drawerExitDuration
        }
        enter: Transition {
            // The drawer applies its final position through this transition.
            NumberAnimation {
                duration: DesktopStyle.animationsEnabled ? Theme.drawerEnterDuration : 0
                easing.type: Easing.BezierSpline
                easing.bezierCurve: Theme.panelEnterCurve
            }
        }
        exit: Transition {
            NumberAnimation {
                duration: DesktopStyle.animationsEnabled ? Theme.drawerExitDuration : 0
                easing.type: Easing.BezierSpline
                easing.bezierCurve: Theme.panelExitCurve
            }
        }
    }
    Sidebar {
        parent: win.compact ? navigation.contentItem : sidebarSlot
        anchors.top: parent.top
        anchors.bottom: parent.bottom
        anchors.right: parent.right
        width: win.compact ? navigation.availableWidth : Math.max(202, Math.round(win.savedSidebarWidth))
        opacity: win.compact ? 1 : Math.min(1, win.sidebarReveal * 1.35)
        searchHint: win.searchHint
        currentId: win.chat.id || ""
        hideCurrent: win.blankChat && !composer.text && !win.attachments.length
        onCreateRequested: { navigation.close(); win.createConversation() }
        onSelectRequested: id => {
            navigation.close()
            if (id !== win.chat.id) backend.selectChat(id)
        }
        onSettingsRequested: navigation.closeThen(() => settings.open())
        onSearchRequested: navigation.closeThen(() => searchDialog.open())
        onRenameRequested: (id, title) => win.renameConversation(id, title)
        onDeleteRequested: (id, title) => win.confirmDeleteConversation(id, title)
        onToggleThemeRequested: win.toggleTheme()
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
    Sheet {
        id: confirm
        objectName: "confirmDialog"
        property string detail
        anchors.centerIn: parent
        width: Math.min(416, win.width - 40)
        actions.acceptButton.destructive: true
        onAboutToShow: actions.cancelButton.forceActiveFocus(Qt.TabFocusReason)
        contentItem: Label {
            text: confirm.detail
            textFormat: Text.PlainText
            color: Theme.muted
            wrapMode: Text.Wrap
        }
        onClosed: win.pendingAction = null
        onAccepted: if (win.pendingAction)
            win.pendingAction()
    }
    Sheet {
        id: rename
        objectName: "renameDialog"
        anchors.centerIn: parent
        width: Math.min(416, win.width - 40)
        modal: true
        title: qsTr("Rename conversation")
        actions.acceptText: qsTr("Save")
        actions.acceptButton.enabled: titleInput.text.trim().length > 0 && !backend.navigating
        property int requestId: 0
        property bool generatingTitle: false
        property string titleError: ""
        function discardSuggestion() {
            ++requestId
            generatingTitle = false
            titleError = ""
        }
        onClosed: discardSuggestion()
        Connections {
            target: backend
            function onTitleSuggested(requestId, title, error) {
                if (!rename.visible || requestId !== rename.requestId || !rename.generatingTitle) return
                rename.generatingTitle = false
                rename.titleError = Errors.message(error)
                if (!error) {
                    titleInput.text = title
                    titleInput.forceActiveFocus()
                    titleInput.selectAll()
                }
            }
        }
        contentItem: ColumnLayout {
            spacing: 8
            Field {
                id: titleInput
                objectName: "renameInput"
                Layout.fillWidth: true
                Accessible.name: rename.title
                maximumLength: 200
                onTextEdited: rename.discardSuggestion()
                onAccepted: if (text.trim().length && !backend.navigating) rename.accept()
            }
            ChatButton {
                objectName: "suggestTitleButton"
                visible: !!(win.renameId === win.chat.id ? win.chat.provider_id
                            : backend.chats.find(c => c.id === win.renameId)?.provider_id)
                enabled: !rename.generatingTitle
                glyph: "retry"
                text: rename.generatingTitle ? qsTr("Generating title…") : qsTr("Generate title")
                onClicked: {
                    rename.titleError = ""
                    rename.generatingTitle = true
                    backend.suggestTitle(win.renameId, ++rename.requestId)
                }
            }
            Label {
                Layout.fillWidth: true
                visible: text.length > 0
                text: rename.titleError
                color: Theme.danger
                wrapMode: Text.Wrap
            }
        }
        onAccepted: backend.renameChat(titleInput.text, win.renameId)
    }
    HistorySearch {
        id: searchDialog
        toggleShortcut: win.searchShortcut
        readonly property int topY: Math.round(Math.min(120, win.height * 0.14))
        width: Math.min(560, win.width - 48)
        x: Math.round((win.width - width) / 2)
        y: topY
        height: Math.min(440, win.height - topY - 24, implicitHeight)
        canModifyChat: !win.blankChat && !backend.busy
        chatPinned: !!win.chat.pinned
        canChooseModel: backend.providers.length > 0 && !backend.busy
        onNewConversationRequested: win.createConversation()
        onSettingsRequested: settings.open()
        onToggleSidebarRequested: win.toggleSidebar()
        onThemeRequested: mode => win.setTheme(mode)
        onToggleReducedMotionRequested: win.toggleReducedMotion()
        onPinCurrentRequested: backend.pinChat(win.chat.id, !win.chat.pinned)
        onRenameCurrentRequested: win.renameConversation(win.chat.id, win.chat.title)
        onExportCurrentRequested: exportDialog.open()
        onChooseModelRequested: composer.modelChoice.openPicker()
    }
    SettingsDialog {
        id: settings
        onClosed: composer.focusEditor()
        anchors.centerIn: parent
        width: Math.min(700, win.width - 48)
        height: Math.min(550, win.height - 48)
    }
}

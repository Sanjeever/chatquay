import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

SearchPanel {
    id: dialog
    objectName: "commandPalette"
    searchField: query
    required property string toggleShortcut
    property var hits: []
    property bool more: false
    property string status: ""
    property var pendingCommand: null
    property string term: ""
    property bool canModifyChat: false
    property bool chatPinned: false
    property bool canChooseModel: false
    signal newConversationRequested()
    signal settingsRequested()
    signal toggleSidebarRequested()
    signal themeRequested(string mode)
    signal toggleReducedMotionRequested()
    signal pinCurrentRequested()
    signal renameCurrentRequested()
    signal exportCurrentRequested()
    signal chooseModelRequested()
    readonly property var recent: backend.chats.filter(chat => chat.title).slice(0, 8)
    readonly property var commands: [
        { title: qsTr("New conversation"),
          shortcut: Qt.platform.os === "osx" ? "⌘N" : "Ctrl+N",
          featured: true, available: true, run: () => dialog.newConversationRequested() },
        { title: qsTr("Open settings"),
          shortcut: Qt.platform.os === "osx" ? "⌘," : "Ctrl+,",
          featured: true, available: !backend.busy, run: () => dialog.settingsRequested() },
        { title: qsTr("Toggle sidebar"),
          shortcut: Qt.platform.os === "osx" ? "⌘B" : "Ctrl+B",
          featured: true, available: true, run: () => dialog.toggleSidebarRequested() },
        { title: Theme.dark ? qsTr("Switch to light theme") : qsTr("Switch to dark theme"),
          shortcut: "",
          featured: true, available: !backend.busy, run: () => dialog.themeRequested(Theme.dark ? "light" : "dark") },
        { title: qsTr("Use system theme"),
          shortcut: "",
          featured: false, available: !backend.busy && (backend.settings.theme === "light" || backend.settings.theme === "dark"),
          run: () => dialog.themeRequested("system") },
        { title: backend.settings.reduce_motion === "true" ? qsTr("Enable animations") : qsTr("Reduce motion"),
          shortcut: "",
          featured: false, available: !backend.busy, run: () => dialog.toggleReducedMotionRequested() },
        { title: qsTr("Choose model"),
          shortcut: "",
          featured: false, available: dialog.canChooseModel, run: () => dialog.chooseModelRequested() },
        { title: dialog.chatPinned ? qsTr("Unpin conversation") : qsTr("Pin conversation"),
          shortcut: "",
          featured: false, available: dialog.canModifyChat, run: () => dialog.pinCurrentRequested() },
        { title: qsTr("Rename conversation"),
          shortcut: "",
          featured: false, available: dialog.canModifyChat, run: () => dialog.renameCurrentRequested() },
        { title: qsTr("Export Markdown…"),
          shortcut: "",
          featured: false, available: dialog.canModifyChat, run: () => dialog.exportCurrentRequested() }
    ]
    readonly property var matchingCommands: commands.filter(command => command.available
        && (term.length > 0 ? command.title.toLocaleLowerCase().includes(term.toLocaleLowerCase()) : command.featured))
    readonly property var conversations: term ? hits : recent
    readonly property int groupHeight: 24
    readonly property int snippetRowHeight: 48
    readonly property int resultsHeight: (matchingCommands.length ? groupHeight + matchingCommands.length * Theme.rowHeight : 0)
                                         + (conversations.length ? groupHeight + conversations.reduce(
                                             (height, hit) => height + (hit.sequence >= 0 ? snippetRowHeight : Theme.rowHeight), 0) : 0)
                                         + (more ? Theme.rowHeight : 0)

    Behavior on height {
        enabled: DesktopStyle.animationsEnabled && dialog.opened
        NumberAnimation {
            duration: Theme.panelResizeDuration
            easing.type: Easing.BezierSpline
            easing.bezierCurve: Theme.panelEnterCurve
        }
    }
    Shortcut {
        sequence: dialog.toggleShortcut
        enabled: dialog.opened
        onActivated: dialog.close()
    }

    function choose(index) {
        const hit = results.model[index]
        if (!hit || backend.navigating) return
        if (hit.run) pendingCommand = hit.run
        close()
        if (!hit.run) backend.locate(hit.id, hit.sequence ?? -1)
    }
    function nextPage() {
        if (more) {
            more = false
            backend.search(term, hits.length)
        }
    }
    onAboutToShow: {
        query.clear()
        hits = []
        more = false
        status = ""
        results.currentIndex = results.count ? 0 : -1
    }
    onAboutToHide: debounce.stop()
    onClosed: {
        const run = pendingCommand
        pendingCommand = null
        if (run) run()
    }
    Timer {
        id: debounce
        interval: 160
        onTriggered: backend.search(dialog.term, 0)
    }
    Connections {
        target: backend
        function onSearchFinished(term, offset, rows, hasMore, error) {
            if (dialog.term !== term || !dialog.visible) return
            const selected = results.currentIndex
            dialog.hits = offset ? dialog.hits.concat(Array.from(rows)) : Array.from(rows)
            dialog.more = hasMore
            dialog.status = error ? Errors.message(error) : !results.count && dialog.term ? qsTr("No results") : ""
            results.currentIndex = offset && rows.length ? dialog.matchingCommands.length + offset
                                                        : results.count ? Math.max(0, selected) : -1
        }
    }
    contentItem: ColumnLayout {
        spacing: 4
        Item {
            Layout.fillWidth: true
            implicitHeight: query.implicitHeight
            SearchInput {
                id: query
                anchors.fill: parent
                Accessible.name: qsTr("Search and commands")
                objectName: "historyQuery"
                focus: true
                rightPadding: clearQuery.visible ? clearQuery.width + 8 : 10
                placeholderText: qsTr("Search conversations or type a command…")
                onTextChanged: {
                    dialog.hits = []
                    dialog.more = false
                    dialog.term = text.trim()
                    dialog.status = dialog.term && !results.count ? qsTr("Searching…") : ""
                    if (dialog.term) debounce.restart()
                    else debounce.stop()
                    results.currentIndex = results.count ? 0 : -1
                }
                Keys.onDownPressed: {
                    if (results.currentIndex + 1 < results.count) results.incrementCurrentIndex()
                    else dialog.nextPage()
                }
                Keys.onUpPressed: if (results.currentIndex > 0) results.decrementCurrentIndex()
                onAccepted: dialog.choose(results.currentIndex)
            }
            ChatButton {
                id: clearQuery
                objectName: "clearHistoryQuery"
                anchors { right: parent.right; rightMargin: 2; verticalCenter: parent.verticalCenter }
                visible: query.length > 0
                glyph: "close"
                hint: qsTr("Clear search")
                onClicked: {
                    query.clear()
                    query.forceActiveFocus(Qt.TabFocusReason)
                }
            }
        }
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
        Label {
            objectName: "historySearchStatus"
            Layout.fillWidth: true
            text: dialog.status
            textFormat: Text.PlainText
            visible: text.length > 0
            padding: 10
            wrapMode: Text.Wrap
            color: Theme.muted
        }
        ListView {
            id: results
            visible: count > 0
            Layout.fillHeight: true
            Layout.fillWidth: true
            Layout.preferredHeight: dialog.resultsHeight
            model: dialog.matchingCommands.concat(dialog.conversations)
            clip: true
            boundsBehavior: Flickable.StopAtBounds
            Accessible.role: Accessible.List
            ScrollBar.vertical: ThinScrollBar {}
            delegate: Column {
                id: entry
                required property var modelData
                required property int index
                width: results.width
                readonly property bool command: index < dialog.matchingCommands.length
                Label {
                    visible: entry.index === 0 || entry.index === dialog.matchingCommands.length
                    text: entry.command ? qsTr("Actions") : dialog.term ? qsTr("Conversations") : qsTr("Recent")
                    height: dialog.groupHeight
                    verticalAlignment: Text.AlignVCenter
                    leftPadding: 10
                    color: Theme.muted
                    font.family: Theme.sans
                    font.pixelSize: 11
                    font.weight: Font.Medium
                }
                ChatRow {
                    width: parent.width
                    height: entry.modelData.sequence >= 0 ? dialog.snippetRowHeight : Theme.rowHeight
                    rightPadding: 10 + (results.contentHeight > results.height ? results.ScrollBar.vertical.width : 0)
                    hoverEnabled: !down
                    highlighted: entry.ListView.isCurrentItem
                    Accessible.role: Accessible.ListItem
                    Accessible.selected: highlighted
                    Accessible.name: entry.modelData.title || qsTr("New conversation")
                    onHoveredChanged: if (hovered) results.currentIndex = entry.index
                    onClicked: dialog.choose(entry.index)
                    contentItem: ColumnLayout {
                        spacing: 2
                        RowLayout {
                            Layout.fillWidth: true
                            spacing: 8
                            Label {
                                Layout.fillWidth: true
                                color: Theme.ink
                                font.family: Theme.sans
                                font.pixelSize: 14
                                font.weight: entry.ListView.isCurrentItem ? Font.Medium : Font.Normal
                                text: entry.modelData.title || qsTr("New conversation")
                                textFormat: Text.PlainText
                                elide: Text.ElideRight
                            }
                            KbdBadge {
                                visible: entry.command && !!entry.modelData.shortcut
                                text: entry.command ? (entry.modelData.shortcut || "") : ""
                            }
                            Label {
                                visible: !entry.command && !!entry.modelData.date
                                text: !entry.command && entry.modelData.date ? Qt.formatDate(entry.modelData.date, Qt.ISODate) : ""
                                font.family: Theme.mono
                                font.pixelSize: 11
                                color: Theme.placeholder
                            }
                        }
                        Label {
                            Layout.fillWidth: true
                            visible: entry.modelData.sequence >= 0
                            text: (entry.modelData.snippet || "").replace(/\s+/g, " ")
                            textFormat: Text.PlainText
                            font.pixelSize: 12
                            elide: Text.ElideRight
                            color: Theme.muted
                        }
                    }
                }
            }
            footer: ChatButton {
                visible: dialog.more
                height: visible ? Theme.rowHeight : 0
                text: qsTr("More results")
                onClicked: dialog.nextPage()
            }
        }
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
        RowLayout {
            Layout.fillWidth: true
            Layout.leftMargin: 6
            Layout.rightMargin: 6
            Layout.topMargin: 2
            Layout.bottomMargin: 2
            spacing: 12
            Row {
                spacing: 4
                KbdBadge { text: "↑↓" }
                Label { anchors.verticalCenter: parent.verticalCenter; text: qsTr("Navigate"); color: Theme.muted; font.pixelSize: 11 }
            }
            Row {
                spacing: 4
                KbdBadge { text: "↵" }
                Label { anchors.verticalCenter: parent.verticalCenter; text: qsTr("Select"); color: Theme.muted; font.pixelSize: 11 }
            }
            Item { Layout.fillWidth: true }
            Row {
                spacing: 4
                KbdBadge { text: "Esc" }
                Label { anchors.verticalCenter: parent.verticalCenter; text: qsTr("Close"); color: Theme.muted; font.pixelSize: 11 }
            }
        }
    }
}

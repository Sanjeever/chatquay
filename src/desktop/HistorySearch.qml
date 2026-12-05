import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

SearchPanel {
    id: dialog
    objectName: "commandPalette"
    searchField: query
    property var hits: []
    property bool more: false
    property string status: ""
    property var pendingCommand: null
    property string term: ""
    signal newConversationRequested()
    signal settingsRequested()
    readonly property var recent: backend.chats.filter(chat => chat.title).slice(0, 8)
    readonly property int preferredHeight: 184 + Math.max(recent.length * 36, hits.length * 44)
    readonly property var commands: [
        { title: qsTr("New conversation"),
          shortcut: Qt.platform.os === "osx" ? "⌘N" : "Ctrl+N",
          available: true, run: () => dialog.newConversationRequested() },
        { title: qsTr("Open settings"), shortcut: "",
          available: !backend.busy, run: () => dialog.settingsRequested() }
    ]
    readonly property var matchingCommands: commands.filter(command => command.available
        && command.title.toLocaleLowerCase().includes(term.toLocaleLowerCase()))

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
            backend.search(query.text, hits.length)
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
        onTriggered: backend.search(query.text, 0)
    }
    Connections {
        target: backend
        function onSearchFinished(term, offset, rows, hasMore, error) {
            if (query.text !== term || !dialog.visible) return
            const selected = results.currentIndex
            dialog.hits = offset ? dialog.hits.concat(Array.from(rows)) : Array.from(rows)
            dialog.more = hasMore
            dialog.status = error ? Errors.message(error) : !results.count && dialog.term ? qsTr("No results") : ""
            results.currentIndex = offset && rows.length ? dialog.matchingCommands.length + offset
                                                        : results.count ? Math.max(0, selected) : -1
        }
    }
    contentItem: ColumnLayout {
        SearchInput {
            id: query
            Accessible.name: qsTr("Search and commands")
            objectName: "historyQuery"
            focus: true
            Layout.fillWidth: true
            placeholderText: qsTr("Search conversations or type a command…")
            onTextChanged: {
                dialog.hits = []
                dialog.more = false
                dialog.status = ""
                dialog.term = text.trim()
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
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
        Label { text: dialog.status; visible: text.length > 0; color: Theme.muted }
        ListView {
            id: results
            Layout.fillHeight: true
            Layout.fillWidth: true
            model: dialog.matchingCommands.concat(dialog.term ? dialog.hits : dialog.recent)
            clip: true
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
                    leftPadding: 10
                    topPadding: 5
                    bottomPadding: 3
                    color: Theme.muted
                    font.pixelSize: 12
                }
                ChatRow {
                    width: parent.width
                    rightPadding: 10 + (results.contentHeight > results.height ? results.ScrollBar.vertical.width : 0)
                    hoverEnabled: !down
                    highlighted: entry.ListView.isCurrentItem
                    Accessible.name: entry.modelData.title || qsTr("New conversation")
                    onClicked: dialog.choose(entry.index)
                    contentItem: ColumnLayout {
                        RowLayout {
                            Layout.fillWidth: true
                            Label {
                                Layout.fillWidth: true
                                color: Theme.ink
                                text: entry.modelData.title || qsTr("New conversation")
                                textFormat: Text.PlainText
                                elide: Text.ElideRight
                            }
                            Label {
                                visible: text.length > 0
                                text: entry.command ? entry.modelData.shortcut
                                                    : entry.modelData.date ? Qt.formatDate(entry.modelData.date, Qt.ISODate) : ""
                                font.family: entry.command ? Theme.mono : Theme.sans
                                color: Theme.muted
                            }
                        }
                        Label {
                            Layout.fillWidth: true
                            visible: entry.modelData.sequence >= 0
                            text: (entry.modelData.snippet || "").replace(/\s+/g, " ")
                            textFormat: Text.PlainText
                            elide: Text.ElideRight
                            color: Theme.muted
                        }
                    }
                }
            }
            footer: ChatButton {
                visible: dialog.more
                height: visible ? implicitHeight : 0
                text: qsTr("More results")
                onClicked: dialog.nextPage()
            }
        }
    }
}

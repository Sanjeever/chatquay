import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

SearchPanel {
    id: dialog
    searchField: query
    property var hits: []
    property bool more: false
    property string status: ""
    function choose(index) {
        const hit = results.model[index]
        if (hit && !backend.navigating) {
            close()
            backend.locate(hit.id, hit.sequence ?? -1)
        }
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
    Timer {
        id: debounce
        interval: 160
        onTriggered: backend.search(query.text, 0)
    }
    Connections {
        target: backend
        function onSearchFinished(term, offset, rows, hasMore, error) {
            if (query.text !== term || !dialog.visible) return
            dialog.hits = offset ? dialog.hits.concat(Array.from(rows)) : Array.from(rows)
            dialog.more = hasMore
            dialog.status = error ? Errors.message(error) : !dialog.hits.length && term.trim() ? qsTr("No results") : ""
            results.currentIndex = offset ? offset : rows.length ? 0 : -1
        }
    }
    contentItem: ColumnLayout {
        SearchInput {
            id: query
            Accessible.name: qsTr("Search conversations")
            objectName: "historyQuery"
            focus: true
            Layout.fillWidth: true
            placeholderText: qsTr("Search titles and messages")
            onTextChanged: {
                dialog.hits = []
                dialog.more = false
                dialog.status = ""
                if (text.trim()) debounce.restart()
                else {
                    debounce.stop()
                    results.currentIndex = results.count ? 0 : -1
                }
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
            model: query.text.trim() ? dialog.hits : backend.chats.filter(chat => chat.title).slice(0, 8)
            clip: true
            ScrollBar.vertical: ScrollBar {}
            delegate: ChatRow {
                required property var modelData
                required property int index
                width: results.width
                topPadding: 6
                hoverEnabled: !down
                highlighted: ListView.isCurrentItem
                onClicked: dialog.choose(index)
                contentItem: ColumnLayout {
                    RowLayout {
                        Layout.fillWidth: true
                        Label {
                            Layout.fillWidth: true
                            color: Theme.ink
                            text: modelData.title || qsTr("New conversation")
                            textFormat: Text.PlainText
                            elide: Text.ElideRight
                        }
                        Label { text: modelData.date ? Qt.formatDate(modelData.date, Qt.ISODate) : ""; color: Theme.muted }
                    }
                    Label {
                        Layout.fillWidth: true
                        visible: modelData.sequence >= 0
                        text: (modelData.snippet || "").replace(/\s+/g, " ")
                        textFormat: Text.PlainText
                        elide: Text.ElideRight
                        color: Theme.muted
                    }
                }
            }
            footer: ChatButton {
                visible: dialog.more
                text: qsTr("More results")
                onClicked: dialog.nextPage()
            }
        }
    }
}

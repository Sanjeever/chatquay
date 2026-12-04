import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Sheet {
    id: dialog
    title: qsTr("Search conversations")
    property var hits: []
    property bool more: false
    property string status: ""
    function choose(index) {
        const hit = hits[index]
        if (hit && !backend.navigating) {
            close()
            backend.locate(hit.id, hit.sequence)
        }
    }
    function nextPage() {
        if (more) {
            more = false
            backend.search(query.text, hits.length)
        }
    }
    onAboutToShow: query.clear()
    onOpened: query.forceActiveFocus()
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
        Field {
            id: query
            objectName: "historyQuery"
            focus: true
            Layout.fillWidth: true
            placeholderText: qsTr("Search titles and messages")
            onTextChanged: {
                dialog.hits = []
                dialog.more = false
                dialog.status = ""
                debounce.restart()
            }
            Keys.onDownPressed: {
                if (results.currentIndex + 1 < results.count) results.incrementCurrentIndex()
                else dialog.nextPage()
            }
            Keys.onUpPressed: if (results.currentIndex > 0) results.decrementCurrentIndex()
            onAccepted: dialog.choose(results.currentIndex)
        }
        Label { text: dialog.status; visible: text.length > 0; color: Theme.muted }
        ListView {
            id: results
            Layout.fillHeight: true
            Layout.fillWidth: true
            model: dialog.hits
            clip: true
            ScrollBar.vertical: ScrollBar {}
            delegate: ItemDelegate {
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
                            text: modelData.title || qsTr("New conversation")
                            textFormat: Text.PlainText
                            elide: Text.ElideRight
                        }
                        Label { text: Qt.formatDate(modelData.date, Qt.ISODate); color: Theme.muted }
                    }
                    Label {
                        Layout.fillWidth: true
                        visible: modelData.sequence >= 0
                        text: modelData.snippet.replace(/\s+/g, " ")
                        textFormat: Text.PlainText
                        elide: Text.ElideRight
                        color: Theme.muted
                    }
                }
            }
            footer: WorkspaceButton {
                visible: dialog.more
                text: qsTr("More results")
                onClicked: dialog.nextPage()
            }
        }
    }
}

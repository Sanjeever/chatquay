import QtQuick
import QtQuick.Controls

Flickable {
    id: history
    required property bool following
    required property int highlightedSequence
    readonly property alias count: messages.count
    signal followRequested(bool enabled)
    signal editRequested(int seq, string value, var files)
    signal regenerateRequested(int seq)
    signal deleteRequested(int seq)
    signal forkRequested(int seq)
    signal answerRequested()

    objectName: "messageList"
    visible: count > 0
    contentHeight: rows.height + rows.y + 18
    contentWidth: width
    flickableDirection: Flickable.VerticalFlick
    boundsBehavior: Flickable.StopAtBounds
    clip: true
    layer.enabled: GraphicsInfo.api === GraphicsInfo.Software && contentHeight > height

    function scrollToLatest() {
        if (following && !backend.hasNewer)
            contentY = Math.max(0, contentHeight - height)
    }
    function showMessage(index: int, center: bool) {
        rows.forceLayout()
        const row = messages.itemAt(index)
        if (!row) return
        const y = rows.y + row.y + (center ? (row.height - height) / 2 : 0)
        contentY = Math.max(0, Math.min(y, contentHeight - height))
        rememberAnchor()
    }
    property Item anchorRow
    // Keep the last two tall replies while the reader moves across their boundary.
    property Item recentReply
    property Item previousReply
    property real anchorOffset: 0
    function rememberAnchor() {
        if (following || bar.pressed) {
            anchorRow = null
            return
        }
        const y = contentY - rows.y
        const row = rows.childAt(1, y) || rows.childAt(1, y + rows.spacing)
        anchorRow = row
        if (row) anchorOffset = row.y - contentY
    }
    function restoreAnchor() {
        if (!following && anchorRow && !bar.pressed)
            contentY = Math.max(0, Math.min(anchorRow.y - anchorOffset, contentHeight - height))
    }
    Connections {
        target: history.anchorRow
        function onYChanged() { Qt.callLater(history.restoreAnchor) }
    }
    onContentYChanged: rememberAnchor()
    onFollowingChanged: rememberAnchor()
    onMovementStarted: followRequested(false)
    onMovementEnded: followRequested(atYEnd && !backend.hasNewer)
    onContentHeightChanged: if (following) Qt.callLater(scrollToLatest)
    onHeightChanged: if (following) Qt.callLater(scrollToLatest)
    ScrollBar.vertical: ThinScrollBar {
        id: bar
        objectName: "messageScrollBar"
        parent: history.parent
        anchors { top: history.top; bottom: history.bottom; right: parent.right; rightMargin: 2 }
        visible: history.visible && size < 1
        onPressedChanged: {
            history.followRequested(!pressed && history.atYEnd && !backend.hasNewer)
            history.rememberAnchor()
        }
    }

    // Measure one offscreen message at a time. A slot keeps its actual height
    // when its editor is released, so scrolling never replaces measured extents with estimates.
    property int measureIndex: 0
    function advanceMeasurement() {
        let index = measureIndex
        while (index < count) {
            const slot = messages.itemAt(index)
            if (!slot || slot.measuredWidth !== width) break
            ++index
        }
        measureIndex = index
    }
    onWidthChanged: measureIndex = 0
    Column {
        id: rows
        y: 24
        width: history.width
        spacing: 28
        ChatButton {
            anchors.horizontalCenter: parent.horizontalCenter
            visible: backend.hasOlder
            text: qsTr("Load earlier messages")
            enabled: !backend.navigating
            onClicked: { history.followRequested(false); backend.older() }
        }
        Repeater {
            id: messages
            model: backend.messages
            onItemAdded: (index, item) => {
                if (index < history.measureIndex) history.measureIndex = index
                Qt.callLater(history.advanceMeasurement)
            }
            onItemRemoved: (index, item) => {
                if (index < history.measureIndex) history.measureIndex = index
                Qt.callLater(history.advanceMeasurement)
            }
            delegate: Loader {
                id: slot
                objectName: "messageSlot"
                required property var model
                required property int index
                width: history.width
                property real measuredHeight: 0
                property real measuredWidth: -1
                property bool positioned: false
                property bool reasoningOpen: false
                property bool toolsOpen: false
                height: measuredHeight || 76
                readonly property real viewportTop: history.contentY - rows.y
                readonly property bool nearViewport: y + height >= viewportTop - 200 && y <= viewportTop + history.height + 200
                readonly property bool readingTallReply: nearViewport && positioned && measuredWidth === width
                        && height > history.height && model.author === 2
                onReadingTallReplyChanged: {
                    if (readingTallReply && history.recentReply !== slot) {
                        history.previousReply = history.recentReply
                        history.recentReply = slot
                    }
                }
                active: positioned && width > 0 && (nearViewport || index === history.measureIndex
                        || model.streaming || history.recentReply === slot || history.previousReply === slot)
                Component.onCompleted: Qt.callLater(() => {
                    rows.forceLayout()
                    positioned = true
                })
                sourceComponent: MessageView {
                    id: view
                    function reportHeight() {
                        if (!slot || slot.item !== view || !layoutReady || width !== slot.width || implicitHeight <= 0) return
                        slot.measuredHeight = measureHeight()
                        slot.measuredWidth = width
                        if (slot.index === history.measureIndex) Qt.callLater(history.advanceMeasurement)
                    }
                    Component.onCompleted: Qt.callLater(reportHeight)
                    onImplicitHeightChanged: Qt.callLater(reportHeight)
                    onLayoutReadyChanged: Qt.callLater(reportHeight)
                    onWidthChanged: Qt.callLater(reportHeight)
                    width: slot.width
                    author: slot.model.author
                    body: slot.model.body
                    thought: slot.model.thought
                    toolDetails: slot.model.toolDetails
                    documents: slot.model.documents
                    attachmentRefs: slot.model.attachmentRefs
                    images: slot.model.images
                    sequence: slot.model.sequence
                    streaming: slot.model.streaming
                    tokens: slot.model.tokens
                    replyModel: slot.model.replyModel
                    following: history.following
                    highlighted: sequence === history.highlightedSequence
                    canAnswer: author === 1 && !backend.hasNewer && slot.index === history.count - 1 && !backend.generating
                    reasoningExpanded: slot.reasoningOpen
                    toolsExpanded: slot.toolsOpen
                    onReasoningExpandedChanged: slot.reasoningOpen = reasoningExpanded
                    onToolsExpandedChanged: slot.toolsOpen = toolsExpanded
                    onEditRequested: (seq, value, files) => history.editRequested(seq, value, files)
                    onRegenerateRequested: seq => history.regenerateRequested(seq)
                    onDeleteRequested: seq => history.deleteRequested(seq)
                    onForkRequested: seq => history.forkRequested(seq)
                    onAnswerRequested: history.answerRequested()
                }
            }
        }
        ChatButton {
            anchors.horizontalCenter: parent.horizontalCenter
            visible: backend.hasNewer
            enabled: !backend.navigating
            text: qsTr("Load later messages")
            onClicked: backend.newer()
        }
    }
}

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

FocusScope {
    id: row
    required property int author
    required property string body
    required property string thought
    required property string toolDetails
    required property var documents
    required property var attachmentRefs
    required property var images
    required property int sequence
    required property bool streaming
    required property int tokens
    required property string replyModel
    HoverHandler { id: rowHover }
    property Item copiedButton
    function copy(value, button) {
        backend.copyText(value)
        copiedButton = button
        copiedTimer.restart()
    }
    Timer { id: copiedTimer; interval: 1000; onTriggered: row.copiedButton = null }
    property bool highlighted
    property bool following: true
    property bool keepPlain: false
    onFollowingChanged: {
        if (following) keepPlain = false
        else if (streaming) keepPlain = true
    }
    onStreamingChanged: keepPlain = streaming && !following
    property bool canAnswer
    readonly property bool layoutReady: author !== 2 || !body || streaming || keepPlain
                                        || (bodyLoader.item && bodyLoader.item.ready)
    property alias reasoningExpanded: reasoning.checked
    property alias toolsExpanded: tools.checked
    signal editRequested(int seq, string value, var files)
    signal regenerateRequested(int seq)
    signal deleteRequested(int seq)
    signal forkRequested(int seq)
    signal answerRequested()
    readonly property bool outgoing: author === 1
    implicitHeight: column.implicitHeight + (outgoing ? 20 : 0)
    function measureHeight() {
        if (bodyLoader.item) bodyLoader.item.ensurePolished()
        column.ensurePolished()
        return Math.ceil(implicitHeight)
    }
    TextMetrics {
        id: measure
        text: row.outgoing && row.body.length < 100 ? row.body : ""
        font.family: Theme.sans
        font.pixelSize: Theme.bodySize
    }
    Rectangle {
        anchors.fill: parent
        visible: row.highlighted
        color: "transparent"
        border.color: Theme.accent
        border.width: 2
        radius: 8
        z: 1
    }
    Rectangle {
        id: bubble
        visible: row.outgoing
        anchors {
            right: parent.right
            top: parent.top
            bottom: parent.bottom
        }
        width: column.width + 28
        radius: Theme.floatingRadius
        color: Theme.userMessage
        border.width: 1
        border.color: Theme.line
    }
    ChatButton {
        anchors { right: bubble.left; rightMargin: 4; verticalCenter: bubble.verticalCenter }
        visible: row.outgoing
        selected: !!row.actionsMenu?.visible
        opacity: rowHover.hovered || visualFocus || selected ? 1 : 0
        Behavior on opacity {
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
        }
        glyph: "more"
        hint: qsTr("Message actions")
        enabled: !backend.busy
        onClicked: row.openActions(this)
    }
    property ActionMenu actionsMenu
    function openActions(anchor: Item) {
        if (!actionsMenu) actionsMenu = actionsComponent.createObject(row)
        actionsMenu.openFor(anchor, row.outgoing)
    }
    Component {
        id: actionsComponent
        ActionMenu {
            PopupRow { glyph: "copy"; text: qsTr("Copy"); onTriggered: backend.copyText(row.body) }
            PopupRow {
                glyph: "edit"
                text: qsTr("Edit and resend")
                visible: row.outgoing
                height: visible ? implicitHeight : 0
                onTriggered: row.editRequested(row.sequence, row.body, row.attachmentRefs)
            }
            PopupRow {
                glyph: "retry"
                text: qsTr("Regenerate")
                visible: row.author === 2
                height: visible ? implicitHeight : 0
                onTriggered: row.regenerateRequested(row.sequence)
            }
            PopupRow { glyph: "chat"; text: qsTr("New conversation from here"); onTriggered: row.forkRequested(row.sequence) }
            MenuDivider {}
            PopupRow { glyph: "trash"; destructive: true; text: qsTr("Delete from here"); onTriggered: row.deleteRequested(row.sequence) }
        }
    }
    ColumnLayout {
        id: column
        x: row.outgoing ? row.width - width - 14 : 0
        y: row.outgoing ? 10 : 0
        width: row.outgoing ? Math.min(row.width * 0.84 - 28, row.body.length < 100 && !row.images.length && !row.documents.length ? Math.max(16, measure.advanceWidth + 4, row.canAnswer ? answerButton.implicitWidth : 0) : row.width) : row.width
        spacing: 6
        RowLayout {
            visible: !row.outgoing
            Layout.fillWidth: true
            spacing: 8
            Label {
                text: row.author === 2 ? row.replyModel || qsTr("Assistant") : row.author === 0 ? qsTr("System") : qsTr("Tool")
                textFormat: Text.PlainText
                elide: Text.ElideMiddle
                Layout.maximumWidth: Math.max(120, column.width - 140)
                font.family: Theme.mono
                font.weight: Font.Medium
                font.pixelSize: 11
                color: Theme.muted
            }
            Label {
                visible: !row.streaming && row.tokens > 0
                text: "·  " + qsTr("%1 tokens").arg(row.tokens)
                textFormat: Text.PlainText
                font.family: Theme.mono
                font.pixelSize: 11
                color: Theme.placeholder
            }
            Item { Layout.fillWidth: true }
        }
        DisclosureButton {
            id: reasoning
            visible: row.thought.length > 0
            text: qsTr("Reasoning")
        }
        Rectangle {
            visible: reasoning.visible && reasoning.checked
            Layout.fillWidth: true
            implicitHeight: thoughtBody.implicitHeight + 18
            radius: Theme.controlRadius
            color: Theme.subtleFill
            border.width: 1
            border.color: Theme.line
            Rectangle {
                anchors { left: parent.left; top: parent.top; bottom: parent.bottom; margins: 8 }
                width: 2
                radius: 1
                color: Theme.hoverLine
            }
            TextEdit {
                id: thoughtBody
                anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: 18; rightMargin: 12; topMargin: 9 }
                text: parent.visible ? row.thought : ""
                textFormat: TextEdit.PlainText
                readOnly: true
                selectByMouse: true
                wrapMode: TextEdit.Wrap
                font.family: Theme.sans
                font.pixelSize: 13
                color: Theme.secondaryInk
            }
        }
        Loader {
            id: bodyLoader
            visible: row.body.length > 0
            Layout.fillWidth: true
            Layout.minimumWidth: 0
            Layout.maximumWidth: column.width
            sourceComponent: row.author === 2 ? formatted : plain
            Component {
                id: plain
                TextEdit {
                    text: row.body
                    textFormat: TextEdit.PlainText
                    readOnly: true
                    wrapMode: TextEdit.Wrap
                    selectByMouse: true
                    color: Theme.ink
                    font.family: Theme.sans
                    font.pixelSize: Theme.bodySize
                }
            }
            Component {
                id: formatted
                TextEdit {
                    id: formattedText
                    objectName: "formattedMessage"
                    palette.link: Theme.link
                    activeFocusOnTab: true
                    rightPadding: 38
                    readOnly: true
                    selectByMouse: true
                    wrapMode: TextEdit.Wrap
                    color: Theme.ink
                    font.family: Theme.sans
                    font.pixelSize: Theme.bodySize
                    property string markdown: row.body
                    property bool dark: Theme.dark
                    readonly property bool live: row.streaming || row.keepPlain
                    readonly property real renderScale: Screen.devicePixelRatio
                    readonly property real readingWidth: row.width - rightPadding
                    property bool initialized: false
                    property bool layoutComplete: false
                    readonly property bool ready: layoutComplete && !settle.running && !streamFrame.running
                    property int seen: 0
                    function paintReply() {
                        layoutComplete = false
                        if (readingWidth > 0)
                            renderer.render(textDocument, markdown, dark, readingWidth, renderScale, live)
                    }
                    function updateReply() {
                        if (!initialized) return
                        if (live) {
                            renderer.appendLive(textDocument, markdown)
                            const delta = markdown.slice(Math.max(0, seen - 2))
                            if (row.following && !settle.running && (/[$\x60~]/.test(delta) || delta.includes("\\]"))) settle.start()
                        } else paintReply()
                        seen = markdown.length
                    }
                    FrameAnimation {
                        id: streamFrame
                        onTriggered: {
                            stop()
                            formattedText.updateReply()
                        }
                    }
                    Timer {
                        id: settle
                        interval: 120
                        onTriggered: if (!formattedText.live || row.following) formattedText.paintReply()
                    }
                    Connections {
                        target: row
                        function onFollowingChanged() {
                            if (row.following && formattedText.live) settle.restart()
                            else if (formattedText.live) renderer.pause()
                        }
                    }
                    Markdown {
                        id: renderer
                        onFormatted: formattedText.refreshCopyTarget()
                        onLayoutReady: formattedText.layoutComplete = true
                    }
                    HoverHandler { id: codeHover }
                    property int hoverTarget: -1
                    readonly property point pointer: codeHover.point.position
                    function trackPointer() {
                        // Keep the source under the pointer when crossing into the action gutter.
                        if (copyCode.visible && pointer.x >= width - rightPadding
                                && pointer.y >= copyCode.y && pointer.y < copyCode.y + copyCode.height) return
                        hoverTarget = positionAt(pointer.x, pointer.y)
                    }
                    onPointerChanged: trackPointer()
                    readonly property int codePosition: codeHover.hovered || copyCode.hovered ? hoverTarget : cursorPosition
                    property string objectSource
                    property bool overCode
                    function refreshCopyTarget() {
                        objectSource = renderer.renderedSourceAt(textDocument, codePosition)
                        overCode = renderer.isCodePosition(textDocument, codePosition)
                    }
                    onCodePositionChanged: if (initialized) refreshCopyTarget()
                    ChatButton {
                        id: copyCode
                        objectName: "copyCodeButton"
                        anchors.right: parent.right
                        readonly property int position: formattedText.codePosition
                        visible: (codeHover.hovered || formattedText.activeFocus || activeFocus || hovered)
                                 && (formattedText.objectSource.length > 0 || formattedText.overCode)
                        y: {
                            if (!visible || position < 0 || position > formattedText.length) return 0
                            const line = formattedText.positionToRectangle(position)
                            return Math.max(0, Math.min(formattedText.height - height, line.y + (line.height - height) / 2))
                        }
                        implicitHeight: 30
                        framed: true
                        glyphSize: 14
                        glyph: row.copiedButton === this ? "check" : "copy"
                        confirmed: row.copiedButton === this
                        hint: formattedText.objectSource ? qsTr("Copy source") : qsTr("Copy code block")

                        onClicked: row.copy(formattedText.objectSource || renderer.codeAt(formattedText.textDocument, position), this)
                    }
                    property ActionMenu codeMenu
                    function openCodeMenu(position) {
                        const original = renderer.renderedSourceAt(textDocument, position)
                        const code = original || renderer.codeAt(textDocument, position)
                        if (!code.length) return
                        if (!codeMenu) codeMenu = codeMenuComponent.createObject(formattedText)
                        codeMenu.rendered = !!original
                        codeMenu.code = code
                        codeMenu.popup()
                    }
                    TapHandler {
                        acceptedButtons: Qt.RightButton
                        onTapped: point => formattedText.openCodeMenu(formattedText.positionAt(point.position.x, point.position.y))
                    }
                    Keys.onMenuPressed: openCodeMenu(cursorPosition)
                    Component {
                        id: codeMenuComponent
                        ActionMenu {
                            id: context
                            property string code
                            property bool rendered
                            PopupRow { glyph: "copy"; text: context.rendered ? qsTr("Copy source") : qsTr("Copy code block"); onTriggered: backend.copyText(context.code) }
                        }
                    }
                    Component.onCompleted: { initialized = true; updateReply() }
                    onMarkdownChanged: {
                        if (initialized && live) streamFrame.start()
                        else updateReply()
                    }
                    onLiveChanged: {
                        streamFrame.stop()
                        updateReply()
                    }
                    onDarkChanged: if (initialized) {
                        if (live) settle.restart()
                        else paintReply()
                    }
                    onReadingWidthChanged: {
                        if (!initialized || readingWidth <= 0) return
                        if (!layoutComplete && !live) paintReply()
                        else if (/[$]|mermaid|\\\[/i.test(markdown)) settle.restart()
                    }
                    onRenderScaleChanged: if (initialized) settle.restart()
                    onLinkActivated: link => backend.openLink(link)
                }
            }
        }
        Repeater {
            model: row.documents
            Label {
                required property string modelData
                text: modelData
                textFormat: Text.PlainText
                elide: Text.ElideMiddle
                Layout.fillWidth: true
            }
        }
        Repeater {
            model: row.images
            Image {
                required property string modelData
                source: modelData
                sourceSize.width: 640
                sourceSize.height: 480
                asynchronous: true
                cache: false
                fillMode: Image.PreserveAspectFit
                Layout.preferredWidth: Math.min(320, row.width)
                Layout.preferredHeight: Math.min(240, implicitHeight)
            }
        }
        ChatButton {
            id: answerButton
            visible: row.canAnswer
            text: qsTr("Answer with selected model")
            enabled: !backend.busy
            onClicked: row.answerRequested()
        }
        DisclosureButton {
            id: tools
            visible: row.toolDetails.length > 0
            text: qsTr("Tools")
        }
        Rectangle {
            visible: tools.visible && tools.checked
            Layout.fillWidth: true
            implicitHeight: toolsBody.implicitHeight + 18
            radius: Theme.controlRadius
            color: Theme.subtleFill
            border.width: 1
            border.color: Theme.line
            Rectangle {
                anchors { left: parent.left; top: parent.top; bottom: parent.bottom; margins: 8 }
                width: 2
                radius: 1
                color: Theme.hoverLine
            }
            TextEdit {
                id: toolsBody
                anchors { left: parent.left; right: parent.right; top: parent.top; leftMargin: 18; rightMargin: 12; topMargin: 9 }
                text: parent.visible ? row.toolDetails : ""
                textFormat: TextEdit.PlainText
                readOnly: true
                selectByMouse: true
                wrapMode: TextEdit.Wrap
                font.family: Theme.mono
                font.pixelSize: 12
                color: Theme.secondaryInk
            }
        }
        RowLayout {
            visible: !row.outgoing
            Layout.minimumHeight: 30
            spacing: 4
            ChatButton {
                visible: !row.streaming && row.body.length > 0
                opacity: rowHover.hovered || row.activeFocus || visualFocus || row.copiedButton === this ? 1 : 0
                Behavior on opacity {
                    enabled: DesktopStyle.animationsEnabled
                    NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
                }
                glyph: row.copiedButton === this ? "check" : "copy"
                confirmed: row.copiedButton === this
                glyphSize: 14
                implicitHeight: 30
                hint: qsTr("Copy")

                onClicked: row.copy(row.body, this)
            }
            ChatButton {
                visible: !row.streaming
                opacity: rowHover.hovered || row.activeFocus || visualFocus || selected ? 1 : 0
                Behavior on opacity {
                    enabled: DesktopStyle.animationsEnabled
                    NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
                }
                enabled: !backend.busy
                glyph: "more"

                implicitHeight: 30
                hint: qsTr("Message actions")
                selected: !!row.actionsMenu?.visible
                onClicked: row.openActions(this)
            }
            PulseDot {
                visible: row.streaming
                running: visible
                color: Theme.ink
            }
            Label {
                visible: row.streaming
                text: qsTr("Generating…")
                color: Theme.muted
                font.family: Theme.mono
                font.pixelSize: 11
            }
        }
    }
}

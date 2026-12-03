import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

ColumnLayout {
    id: row
    required property int author
    required property string body
    required property string thought
    required property string toolDetails
    required property var documents
    required property var images
    required property int sequence
    required property bool streaming
    required property int tokens
    signal editRequested(int seq, string value)
    signal regenerateRequested(int seq)
    signal deleteRequested(int seq)
    spacing: 5
    ListView.onPooled: {
        reasoning.checked = false;
        tools.checked = false;
    }
    RowLayout {
        Layout.fillWidth: true
        Label {
            text: row.author === 1 ? qsTr("You") : row.author === 2 ? qsTr("Assistant") : row.author === 0 ? qsTr("System") : qsTr("Tool")
            font.weight: Font.DemiBold
        }
        Label {
            visible: row.tokens > 0
            text: qsTr("%1 tokens").arg(row.tokens)
            opacity: 0.65
        }
        Item {
            Layout.fillWidth: true
        }
        ToolButton {
            text: "•••"
            Accessible.name: qsTr("Message actions")
            enabled: !backend.busy
            onClicked: menu.popup()
            Menu {
                id: menu
                MenuItem {
                    text: qsTr("Copy")
                    onTriggered: backend.copyText(row.body)
                }
                MenuItem {
                    text: qsTr("Edit and resend")
                    visible: row.author === 1
                    height: visible ? implicitHeight : 0
                    onTriggered: row.editRequested(row.sequence, row.body)
                }
                MenuItem {
                    text: qsTr("Regenerate")
                    visible: row.author === 2
                    height: visible ? implicitHeight : 0
                    onTriggered: row.regenerateRequested(row.sequence)
                }
                MenuItem {
                    text: qsTr("Delete from here")
                    onTriggered: row.deleteRequested(row.sequence)
                }
            }
        }
    }
    ToolButton {
        id: reasoning
        visible: row.thought.length > 0
        checkable: true
        text: qsTr("Reasoning")
    }
    TextEdit {
        visible: reasoning.visible && reasoning.checked
        Layout.fillWidth: true
        text: visible ? row.thought : ""
        textFormat: TextEdit.PlainText
        readOnly: true
        selectByMouse: true
        wrapMode: TextEdit.Wrap
        color: palette.text
    }
    Loader {
        Layout.fillWidth: true
        sourceComponent: row.streaming || row.author !== 2 ? plain : formatted
        Component {
            id: plain
            TextEdit {
                property string content: row.body
                property int displayed: 0
                function updateText() {
                    if (row.streaming && content.length >= displayed)
                        insert(length, content.slice(displayed));
                    else
                        text = content;
                    displayed = content.length;
                }
                onContentChanged: updateText()
                Component.onCompleted: updateText()
                textFormat: TextEdit.PlainText
                readOnly: true
                wrapMode: TextEdit.Wrap
                selectByMouse: true
                color: palette.text
            }
        }
        Component {
            id: formatted
            TextEdit {
                id: formattedText
                objectName: "formattedMessage"
                readOnly: true
                selectByMouse: true
                wrapMode: TextEdit.Wrap
                color: palette.text
                property string markdown: row.body
                Markdown {
                    id: renderer
                }
                Component.onCompleted: renderer.render(textDocument, markdown)
                onMarkdownChanged: if (renderer)
                    renderer.render(textDocument, markdown)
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
    ToolButton {
        id: tools
        visible: row.toolDetails.length > 0
        checkable: true
        text: qsTr("Tools")
    }
    TextEdit {
        visible: tools.visible && tools.checked
        Layout.fillWidth: true
        text: visible ? row.toolDetails : ""
        textFormat: TextEdit.PlainText
        readOnly: true
        selectByMouse: true
        wrapMode: TextEdit.Wrap
        color: palette.text
    }
}

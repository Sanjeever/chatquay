import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Sheet {
    id: panel
    objectName: "settingsDialog"
    modal: true
    title: qsTr("Settings")
    property int section: 0
    readonly property bool providerTab: section === 0
    readonly property var names: [qsTr("Providers"), qsTr("Assistants"), qsTr("Preferences")]
    function initialize() {
        const s = backend.settings;
        lang.currentIndex = s.language === "zh-CN" ? 1 : 0;
        theme.currentIndex = Math.max(0, ["system", "light", "dark"].indexOf(s.theme));
        search.currentIndex = Math.max(0, ["", "tavily", "brave"].indexOf(s.web_search_provider));
        searchKey.clear();
        mcp.checked = s.mcp_enabled === "true";
        command.text = s.mcp_command || "";
        args.text = JSON.parse(s.mcp_arguments_json || "[]").join("\n");
    }
    onOpened: initialize()
    contentItem: ColumnLayout {
        spacing: 16
        RowLayout {
            Layout.fillWidth: true
            spacing: 4
            Repeater {
                model: panel.names
                WorkspaceButton {
                    required property string modelData
                    required property int index
                    text: modelData
                    glyph: ["plug", "person", "settings"][index]
                    selected: panel.section === index
                    onClicked: panel.section = index
                }
            }
            Item { Layout.fillWidth: true }
        }
        Rectangle { Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
        ColumnLayout {
            visible: panel.section < 2
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 12
            RowLayout {
                visible: profiles.count > 0
                Layout.fillWidth: true
                Label { text: panel.names[panel.section]; font.pixelSize: 17; font.weight: Font.DemiBold; Layout.fillWidth: true }
                WorkspaceButton {
                    enabled: !backend.busy
                    glyph: "plus"
                    framed: true
                    text: panel.providerTab ? qsTr("Add provider") : qsTr("Add assistant")
                    onClicked: editor.edit(panel.providerTab, {})
                }
            }
            Item {
                Layout.fillHeight: true
                Layout.fillWidth: true
                ColumnLayout {
                    visible: profiles.count === 0
                    anchors.centerIn: parent
                    spacing: 14
                    Rectangle {
                        Layout.alignment: Qt.AlignHCenter
                        implicitWidth: 44; implicitHeight: 44; radius: 12; color: Theme.selected
                        Glyph { anchors.centerIn: parent; width: 23; height: 23; ink: Theme.accent; name: panel.providerTab ? "plug" : "person" }
                    }
                    Label {
                        Layout.alignment: Qt.AlignHCenter
                        font.pixelSize: 17
                        font.weight: Font.DemiBold
                        text: panel.providerTab ? qsTr("No providers yet") : qsTr("No assistants yet")
                    }
                    WorkspaceButton {
                        Layout.alignment: Qt.AlignHCenter
                        glyph: "plus"
                        primary: true
                        enabled: !backend.busy
                        text: panel.providerTab ? qsTr("Add provider") : qsTr("Add assistant")
                        onClicked: editor.edit(panel.providerTab, {})
                    }
                }
                ListView {
                    id: profiles
                    visible: count > 0
                    anchors.fill: parent
                    model: panel.providerTab ? backend.providers : backend.assistants
                    clip: true
                    spacing: 7
                    ScrollBar.vertical: ScrollBar {}
                    delegate: Rectangle {
                        required property var modelData
                        width: profiles.width
                        height: 62
                        radius: 9
                        color: Theme.surface
                        border.color: Theme.line
                        RowLayout {
                            anchors.fill: parent
                            anchors.margins: 12
                            spacing: 12
                            Glyph { name: panel.providerTab ? "plug" : "person"; ink: Theme.accent }
                            ColumnLayout {
                                Layout.fillWidth: true
                                spacing: 2
                                Label { text: modelData.name; textFormat: Text.PlainText; elide: Text.ElideRight; Layout.fillWidth: true; font.weight: Font.DemiBold }
                                Label {
                                    text: panel.providerTab ? modelData.default_model || "" : modelData.model || qsTr("Current provider")
                                    color: Theme.muted
                                    font.pixelSize: 12
                                    textFormat: Text.PlainText
                                    elide: Text.ElideRight
                                    Layout.fillWidth: true
                                }
                            }
                            WorkspaceButton { glyph: "edit"; hint: qsTr("Edit"); enabled: !backend.busy; onClicked: editor.edit(panel.providerTab, modelData) }
                            WorkspaceButton {
                                glyph: "trash"; hint: qsTr("Delete"); enabled: !backend.busy
                                onClicked: { remove.profileId = modelData.id; remove.open() }
                            }
                        }
                    }
                }
            }
        }
        ScrollView {
            id: preferences
            visible: panel.section === 2
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            contentWidth: availableWidth
            GridLayout {
                width: preferences.availableWidth
                columns: 2
                columnSpacing: 18
                rowSpacing: 12
                Label { text: qsTr("Language") }
                Choice { id: lang; Layout.fillWidth: true; model: ["English", "简体中文"] }
                Label { text: qsTr("Theme") }
                Choice { id: theme; Layout.fillWidth: true; model: [qsTr("System"), qsTr("Light"), qsTr("Dark")] }
                Rectangle { Layout.columnSpan: 2; Layout.fillWidth: true; implicitHeight: 1; color: Theme.line; Layout.topMargin: 5; Layout.bottomMargin: 5 }
                Label { text: qsTr("Web search") }
                Choice { id: search; Layout.fillWidth: true; model: [qsTr("Off"), "Tavily", "Brave"]; onActivated: searchKey.clear() }
                Label { visible: search.currentIndex > 0; text: qsTr("New API key") }
                Field { id: searchKey; visible: search.currentIndex > 0; Layout.fillWidth: true; echoMode: TextInput.Password }
                CheckBox { id: mcp; Layout.columnSpan: 2; text: qsTr("Enable local MCP server") }
                Label { visible: mcp.checked; text: qsTr("Executable") }
                Field { id: command; visible: mcp.checked; Layout.fillWidth: true }
                Label { visible: mcp.checked; text: qsTr("Arguments"); Layout.alignment: Qt.AlignTop }
                NotesField { id: args; visible: mcp.checked; Layout.fillWidth: true; placeholderText: qsTr("Arguments, one per line") }
            }
        }
        Label { visible: backend.error.length > 0; text: Errors.message(backend.error); color: Theme.danger; wrapMode: Text.Wrap; Layout.fillWidth: true }
        WorkspaceButton {
            Layout.alignment: Qt.AlignRight
            visible: panel.section === 2
            text: qsTr("Save")
            primary: true
            enabled: !backend.busy
            onClicked: backend.preferences({
                        language: lang.currentIndex === 1 ? "zh-CN" : "en-US",
                        theme: ["system", "light", "dark"][theme.currentIndex],
                        web_search_provider: ["", "tavily", "brave"][search.currentIndex],
                        mcp_enabled: mcp.checked ? "true" : "false",
                        mcp_command: command.text,
                        mcp_arguments_json: JSON.stringify(args.text.length ? args.text.split("\n") : [])
                    }, searchKey.text)
        }
    }
    Connections {
        target: backend
        function onSaved() {
            searchKey.clear();
            if (panel.section === 2)
                panel.close();
        }
    }
    ProfileDialog {
        id: editor
        anchors.centerIn: parent
        width: Math.min(540, panel.width - 24)
        height: Math.min(570, panel.height - 16)
    }
    Dialog {
        id: remove
        property string profileId
        modal: true
        anchors.centerIn: parent
        title: panel.providerTab ? qsTr("Delete this provider?") : qsTr("Delete this assistant?")
        standardButtons: Dialog.Ok | Dialog.Cancel
        onAccepted: backend.removeProfile(panel.providerTab, profileId)
    }
}

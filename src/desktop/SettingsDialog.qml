import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Dialog {
    id: panel
    objectName: "settingsDialog"
    modal: true
    title: qsTr("Settings")
    standardButtons: Dialog.Close
    property bool providerTab: tabs.currentIndex === 0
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
        TabBar {
            id: tabs
            Layout.fillWidth: true
            TabButton {
                text: qsTr("Providers")
            }
            TabButton {
                text: qsTr("Assistants")
            }
            TabButton {
                text: qsTr("Preferences")
            }
        }
        ColumnLayout {
            visible: tabs.currentIndex < 2
            Layout.fillHeight: true
            Layout.fillWidth: true
            Button {
                enabled: !backend.busy
                text: panel.providerTab ? qsTr("Add provider") : qsTr("Add assistant")
                onClicked: editor.edit(panel.providerTab, {})
            }
            ListView {
                id: profiles
                clip: true
                Layout.fillHeight: true
                Layout.fillWidth: true
                model: panel.providerTab ? backend.providers : backend.assistants
                delegate: RowLayout {
                    required property var modelData
                    width: profiles.width
                    Label {
                        text: modelData.name
                        textFormat: Text.PlainText
                        Layout.fillWidth: true
                        elide: Text.ElideRight
                    }
                    Button {
                        text: qsTr("Edit")
                        enabled: !backend.busy
                        onClicked: editor.edit(panel.providerTab, modelData)
                    }
                    Button {
                        text: qsTr("Delete")
                        enabled: !backend.busy
                        onClicked: {
                            remove.profileId = modelData.id;
                            remove.open();
                        }
                    }
                }
            }
        }
        ScrollView {
            visible: tabs.currentIndex === 2
            Layout.fillHeight: true
            Layout.fillWidth: true
            contentWidth: availableWidth
            ColumnLayout {
                width: parent.width
                Label {
                    text: qsTr("Language")
                }
                ComboBox {
                    id: lang
                    model: ["English", "简体中文"]
                }
                Label {
                    text: qsTr("Theme")
                }
                ComboBox {
                    id: theme
                    model: [qsTr("System"), qsTr("Light"), qsTr("Dark")]
                }
                Label {
                    text: qsTr("Web search")
                }
                ComboBox {
                    id: search
                    model: [qsTr("Off"), "Tavily", "Brave"]
                    onActivated: searchKey.clear()
                }
                TextField {
                    id: searchKey
                    visible: search.currentIndex > 0
                    Layout.fillWidth: true
                    echoMode: TextInput.Password
                    placeholderText: qsTr("New API key")
                }
                CheckBox {
                    id: mcp
                    text: qsTr("Enable local MCP server")
                }
                TextField {
                    id: command
                    visible: mcp.checked
                    Layout.fillWidth: true
                    placeholderText: qsTr("Executable")
                }
                TextArea {
                    id: args
                    visible: mcp.checked
                    Layout.fillWidth: true
                    placeholderText: qsTr("Arguments, one per line")
                }
                Button {
                    text: qsTr("Save")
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
        }
        Label {
            text: Errors.message(backend.error)
            visible: backend.error.length > 0
            wrapMode: Text.Wrap
            Layout.fillWidth: true
        }
    }
    Connections {
        target: backend
        function onSaved() {
            searchKey.clear();
            if (tabs.currentIndex === 2)
                panel.close();
        }
    }
    ProfileDialog {
        id: editor
        anchors.centerIn: parent
        width: Math.min(540, panel.width - 24)
        height: panel.height - 16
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

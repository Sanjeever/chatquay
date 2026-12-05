import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

Sheet {
    id: panel
    objectName: "settingsDialog"
    property bool editing: false
    property bool onboarding: false
    property string selectedProfile
    closePolicy: Popup.CloseOnEscape
    title: editing ? editor.title : qsTr("Settings")
    actions.visible: !editing && section !== 2
    function editProfile(provider, record) {
        editing = true
        editor.edit(provider, record)
    }
    function addFirstProvider() {
        section = 0
        onboarding = true
        open()
        editProfile(true, {})
    }
    function leaveEditor() {
        editor.clearKey()
        if (onboarding) close()
        else {
            editing = false
            profiles.forceActiveFocus()
        }
    }
    onClosed: {
        editor.clearKey()
        searchKey.clear()
        editing = false
        onboarding = false
    }
    property int section: 0
    readonly property bool providerTab: section === 0
    readonly property var names: [qsTr("Providers"), qsTr("Assistants"), qsTr("Preferences")]
    function initialize() {
        const s = backend.settings;
        lang.currentIndex = s.language === "zh-CN" ? 1 : 0;
        theme.currentIndex = Math.max(0, ["system", "light", "dark"].indexOf(s.theme));
        reduceMotion.checked = s.reduce_motion === "true";
        search.currentIndex = Math.max(0, ["", "tavily", "brave"].indexOf(s.web_search_provider));
        searchKey.clear();
        mcp.checked = s.mcp_enabled === "true";
        command.text = s.mcp_command || "";
        args.text = JSON.parse(s.mcp_arguments_json || "[]").join("\n");
    }
    onOpened: initialize()
    contentItem: StackLayout {
        currentIndex: panel.editing ? 1 : 0
        ColumnLayout {
            spacing: 12
            RowLayout {
                Layout.fillWidth: true
                spacing: 4
                Repeater {
                    model: panel.names
                    ChatButton {
                        required property string modelData
                        required property int index
                        objectName: "settingsTab" + index
                        text: modelData
                        glyph: ["plug", "person", "settings"][index]
                        selected: panel.section === index
                        Accessible.role: Accessible.PageTab
                        Accessible.selected: selected
                        onClicked: { panel.section = index; panel.selectedProfile = "" }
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
                    ChatButton {
                        enabled: !backend.busy
                        glyph: "plus"
                        framed: true
                        text: panel.providerTab ? qsTr("Add provider") : qsTr("Add assistant")
                        onClicked: panel.editProfile(panel.providerTab, {})
                    }
                }
                Item {
                    Layout.fillHeight: true
                    Layout.fillWidth: true
                    ColumnLayout {
                        visible: profiles.count === 0
                        anchors.centerIn: parent
                        spacing: 14
                        Label {
                            Layout.alignment: Qt.AlignHCenter
                            font.pixelSize: 17
                            font.weight: Font.DemiBold
                            text: panel.providerTab ? qsTr("No providers yet") : qsTr("No assistants yet")
                        }
                        ChatButton {
                            Layout.alignment: Qt.AlignHCenter
                            glyph: "plus"
                            primary: true
                            enabled: !backend.busy
                            text: panel.providerTab ? qsTr("Add provider") : qsTr("Add assistant")
                            onClicked: panel.editProfile(panel.providerTab, {})
                        }
                    }
                    ListView {
                        id: profiles
                        visible: count > 0
                        anchors.fill: parent
                        model: panel.providerTab ? backend.providers : backend.assistants
                        clip: true
                        spacing: 7
                        ScrollBar.vertical: ThinScrollBar {}
                        delegate: ChatRow {
                            id: profile
                            required property var modelData
                            width: profiles.width
                            topPadding: 6
                            hoverEnabled: !down
                            enabled: !backend.busy
                            highlighted: enabled && panel.selectedProfile === modelData.id
                            text: modelData.name
                            icon.source: panel.providerTab
                                ? (Theme.dark ? "icons/plug-light.svg" : "icons/plug.svg")
                                : (Theme.dark ? "icons/person-light.svg" : "icons/person.svg")
                            rightPadding: summary.width + deleteButton.width + 20
                            onClicked: panel.editProfile(panel.providerTab, modelData)
                            Label {
                                id: summary
                                anchors.right: deleteButton.left
                                anchors.rightMargin: 8
                                anchors.verticalCenter: parent.verticalCenter
                                width: Math.min(implicitWidth, profile.width * 0.36)
                                text: panel.providerTab ? profile.modelData.default_model || "" : profile.modelData.model || qsTr("Current provider")
                                textFormat: Text.PlainText
                                elide: Text.ElideMiddle
                                color: Theme.muted
                            }
                            ChatButton {
                                id: deleteButton
                                anchors.right: parent.right
                                anchors.rightMargin: 4
                                anchors.verticalCenter: parent.verticalCenter
                                glyph: "trash"
                                hint: qsTr("Delete")
                                onClicked: { remove.profileId = profile.modelData.id; remove.open() }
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
                rightPadding: effectiveScrollBarWidth
                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff
                ScrollBar.vertical: ThinScrollBar {}
                GridLayout {
                    width: preferences.availableWidth
                    columns: 2
                    columnSpacing: 18
                    rowSpacing: 12
                    Label { text: qsTr("Language") }
                    Choice { id: lang; Layout.fillWidth: true; model: ["English", "简体中文"] }
                    Label { text: qsTr("Theme") }
                    Choice { id: theme; Layout.fillWidth: true; model: [qsTr("System"), qsTr("Light"), qsTr("Dark")] }
                    CheckBox {
                        id: reduceMotion
                        objectName: "reduceMotion"
                        Layout.columnSpan: 2
                        text: qsTr("Reduce motion")
                        leftPadding: 0
                        spacing: 8
                        palette.base: Theme.canvas
                        palette.mid: Theme.strongLine
                        palette.highlight: Theme.accent
                        indicator.width: 18
                        indicator.height: 18
                    }
                    Rectangle { Layout.columnSpan: 2; Layout.fillWidth: true; implicitHeight: 1; color: Theme.line; Layout.topMargin: 5; Layout.bottomMargin: 5 }
                    Label { text: qsTr("Web search") }
                    Choice { id: search; Layout.fillWidth: true; model: [qsTr("Off"), "Tavily", "Brave"]; onActivated: searchKey.clear() }
                    Label { visible: search.currentIndex > 0; text: qsTr("New API key") }
                    Field { id: searchKey; visible: search.currentIndex > 0; Layout.fillWidth: true; echoMode: TextInput.Password }
                    CheckBox {
                        id: mcp
                        Layout.columnSpan: 2
                        text: qsTr("Enable local MCP server")
                        leftPadding: 0
                        spacing: 8
                        palette.base: Theme.canvas
                        palette.mid: Theme.strongLine
                        indicator.width: 18
                        indicator.height: 18
                    }
                    Label { visible: mcp.checked; text: qsTr("Executable") }
                    Field { id: command; visible: mcp.checked; Layout.fillWidth: true }
                    Label { visible: mcp.checked; text: qsTr("Arguments"); Layout.alignment: Qt.AlignTop }
                    NotesField { id: args; visible: mcp.checked; Layout.fillWidth: true; placeholderText: qsTr("Arguments, one per line") }
                }
            }
            Label { visible: backend.error.length > 0; text: Errors.message(backend.error); color: Theme.danger; wrapMode: Text.Wrap; Layout.fillWidth: true }
            DialogActions {
                objectName: "preferencesActions"
                Layout.fillWidth: true
                visible: panel.section === 2
                acceptText: qsTr("Save")
                enabled: !backend.busy
                onRejected: panel.close()
                onAccepted: backend.preferences({
                            language: lang.currentIndex === 1 ? "zh-CN" : "en-US",
                            theme: ["system", "light", "dark"][theme.currentIndex],
                            reduce_motion: reduceMotion.checked ? "true" : "false",
                            web_search_provider: ["", "tavily", "brave"][search.currentIndex],
                            mcp_enabled: mcp.checked ? "true" : "false",
                            mcp_command: command.text,
                            mcp_arguments_json: JSON.stringify(args.text.length ? args.text.split("\n") : [])
                        }, searchKey.text)
            }
        }
        ProfileEditor {
            id: editor
            onCancelled: panel.leaveEditor()
        }
    }
    Connections {
        target: backend
        function onSaved(profileId) {
            if (!panel.visible) return
            if (panel.editing && profileId) {
                panel.selectedProfile = profileId
                panel.leaveEditor()
                const index = profiles.model.findIndex(p => p.id === profileId)
                if (index >= 0) {
                    profiles.currentIndex = index
                    profiles.positionViewAtIndex(index, ListView.Contain)
                }
            } else if (panel.section === 2) {
                panel.close()
            }
        }
    }
    Sheet {
        id: remove
        property string profileId
        modal: true
        anchors.centerIn: parent
        title: panel.providerTab ? qsTr("Delete this provider?") : qsTr("Delete this assistant?")
        width: Math.min(384, panel.availableWidth)
        actions.acceptText: qsTr("Delete")
        actions.acceptButton.destructive: true
        onAboutToShow: actions.cancelButton.forceActiveFocus(Qt.TabFocusReason)
        onAccepted: backend.removeProfile(panel.providerTab, profileId)
    }
}

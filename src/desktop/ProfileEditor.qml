import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

FocusScope {
    id: form
    signal cancelled()
    Keys.onEscapePressed: event => {
        event.accepted = true
        form.cancelled()
    }
    property bool discovering: false
    property bool attemptedSave: false
    property var modelChoices: []
    property bool isProvider
    property var record: ({})
    readonly property var protocols: ["openai-compatible", "responses", "anthropic"]
    readonly property var efforts: ["", "none", "low", "high", "max"]
    function edit(isProvider, record) {
        form.isProvider = isProvider;
        form.record = record;
        name.text = record.name || "";
        protocol.currentIndex = Math.max(0, protocols.indexOf(record.provider_type));
        endpoint.text = record.base_url || "";
        modelChoices = JSON.parse(record.models_json || "[]");
        models.text = modelChoices.join("\n");
        model.editText = record.default_model || record.model || "";
        discovering = false;
        attemptedSave = false;
        key.clear();
        effort.currentIndex = Math.max(0, efforts.indexOf(backend.settings["effort:" + record.id]));
        prompt.text = record.system_prompt || "";
        assistantProvider.currentIndex = Math.max(0, assistantProvider.model.findIndex(p => p.id === record.provider_id));
        temperature.text = record.temperature ?? "";
        topP.text = record.top_p ?? "";
        output.text = record.max_output_tokens ?? "";
        context.text = record.context_token_limit ?? "";
        advanced.checked = false;
        scroll.contentItem.contentY = 0;
        name.forceActiveFocus();
    }
    function draft() {
        return {
            id: record.id || "",
            name: name.text,
            provider_type: protocols[protocol.currentIndex],
            base_url: endpoint.text,
            default_model: model.editText,
            models: models.text.split("\n").map(s => s.trim()).filter(Boolean),
            effort: efforts[effort.currentIndex],
            system_prompt: prompt.text,
            model: model.editText,
            provider_id: assistantProvider.model[assistantProvider.currentIndex]?.id || "",
            temperature: temperature.text,
            top_p: topP.text,
            max_output_tokens: output.text,
            context_token_limit: context.text
        };
    }
    readonly property string title: record.id ? (isProvider ? qsTr("Edit provider") : qsTr("Edit assistant")) : (isProvider ? qsTr("Add provider") : qsTr("Add assistant"))
    function clearKey() { key.clear() }
    Connections {
        target: backend
        function onModelsFound(names) {
            if (!form.visible || !form.discovering) return
            const previous = model.editText
            form.modelChoices = names
            models.text = names.join("\n")
            model.currentIndex = names.indexOf(previous)
            model.editText = previous || names[0] || ""
            if (names.length) {
                model.forceActiveFocus()
                model.popup.open()
            }
        }
    }
    ColumnLayout {
        anchors.fill: parent
        spacing: 14
        ScrollView {
            id: scroll
            Layout.fillWidth: true
            Layout.fillHeight: true
            contentWidth: availableWidth
            clip: true
            ColumnLayout {
                width: scroll.availableWidth
                spacing: 14
                GridLayout {
                    columns: 2
                    columnSpacing: 14
                    rowSpacing: 13
                    Layout.fillWidth: true
                    Label { text: qsTr("Name") }
                    Field { id: name; Accessible.name: qsTr("Name"); Layout.fillWidth: true; maximumLength: 200 }
                    Label { visible: form.isProvider; text: qsTr("Protocol") }
                    Choice {
                        id: protocol
                        visible: form.isProvider
                        Layout.fillWidth: true
                        model: ["Chat Completions", "Responses", "Messages"]
                    }
                    Label { visible: form.isProvider; text: qsTr("Endpoint") }
                    Field { id: endpoint; visible: form.isProvider; Layout.fillWidth: true; Accessible.name: qsTr("Endpoint"); placeholderText: "https://…/v1" }
                    Label { visible: form.isProvider; text: qsTr("API key") }
                    Field {
                        id: key
                        visible: form.isProvider
                        Layout.fillWidth: true
                        echoMode: TextInput.Password
                        Accessible.name: qsTr("API key")
                        placeholderText: form.record.id ? qsTr("Leave blank to keep the current key") : ""
                    }
                    Label { visible: !form.isProvider; text: qsTr("Provider") }
                    Choice {
                        id: assistantProvider
                        visible: !form.isProvider
                        Layout.fillWidth: true
                        textRole: "name"
                        model: [{ id: "", name: qsTr("Current provider") }].concat(backend.providers)
                    }
                    Label { text: qsTr("Default model") }
                    Choice {
                        id: model
                        editable: true
                        model: form.modelChoices
                        Layout.fillWidth: true
                        Accessible.name: qsTr("Default model")
                    }
                    Item { visible: form.isProvider; implicitHeight: 1 }
                    WorkspaceButton {
                        visible: form.isProvider
                        enabled: !backend.busy && endpoint.text.trim().length > 0
                        text: qsTr("Discover models")
                        glyph: "stack"
                        framed: true
                        onClicked: { form.discovering = true; form.attemptedSave = false; backend.discover(form.draft(), key.text) }
                    }
                }
                Label {
                    visible: form.discovering && !backend.busy && (backend.error.length > 0 || !form.modelChoices.length)
                    text: backend.error ? Errors.message(backend.error) : qsTr("No models found")
                    color: backend.error ? Theme.danger : palette.text
                    wrapMode: Text.Wrap
                    Layout.fillWidth: true
                }
                Label { visible: !form.isProvider; text: qsTr("System prompt") }
                NotesField { id: prompt; visible: !form.isProvider; Layout.fillWidth: true; Accessible.name: qsTr("System prompt") }
                Rectangle { implicitHeight: 1; color: Theme.line; Layout.fillWidth: true; Layout.topMargin: 4 }
                WorkspaceButton {
                    id: advanced
                    checkable: true
                    glyph: checked ? "chevron" : "right"
                    text: qsTr("Advanced options")
                }
                GridLayout {
                    visible: advanced.checked
                    Layout.fillWidth: true
                    columns: 2
                    columnSpacing: 14
                    rowSpacing: 10
                    Label { visible: form.isProvider; text: qsTr("Reasoning effort") }
                    Choice {
                        id: effort
                        visible: form.isProvider
                        Layout.fillWidth: true
                        model: [qsTr("Provider default"), "none", "low", "high", "max"]
                    }
                    Label { visible: form.isProvider; text: qsTr("Models"); Layout.alignment: Qt.AlignTop }
                    NotesField { id: models; Layout.fillWidth: true; visible: form.isProvider; placeholderText: qsTr("Model IDs, one per line") }
                    Label { visible: !form.isProvider; text: qsTr("Temperature") }
                    Field { visible: !form.isProvider; id: temperature; Layout.fillWidth: true; placeholderText: "0–2" }
                    Label { visible: !form.isProvider; text: "Top P" }
                    Field { visible: !form.isProvider; id: topP; Layout.fillWidth: true; placeholderText: "0–1" }
                    Label { visible: !form.isProvider; text: qsTr("Max output tokens") }
                    Field { visible: !form.isProvider; id: output; Layout.fillWidth: true }
                    Label { visible: !form.isProvider; text: qsTr("Context token limit") }
                    Field { visible: !form.isProvider; id: context; Layout.fillWidth: true }
                }
            }
        }
        Label {
            visible: form.attemptedSave && backend.error.length > 0
            text: Errors.message(backend.error)
            Layout.fillWidth: true
            wrapMode: Text.Wrap
            color: Theme.danger
        }
        DialogButtonBox {
            Layout.fillWidth: true
            standardButtons: DialogButtonBox.Cancel
            Button {
                objectName: "saveProfileButton"
                text: qsTr("Save")
                highlighted: true
                DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
                enabled: !backend.busy && name.text.trim().length > 0
                         && (!form.isProvider || (model.editText.trim().length > 0 && endpoint.text.trim().length > 0))
            }
            onRejected: form.cancelled()
            onAccepted: {
                form.discovering = false
                form.attemptedSave = true
                if (form.isProvider) backend.saveProvider(form.draft(), key.text)
                else backend.saveAssistant(form.draft())
            }
        }
    }
}

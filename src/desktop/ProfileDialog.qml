import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

Dialog {
    id: form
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
        model.text = record.default_model || record.model || "";
        models.text = JSON.parse(record.models_json || "[]").join("\n");
        key.clear();
        effort.currentIndex = Math.max(0, efforts.indexOf(backend.settings["effort:" + record.id]));
        prompt.text = record.system_prompt || "";
        assistantProvider.currentIndex = Math.max(0, assistantProvider.model.findIndex(p => p.id === record.provider_id));
        temperature.text = record.temperature ?? "";
        topP.text = record.top_p ?? "";
        output.text = record.max_output_tokens ?? "";
        context.text = record.context_token_limit ?? "";
        form.open();
    }
    function draft() {
        return {
            id: record.id || "",
            name: name.text,
            provider_type: protocols[protocol.currentIndex],
            base_url: endpoint.text,
            default_model: model.text,
            models: models.text.split("\n").map(s => s.trim()).filter(Boolean),
            effort: efforts[effort.currentIndex],
            system_prompt: prompt.text,
            model: model.text,
            provider_id: assistantProvider.model[assistantProvider.currentIndex]?.id || "",
            temperature: temperature.text,
            top_p: topP.text,
            max_output_tokens: output.text,
            context_token_limit: context.text
        };
    }
    modal: true
    title: isProvider ? qsTr("Provider") : qsTr("Assistant")
    onClosed: key.clear()
    Connections {
        target: backend
        function onSaved() {
            if (form.opened)
                form.close();
        }
        function onModelsFound(names) {
            models.text = names.join("\n");
            if (!model.text && names.length)
                model.text = names[0];
        }
    }
    contentItem: ColumnLayout {
        ScrollView {
            Layout.fillWidth: true
            Layout.fillHeight: true
            contentWidth: availableWidth
            ColumnLayout {
                width: parent.width
                Label {
                    text: qsTr("Name")
                }
                TextField {
                    id: name
                    Layout.fillWidth: true
                    maximumLength: 200
                }
                Label {
                    visible: form.isProvider
                    text: qsTr("Protocol")
                }
                ComboBox {
                    id: protocol
                    visible: form.isProvider
                    model: ["Chat Completions", "Responses", "Messages"]
                }
                Label {
                    visible: form.isProvider
                    text: qsTr("Endpoint")
                }
                TextField {
                    id: endpoint
                    visible: form.isProvider
                    Layout.fillWidth: true
                    placeholderText: "https://…/v1"
                }
                TextField {
                    id: key
                    visible: form.isProvider
                    Layout.fillWidth: true
                    echoMode: TextInput.Password
                    placeholderText: qsTr("New API key")
                }
                Label {
                    visible: !form.isProvider
                    text: qsTr("Provider")
                }
                ComboBox {
                    id: assistantProvider
                    visible: !form.isProvider
                    textRole: "name"
                    model: [
                        {
                            id: "",
                            name: qsTr("Current provider")
                        }
                    ].concat(backend.providers)
                }
                Label {
                    text: qsTr("Default model")
                }
                TextField {
                    id: model
                    Layout.fillWidth: true
                }
                Label {
                    visible: form.isProvider
                    text: qsTr("Reasoning effort")
                }
                ComboBox {
                    id: effort
                    visible: form.isProvider
                    model: [qsTr("Provider default"), "none", "low", "high", "max"]
                }
                TextArea {
                    id: models
                    visible: form.isProvider
                    Layout.fillWidth: true
                    placeholderText: qsTr("Model IDs, one per line")
                }
                Button {
                    visible: form.isProvider
                    enabled: !backend.busy
                    text: qsTr("Discover models")
                    onClicked: backend.discover(form.draft(), key.text)
                }
                Label {
                    visible: !form.isProvider
                    text: qsTr("System prompt")
                }
                TextArea {
                    id: prompt
                    visible: !form.isProvider
                    Layout.fillWidth: true
                    wrapMode: TextEdit.Wrap
                }
                GridLayout {
                    visible: !form.isProvider
                    columns: 2
                    Label {
                        text: qsTr("Temperature")
                    }
                    TextField {
                        id: temperature
                        placeholderText: "0–2"
                    }
                    Label {
                        text: "Top P"
                    }
                    TextField {
                        id: topP
                        placeholderText: "0–1"
                    }
                    Label {
                        text: qsTr("Max output tokens")
                    }
                    TextField {
                        id: output
                    }
                    Label {
                        text: qsTr("Context token limit")
                    }
                    TextField {
                        id: context
                    }
                }
            }
        }
        Label {
            visible: backend.error.length > 0
            text: Errors.message(backend.error)
            Layout.fillWidth: true
            wrapMode: Text.Wrap
        }
        RowLayout {
            Layout.alignment: Qt.AlignRight
            Button {
                text: qsTr("Cancel")
                onClicked: form.close()
            }
            Button {
                text: qsTr("Save")
                enabled: !backend.busy && name.text.trim().length && (!form.isProvider || (model.text.trim().length && endpoint.text.trim().length))
                onClicked: form.isProvider ? backend.saveProvider(form.draft(), key.text) : backend.saveAssistant(form.draft())
            }
        }
    }
}

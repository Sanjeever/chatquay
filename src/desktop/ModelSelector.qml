import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

WorkspaceButton {
    id: button
    property var chat
    readonly property string providerId: (provider.model[provider.currentIndex] || {}).id || ""
    readonly property string assistantId: (assistant.model[assistant.currentIndex] || {}).id || ""
    readonly property string modelId: chat.is_configured ? chat.model_id || "" : modelPicker.editText || modelPicker.currentText
    text: modelId.length ? fontMetrics.elidedText(modelId, Qt.ElideMiddle, 160) : qsTr("Choose model")
    glyph: "stack"
    hint: qsTr("Conversation model")
    framed: true
    onClicked: picker.open()
    FontMetrics { id: fontMetrics; font.pixelSize: 13 }
    function indexOfId(list, key) { return list.findIndex(item => item.id === key) }
    function sync() {
        const s = backend.settings
        const snapshot = chat.is_configured || !!chat.provider_id
        assistant.currentIndex = Math.max(0, indexOfId(assistant.model, snapshot ? chat.assistant_id : s.current_assistant_id))
        const a = assistant.model[assistant.currentIndex] || {}
        provider.currentIndex = Math.max(0, indexOfId(provider.model, snapshot ? chat.provider_id : a.provider_id || s.current_provider_id))
        updateModels(snapshot ? chat.model_id : a.model || s.current_model)
    }
    function updateModels(preferred) {
        const p = provider.model[provider.currentIndex] || {}
        const models = JSON.parse(p.models_json || "[]")
        if (p.default_model && !models.includes(p.default_model)) models.unshift(p.default_model)
        if (preferred && !models.includes(preferred)) models.unshift(preferred)
        modelPicker.model = models
        modelPicker.currentIndex = Math.max(0, models.indexOf(preferred || p.default_model))
        modelPicker.editText = modelPicker.currentText
    }
    Popup {
        id: picker
        x: button.width - width
        y: button.height + 8
        width: 280
        padding: 18
        modal: true
        focus: true
        Overlay.modal: Item {}
        background: Rectangle { color: Theme.surface; border.color: Theme.line; radius: 12 }
        contentItem: ColumnLayout {
            spacing: 8
            enabled: !backend.busy && !button.chat.is_configured
            Label { text: qsTr("Assistant"); color: Theme.muted }
            Choice {
                id: assistant
                Layout.fillWidth: true
                model: [{id: "", name: qsTr("Default assistant")}].concat(backend.assistants)
                textRole: "name"
                onActivated: {
                    const a = model[currentIndex]
                    if (a.provider_id) provider.currentIndex = button.indexOfId(provider.model, a.provider_id)
                    button.updateModels(a.model)
                }
            }
            Label { text: qsTr("Provider"); color: Theme.muted; Layout.topMargin: 4 }
            Choice {
                id: provider
                Layout.fillWidth: true
                model: backend.providers
                textRole: "name"
                onActivated: button.updateModels("")
            }
            Label { text: qsTr("Model"); color: Theme.muted; Layout.topMargin: 4 }
            Choice { id: modelPicker; Layout.fillWidth: true; editable: true; Accessible.name: qsTr("Model") }
        }
    }
}

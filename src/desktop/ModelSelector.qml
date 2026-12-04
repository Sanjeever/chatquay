import QtQuick
import QtQuick.Controls.Fusion
import QtQuick.Layouts

WorkspaceButton {
    id: button
    objectName: "modelSelector"
    property var chat
    property string assistantId: ""
    property string providerId: ""
    property string modelId: ""
    property var selections: ({})
    readonly property var provider: backend.providers.find(p => p.id === providerId)
    readonly property string providerName: provider ? provider.name : providerId
    readonly property bool locked: !!chat.is_configured
    signal forkRequested(string provider, string model)
    enabled: !backend.navigating && (!locked || !backend.busy)
    text: modelId ? metrics.elidedText(providerName + " · " + modelId, Qt.ElideMiddle, 220) : qsTr("Choose model")
    glyph: "stack"
    hint: providerName ? providerName + " · " + modelId : qsTr("Conversation model")
    framed: true
    showChevron: true
    selected: picker.visible
    onClicked: picker.open()
    FontMetrics { id: metrics; font.pixelSize: 13 }

    function sync() {
        const saved = selections[chat.id]
        const snapshot = locked || !!chat.provider_id
        const s = backend.settings
        assistantId = snapshot ? chat.assistant_id || "" : s.current_assistant_id || ""
        const assistant = backend.assistants.find(a => a.id === assistantId)
        const preferred = snapshot ? chat.provider_id : assistant?.provider_id || s.current_provider_id
        const p = backend.providers.find(p => p.id === preferred) || backend.providers[0]
        providerId = locked ? chat.provider_id || "" : p?.id || ""
        modelId = snapshot ? chat.model_id || "" : assistant?.model || (s.current_provider_id === providerId ? s.current_model : "") || p?.default_model || ""
        if (!locked && saved && backend.providers.some(p => p.id === saved.provider)) {
            assistantId = saved.assistant
            providerId = saved.provider
            modelId = saved.model
        }
        if (locked) delete selections[chat.id]
    }
    function remember() {
        selections[chat.id] = { assistant: assistantId, provider: providerId, model: modelId }
    }
    function selectModel(p, id) {
        if (locked) {
            picker.close()
            if (p.id !== providerId || id !== modelId) forkRequested(p.id, id)
            return
        }
        providerId = p.id
        modelId = id
        remember()
        picker.close()
    }
    readonly property var availableModels: collectModels()
    function collectModels() {
        const result = []
        for (const p of backend.providers) {
            const models = new Set([p.default_model, ...JSON.parse(p.models_json || "[]")])
            if (p.id === providerId && modelId) models.add(modelId)
            for (const id of models)
                if (id)
                    result.push({ provider: p, id: id })
        }
        return result
    }
    function choices(query) {
        const term = query.trim().toLowerCase()
        return term ? availableModels.filter(m => m.id.toLowerCase().includes(term) || m.provider.name.toLowerCase().includes(term)) : availableModels
    }
    Popup {
        id: picker
        x: button.width - width
        y: button.height + 8
        width: Math.min(340, button.Window.window.width - 16)
        margins: 8
        padding: 12
        modal: true
        focus: true
        property bool manual: false
        onAboutToShow: {
            manual = false
            filter.clear()
            options.currentIndex = Math.max(0, options.model.findIndex(m => m.provider.id === button.providerId && m.id === button.modelId))
            options.positionViewAtIndex(options.currentIndex, ListView.Contain)
        }
        onOpened: if (!manual) filter.forceActiveFocus()
        Overlay.modal: Item {}
        background: PopupSurface {}
        contentItem: ColumnLayout {
            spacing: 8
            Label {
                visible: button.locked
                text: qsTr("Continue in a new conversation with")
                textFormat: Text.PlainText
                font.pixelSize: 13
                font.weight: Font.Medium
                color: Theme.ink
                Layout.fillWidth: true
                wrapMode: Text.WrapAnywhere
            }
            Label { visible: !button.locked; text: qsTr("Assistant"); color: Theme.muted }
            Choice {
                id: assistants
                visible: !button.locked
                Layout.fillWidth: true
                model: [{id: "", name: qsTr("Default assistant")}].concat(Array.from(backend.assistants))
                textRole: "name"
                currentIndex: model.findIndex(a => a.id === button.assistantId)
                onActivated: index => {
                    const a = model[index]
                    button.assistantId = a.id
                    const p = backend.providers.find(p => p.id === a.provider_id)
                    if (p) button.providerId = p.id
                    button.modelId = a.model || button.provider?.default_model || ""
                    button.remember()
                }
            }
            Field {
                id: filter
                objectName: "modelQuery"
                focus: true
                visible: !picker.manual
                Layout.fillWidth: true
                placeholderText: qsTr("Search models or providers")
                leftPadding: 34
                Glyph { x: 10; anchors.verticalCenter: parent.verticalCenter; width: 16; height: 16; name: "search"; ink: Theme.muted }
                onTextChanged: options.currentIndex = 0
                Keys.onDownPressed: if (options.currentIndex + 1 < options.count) options.incrementCurrentIndex()
                Keys.onUpPressed: if (options.currentIndex > 0) options.decrementCurrentIndex()
                onAccepted: {
                    const item = options.model[options.currentIndex]
                    if (item) button.selectModel(item.provider, item.id)
                }
            }
            ListView {
                id: options
                visible: filter.visible
                Layout.fillWidth: true
                Layout.preferredHeight: Math.min(220, contentHeight)
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                highlightMoveDuration: 0
                model: button.choices(filter.text)
                ScrollBar.vertical: ScrollBar {}
                delegate: Column {
                    required property var modelData
                    required property int index
                    width: options.width
                    Label {
                        visible: index === 0 || options.model[index - 1]?.provider.id !== modelData.provider.id
                        text: modelData.provider.name
                        textFormat: Text.PlainText
                        color: Theme.muted
                        font.pixelSize: 12
                        leftPadding: 10
                        topPadding: 6
                        bottomPadding: 3
                    }
                    PopupRow {
                        width: parent.width
                        text: modelData.id
                        current: modelData.id === button.modelId && modelData.provider.id === button.providerId
                        highlighted: options.currentIndex === index
                        onHoveredChanged: if (hovered) options.currentIndex = index
                        onClicked: button.selectModel(modelData.provider, modelData.id)
                    }
                }
            }
            Rectangle { visible: !picker.manual; Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
            WorkspaceButton {
                text: qsTr("Enter model ID")
                glyph: "edit"
                visible: !picker.manual
                onClicked: {
                    picker.manual = true
                    manualProvider.currentIndex = Math.max(0, backend.providers.findIndex(p => p.id === button.providerId))
                    manualModel.text = filter.text
                    manualModel.forceActiveFocus()
                }
            }
            Choice {
                id: manualProvider
                visible: picker.manual
                Layout.fillWidth: true
                model: backend.providers
                textRole: "name"
                Accessible.name: qsTr("Provider")
            }
            Field {
                id: manualModel
                visible: picker.manual
                Layout.fillWidth: true
                placeholderText: qsTr("Model ID")
                onAccepted: if (apply.enabled) apply.clicked()
            }
            WorkspaceButton {
                id: apply
                visible: picker.manual
                primary: true
                text: qsTr("Use model")
                enabled: manualProvider.currentIndex >= 0 && !!manualModel.text.trim()
                onClicked: button.selectModel(backend.providers[manualProvider.currentIndex], manualModel.text.trim())
            }
        }
    }
}

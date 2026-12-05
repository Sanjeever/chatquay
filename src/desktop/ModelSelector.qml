import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

ChatButton {
    id: button
    objectName: "modelSelector"
    property var chat
    property real labelWidth: 220
    property string providerId: ""
    property string modelId: ""
    property var selections: ({})
    readonly property var provider: backend.providers.find(p => p.id === providerId)
    readonly property string providerName: provider ? provider.name : providerId
    readonly property bool locked: !!chat.is_configured
    signal forkRequested(string provider, string model)
    enabled: !backend.navigating && (!locked || !backend.busy)
    text: modelId ? metrics.elidedText(labelWidth >= 180 && providerName ? providerName + " · " + modelId : modelId,
                                      Qt.ElideMiddle, labelWidth) : qsTr("Choose model")
    glyph: "stack"
    hint: providerName ? providerName + " · " + modelId : qsTr("Conversation model")
    selected: picker.visible
    onClicked: picker.open()
    function openPicker() { picker.open() }
    FontMetrics { id: metrics; font.pixelSize: 13 }

    function sync() {
        const saved = selections[chat.id]
        const snapshot = locked || !!chat.provider_id
        const s = backend.settings
        const assistant = backend.assistants.find(a => a.id === s.current_assistant_id)
        const preferred = snapshot ? chat.provider_id : s.current_provider_id
        const p = backend.providers.find(p => p.id === preferred)
            || backend.providers.find(p => p.id === assistant?.provider_id) || backend.providers[0]
        providerId = locked ? chat.provider_id || "" : p?.id || ""
        const presetModel = assistant && (!assistant.provider_id || assistant.provider_id === providerId) ? assistant.model : ""
        modelId = snapshot ? chat.model_id || "" : (s.current_provider_id === providerId ? s.current_model : "") || presetModel || p?.default_model || ""
        if (!locked && saved && backend.providers.some(p => p.id === saved.provider)) {
            providerId = saved.provider
            modelId = saved.model
        }
        if (locked) delete selections[chat.id]
    }
    function remember() {
        selections[chat.id] = { provider: providerId, model: modelId }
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
    SearchPanel {
        objectName: "modelPicker"
        id: picker
        searchField: filter
        x: 0
        property bool opensAbove: false
        y: opensAbove ? -height - 8 : button.height + 8
        transformOrigin: opensAbove ? Item.BottomLeft : Item.TopLeft
        width: Math.min(340, button.Window.window.width - 16)
        property bool manual: false
        onAboutToShow: {
            manual = false
            filter.clear()
            const above = button.mapToItem(null, 0, 0).y
            const below = button.Window.height - above - button.height
            opensAbove = height + margins + 8 > below && above > below
            options.currentIndex = Math.max(0, options.model.findIndex(m => m.provider.id === button.providerId && m.id === button.modelId))
            options.positionViewAtIndex(options.currentIndex, ListView.Contain)
        }
        Overlay.modal: Item {}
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
            SearchInput {
                id: filter
                objectName: "modelQuery"
                focus: true
                visible: !picker.manual
                Layout.fillWidth: true
                placeholderText: qsTr("Search models or providers")
                onTextChanged: options.currentIndex = 0
                Keys.onDownPressed: if (options.currentIndex + 1 < options.count) options.incrementCurrentIndex()
                Keys.onUpPressed: if (options.currentIndex > 0) options.decrementCurrentIndex()
                onAccepted: {
                    const item = options.model[options.currentIndex]
                    if (item) button.selectModel(item.provider, item.id)
                }
            }
            Rectangle { visible: !picker.manual; Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
            ListView {
                id: options
                visible: filter.visible
                Layout.fillWidth: true
                Layout.preferredHeight: Math.min(220, contentHeight)
                clip: true
                boundsBehavior: Flickable.StopAtBounds
                highlightMoveDuration: 0
                model: button.choices(filter.text)
                ScrollBar.vertical: ThinScrollBar {}
                delegate: Column {
                    required property var modelData
                    required property int index
                    width: options.width
                    Label {
                        visible: index === 0 || options.model[index - 1]?.provider.id !== modelData.provider.id
                        text: modelData.provider.name
                        textFormat: Text.PlainText
                        color: Theme.muted
                        font.family: Theme.mono
                        font.pixelSize: 11
                        font.capitalization: Font.AllUppercase
                        font.letterSpacing: 0.6
                        leftPadding: 10
                        topPadding: index === 0 ? 4 : 8
                        bottomPadding: 3
                    }
                    ChatRow {
                        topPadding: 6
                        hoverEnabled: !down
                        width: parent.width
                        text: modelData.id
                        checked: modelData.id === button.modelId && modelData.provider.id === button.providerId
                        rightPadding: 32
                        Image {
                            anchors.right: parent.right
                            anchors.rightMargin: 10
                            anchors.verticalCenter: parent.verticalCenter
                            visible: parent.checked
                            width: 14
                            height: 14
                            source: Theme.dark ? "icons/check-light.svg" : "icons/check.svg"
                        }
                        highlighted: options.currentIndex === index
                        onHoveredChanged: if (hovered) options.currentIndex = index
                        onClicked: button.selectModel(modelData.provider, modelData.id)
                    }
                }
            }
            Rectangle { visible: !picker.manual; Layout.fillWidth: true; implicitHeight: 1; color: Theme.line }
            ChatButton {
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
            ChatButton {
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
